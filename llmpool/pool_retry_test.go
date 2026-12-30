package llmpool

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/Autumn-27/norma/llm"
)

// rateLimitedProv fails pre-emission with a 429 for the first failures calls,
// then succeeds emitting text. The SDK formats provider errors as
// "<prefix>: status <code>: <body>", which is what statusOf parses.
func rateLimitedProv(name string, failures int, text string) *fakeProv {
	errs := make([]error, failures+1)
	events := make([][]llm.StreamEvent, failures+1)
	for i := 0; i < failures; i++ {
		errs[i] = fmt.Errorf(`openai: status 429: {"status":429,"title":"Too Many Requests"}`)
		events[i] = []llm.StreamEvent{}
	}
	events[failures] = []llm.StreamEvent{{Type: llm.SETextDelta, Text: text}}
	return &fakeProv{name: name, events: events, errs: errs}
}

func fastRetries(p *Pool) *Pool {
	p.retryDelays = []time.Duration{time.Millisecond, time.Millisecond}
	return p
}

// When every member of the chain is throttled together (one provider account
// behind several models), the first pass exhausts — the pool must wait and
// run the chain again rather than fail the call outright.
func TestStreamRetriesWholeChainAfter429(t *testing.T) {
	a := failProv("a", 429)
	b := rateLimitedProv("b", 1, "hello-after-wait")
	p := fastRetries(New([]*Member{member(1, "a", 10, a), member(2, "b", 5, b)}, NewRegistry(nil, nil)))

	got, err := drain(p.Stream(context.Background(), llm.CompletionRequest{}))
	if err != nil {
		t.Fatalf("expected retry to succeed, got %v", err)
	}
	if got != "hello-after-wait" {
		t.Fatalf("text = %q, want %q", got, "hello-after-wait")
	}
	if a.calls != 2 || b.calls != 2 {
		t.Fatalf("calls: a=%d b=%d, want 2/2 (one pass per attempt)", a.calls, b.calls)
	}
}

func TestCompleteRetriesAfter429(t *testing.T) {
	a := rateLimitedProv("a", 2, "recovered")
	p := fastRetries(New([]*Member{member(1, "a", 10, a)}, NewRegistry(nil, nil)))

	msg, _, _, err := p.Complete(context.Background(), llm.CompletionRequest{})
	if err != nil {
		t.Fatalf("expected retry to succeed, got %v", err)
	}
	if len(msg.Content) == 0 || msg.Content[0].Text != "recovered" {
		t.Fatalf("message = %+v, want text %q", msg.Content, "recovered")
	}
	if a.calls != 3 {
		t.Fatalf("calls=%d, want 3 (initial pass + 2 retries)", a.calls)
	}
}

// A chain that stays throttled through the whole ladder still reports
// exhaustion — the retries bound the wait, they do not loop forever.
func Test429ExhaustionAfterRetries(t *testing.T) {
	a := failProv("a", 429)
	p := fastRetries(New([]*Member{member(1, "a", 10, a)}, NewRegistry(nil, nil)))

	_, err := drain(p.Stream(context.Background(), llm.CompletionRequest{}))
	if !errors.Is(err, ErrExhausted) {
		t.Fatalf("err = %v, want it to wrap ErrExhausted", err)
	}
	if a.calls != 3 {
		t.Fatalf("calls=%d, want 3 (initial pass + 2 retries)", a.calls)
	}
}

// The ladder is for rate limits only: a deterministic failure (402) must not
// be retried — waiting cannot fix a missing credit line.
func TestNoChainRetryOnHardFailure(t *testing.T) {
	a := failProv("a", 402)
	p := fastRetries(New([]*Member{member(1, "a", 10, a)}, NewRegistry(nil, nil)))

	_, err := drain(p.Stream(context.Background(), llm.CompletionRequest{}))
	if !errors.Is(err, ErrExhausted) {
		t.Fatalf("err = %v, want it to wrap ErrExhausted", err)
	}
	if a.calls != 1 {
		t.Fatalf("calls=%d, want 1 (no retry on hard failure)", a.calls)
	}
}
