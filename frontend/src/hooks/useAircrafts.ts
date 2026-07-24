import { useQuery } from "@tanstack/react-query";

import { getAircrafts } from "@/lib/api";

/** The aircraft master list is static per deployment, so it is cached for the
 *  session rather than refetched on every mount. */
export function useAircrafts() {
  return useQuery({
    queryKey: ["aircrafts"],
    queryFn: getAircrafts,
    staleTime: Infinity,
  });
}
