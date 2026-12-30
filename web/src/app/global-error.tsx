"use client";

import { ErrorFallback } from "@/components/error-fallback";

// Last resort: the root layout itself failed, so this component must provide
// html/body. It still offers the stale-chunk auto-reload and a manual retry.
export default function GlobalError({
  error,
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  return (
    <html lang="en">
      <body>
        <ErrorFallback error={error} reset={reset} />
      </body>
    </html>
  );
}
