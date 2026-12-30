"use client";

import { ErrorFallback } from "@/components/error-fallback";

// The main-group boundary keeps the sidebar and page chrome: only the failing
// page is replaced.
export default function Error({ error, reset }: { error: Error & { digest?: string }; reset: () => void }) {
  return <ErrorFallback error={error} reset={reset} />;
}
