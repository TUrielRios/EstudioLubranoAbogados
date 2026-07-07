import { useQuery } from "@tanstack/react-query";

import { getDashboardSummary } from "@/services/dashboard";

export function useDashboardSummary() {
  return useQuery({
    queryKey: ["dashboard", "summary"],
    queryFn: getDashboardSummary,
    // Dashboard numbers should feel "live" without the operator refreshing.
    refetchInterval: 30_000,
  });
}
