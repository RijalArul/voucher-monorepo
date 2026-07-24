import type {
  Aircraft,
  CheckRequest,
  CheckResponse,
  GenerateRequest,
  GenerateResponse,
} from "@/types/api";

const BASE_URL = import.meta.env.VITE_API_URL ?? "http://localhost:8080/api";

/** ApiError carries the HTTP status so callers can tell a dedup conflict (409)
 *  apart from a validation error (400) without parsing the message. */
export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let res: Response;
  try {
    res = await fetch(`${BASE_URL}${path}`, {
      headers: { "Content-Type": "application/json" },
      ...init,
    });
  } catch {
    throw new ApiError("Cannot reach the server. Is the backend running?", 0);
  }

  const body = await res.json().catch(() => null);

  if (!res.ok) {
    const message =
      body && typeof body.error === "string"
        ? body.error
        : `Request failed (${res.status})`;
    throw new ApiError(message, res.status);
  }

  return body as T;
}

export function getAircrafts(): Promise<Aircraft[]> {
  return request<Aircraft[]>("/aircrafts");
}

export function checkVoucher(payload: CheckRequest): Promise<CheckResponse> {
  return request<CheckResponse>("/check", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export function generateVoucher(
  payload: GenerateRequest,
): Promise<GenerateResponse> {
  return request<GenerateResponse>("/generate", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}
