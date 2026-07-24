import { useMutation } from "@tanstack/react-query";

import { ApiError, checkVoucher, generateVoucher } from "@/lib/api";
import type { GenerateRequest, GenerateResponse } from "@/types/api";

export const DUPLICATE_MESSAGE =
  "A voucher has already been generated for this flight and date.";

/** Runs the full flow: check for an existing voucher first, then generate.
 *  The check is a fast path for the common case — the backend still enforces
 *  uniqueness, so a 409 from generate is mapped to the same message. */
export function useGenerateVoucher() {
  return useMutation<GenerateResponse, ApiError, GenerateRequest>({
    mutationFn: async (payload) => {
      const { exists } = await checkVoucher({
        flightNumber: payload.flightNumber,
        date: payload.date,
      });

      if (exists) {
        throw new ApiError(DUPLICATE_MESSAGE, 409);
      }

      try {
        return await generateVoucher(payload);
      } catch (err) {
        if (err instanceof ApiError && err.status === 409) {
          throw new ApiError(DUPLICATE_MESSAGE, 409);
        }
        throw err;
      }
    },
  });
}
