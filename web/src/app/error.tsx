"use client";

import { ErrorFallback } from "@/components/error-fallback";

// Catches errors raised by the pages and the (main) layout, keeping the root
// layout (theme, providers, toaster) mounted.
export default function Error({ error, reset }: { error: Error & { digest?: string }; reset: () => void }) {
  return <ErrorFallback error={error} reset={reset} />;
}
