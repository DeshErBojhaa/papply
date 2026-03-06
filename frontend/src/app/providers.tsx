"use client";

import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";

export function Providers({ children }: { children: ReactNode }) {
  // Create QueryClient inside useState so each request gets its own instance
  // during SSR, while the reference stays stable across re-renders on the client.
  const [queryClient] = useState(
    () =>
      new QueryClient({
        defaultOptions: {
          queries: {
            // Per frontend architecture doc Section 7.1: most queries use 1-10min stale times.
            // Setting a nonzero default avoids refetch storms; individual hooks override as needed.
            staleTime: 60 * 1000,
            refetchOnWindowFocus: false,
          },
        },
      }),
  );

  return (
    <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
  );
}
