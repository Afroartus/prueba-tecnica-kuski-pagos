import { analysisSchema, failureSchema, statusByCode } from './contract';
import type { Analysis, ApiErrorCode } from './contract';

export type RequestError = ApiErrorCode | 'network_error' | 'invalid_response' | 'canceled';

export type Result<T> =
  | { success: true; data: T }
  | { success: false; error: RequestError };

function failure(error: RequestError): Result<never> {
  return {
    success: false,
    error
  };
}

function parseResponse(response: Response, body: unknown): Result<Analysis> {
  if (!response.ok) {
    const parsed = failureSchema.safeParse(body);
    if (!parsed.success) return failure('invalid_response');

    const code = parsed.data.error.code;
    if (statusByCode[code] !== response.status) return failure('invalid_response');
    return failure(code);
  }

  const parsed = analysisSchema.safeParse(body);
  if (response.status !== 200 || !parsed.success) return failure('invalid_response');

  return {
    success: true,
    data: parsed.data
  };
}

export async function analyzeImage(file: File, signal?: AbortSignal): Promise<Result<Analysis>> {
  if (signal?.aborted) return failure('canceled');

  const form = new FormData();
  form.append('image', file);

  let response: Response;
  let body: unknown;
  try {
    response = await fetch('/api/analyze', {
      method: 'POST',
      body: form,
      signal
    });
    body = await response.json();
  } catch (error) {
    if (signal?.aborted) return failure('canceled');
    if (error instanceof SyntaxError) return failure('invalid_response');
    return failure('network_error');
  }

  return parseResponse(response, body);
}
