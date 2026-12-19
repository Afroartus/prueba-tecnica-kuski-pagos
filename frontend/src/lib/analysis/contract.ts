import { z } from 'zod';

const tagSchema = z.object({
  label: z.string().trim().min(1),
  confidence: z.number().min(0).max(1)
});

export const analysisSchema = z.object({
  tags: z.array(tagSchema)
});

export type Analysis = z.infer<typeof analysisSchema>;

const errorCodeSchema = z.enum([
  'invalid_image',
  'image_too_large',
  'unsupported_media_type',
  'internal_error',
  'provider_error',
  'provider_unavailable',
  'provider_timeout'
]);

export type ApiErrorCode = z.infer<typeof errorCodeSchema>;

export const failureSchema = z.object({
  error: z.object({
    code: errorCodeSchema
  })
});

export const statusByCode: Record<ApiErrorCode, number> = {
  invalid_image: 400,
  image_too_large: 413,
  unsupported_media_type: 415,
  internal_error: 500,
  provider_error: 502,
  provider_unavailable: 503,
  provider_timeout: 504
};
