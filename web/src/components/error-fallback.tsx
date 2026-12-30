"use client";

import { useEffect } from "react";

import { Button } from "@/components/ui/button";
import { t } from "@/i18n";

// A tab left open across a frontend rebuild references chunk files that the new
// build no longer ships. The navigation then fails inside the router, which
// unmounts the whole page; reloading fetches the current HTML and chunk set.
// Turbopack/webpack report this as a ChunkLoadError, but a server that answers a
// missing chunk with its HTML fallback surfaces as a JS syntax error instead, so
// both shapes are matched.
const CHUNK_ERROR_RE =
  /ChunkLoadError|Loading chunk [\w-]+ failed|Failed to fetch dynamically imported module|Importing a module script failed|error loading dynamically imported module|Failed to load chunk|Unexpected token ['"]?</i;

const RELOAD_GUARD_KEY = "artex.chunk-reload-at";
// One automatic reload per stale bundle; a crash on every render must not loop.
const RELOAD_GUARD_MS = 30_000;

function isChunkLoadError(error: unknown): boolean {
  return error instanceof Error && (error.name === "ChunkLoadError" || CHUNK_ERROR_RE.test(error.message));
}

function reloadOnceForStaleChunks(error: unknown): boolean {
  if (!isChunkLoadError(error) || typeof window === "undefined") return false;
  try {
    const last = Number(window.sessionStorage.getItem(RELOAD_GUARD_KEY) ?? 0);
    if (Date.now() - last < RELOAD_GUARD_MS) return false;
    window.sessionStorage.setItem(RELOAD_GUARD_KEY, String(Date.now()));
  } catch {
    // Storage blocked: still reload, it is the fix for a stale bundle.
  }
  window.location.reload();
  return true;
}

// Shared body for app/error.tsx and (main)/error.tsx. Keeping the error inside a
// boundary preserves the rest of the app (theme, providers, and — for the main
// group — the sidebar) instead of replacing everything with Next's builtin page.
export function ErrorFallback({ error, reset }: { error: Error & { digest?: string }; reset: () => void }) {
  useEffect(() => {
    console.error("[ui] page error:", error);
    reloadOnceForStaleChunks(error);
  }, [error]);

  const detail = [error.message, error.digest ? `digest ${error.digest}` : ""].filter(Boolean).join(" · ");

  return (
    <div className="flex min-h-[60vh] flex-col items-center justify-center space-y-3 px-4 text-center">
      <h1 className="font-semibold text-2xl">{t("This page hit an unexpected error.")}</h1>
      <p className="max-w-xl text-muted-foreground">
        {t("Reload the page to try again. A tab left open across an update is the usual cause.")}
      </p>
      {detail ? (
        <pre className="max-w-xl overflow-auto rounded-md bg-muted/70 p-2.5 text-left text-xs">{detail}</pre>
      ) : null}
      <div className="flex gap-2 pt-1">
        <Button onClick={() => window.location.reload()}>{t("Reload")}</Button>
        <Button variant="outline" onClick={() => reset()}>
          {t("Retry")}
        </Button>
      </div>
    </div>
  );
}
