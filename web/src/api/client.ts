export type ApiErrorBody = {
  error: {
    code: string;
    message: string;
    details?: string[];
  };
};

export class ApiError extends Error {
  readonly code: string;
  readonly details: string[];

  constructor(code: string, message: string, details: string[] = []) {
    super(message);
    this.name = "ApiError";
    this.code = code;
    this.details = details;
  }
}

function isApiErrorBody(value: unknown): value is ApiErrorBody {
  if (!value || typeof value !== "object") return false;
  const err = (value as ApiErrorBody).error;
  return (
    !!err &&
    typeof err === "object" &&
    typeof err.code === "string" &&
    typeof err.message === "string"
  );
}

/** Thin fetch wrapper: cookies included, maps {"error":{code,message}} to ApiError. */
export async function apiFetch<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  if (init.body && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  const res = await fetch(path, {
    ...init,
    credentials: "include",
    headers,
  });

  if (res.status === 204) {
    return undefined as T;
  }

  const text = await res.text();
  let data: unknown = undefined;
  if (text) {
    try {
      data = JSON.parse(text) as unknown;
    } catch {
      throw new ApiError("invalid_response", "Respons server tidak valid");
    }
  }

  if (!res.ok) {
    if (isApiErrorBody(data)) {
      const details = Array.isArray(data.error.details)
        ? data.error.details.filter((d): d is string => typeof d === "string")
        : [];
      throw new ApiError(data.error.code, data.error.message, details);
    }
    throw new ApiError("http_error", "Permintaan gagal");
  }

  return data as T;
}
