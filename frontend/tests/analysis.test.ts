import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { analyzeImage } from '../src/lib/analysis/client';
import { errorMessages } from '../src/lib/analysis/messages';

const image = new File(['sample'], 'dog.png', { type: 'image/png' });
const fetchMock = vi.fn<typeof fetch>();

beforeEach(() => {
  vi.stubGlobal('fetch', fetchMock);
});

afterEach(() => {
  vi.unstubAllGlobals();
  fetchMock.mockReset();
});

describe('analyzeImage', () => {
  it('posts only the selected file and lets Fetch set the multipart boundary', async () => {
    const body = {
      tags: [
        { label: 'Dog', confidence: 1 },
        { label: 'Grass', confidence: 0 }
      ]
    };
    fetchMock.mockResolvedValueOnce(Response.json(body));
    const signal = new AbortController().signal;

    const result = await analyzeImage(image, signal);

    expect(result).toEqual({ success: true, data: body });
    expect(fetchMock).toHaveBeenCalledExactlyOnceWith('/api/analyze', {
      method: 'POST',
      body: expect.any(FormData),
      signal
    });
    const form = fetchMock.mock.calls[0]?.[1]?.body;
    if (!(form instanceof FormData)) throw new Error('Expected multipart body');
    expect([...form.keys()]).toEqual(['image']);
    expect(form.get('image')).toBe(image);
  });

  it('accepts a successful analysis with no tags', async () => {
    fetchMock.mockResolvedValueOnce(Response.json({ tags: [] }));
    expect(await analyzeImage(image)).toEqual({
      success: true,
      data: { tags: [] }
    });
  });

  it.each([
    [400, 'invalid_image'],
    [413, 'image_too_large'],
    [415, 'unsupported_media_type'],
    [500, 'internal_error'],
    [502, 'provider_error'],
    [503, 'provider_unavailable'],
    [504, 'provider_timeout']
  ] as const)('translates HTTP %i to %s without leaking details', async (status, code) => {
    const body = { error: { code, message: 'private details' } };
    fetchMock.mockResolvedValueOnce(Response.json(body, { status }));

    expect(await analyzeImage(image)).toEqual({
      success: false,
      error: code
    });
    expect(errorMessages[code]).not.toContain('private details');
  });

  it.each([
    { tags: null },
    { tags: [{ label: '  ', confidence: 1 }] },
    { tags: [{ label: 'Dog' }] },
    { tags: [{ label: 'Dog', confidence: '0.9' }] },
    { tags: [{ label: 'Dog', confidence: -0.1 }] },
    { tags: [{ label: 'Dog', confidence: 1.1 }] },
    { error: { code: 'invalid_image' } }
  ])('rejects malformed success payloads %j', async (body) => {
    fetchMock.mockResolvedValueOnce(Response.json(body));
    expect(await analyzeImage(image)).toEqual({
      success: false,
      error: 'invalid_response'
    });
  });

  it.each([
    [400, { error: { code: 'unknown_code' } }],
    [503, { error: { code: 'provider_timeout' } }],
    [500, { tags: [] }],
    [201, { tags: [] }]
  ] as const)('rejects an unexpected payload for HTTP %i', async (status, body) => {
    fetchMock.mockResolvedValueOnce(Response.json(body, { status }));
    expect(await analyzeImage(image)).toEqual({
      success: false,
      error: 'invalid_response'
    });
  });

  it('handles non-JSON responses from a proxy', async () => {
    fetchMock.mockResolvedValueOnce(new Response('<html>private details</html>', { status: 502 }));
    expect(await analyzeImage(image)).toEqual({
      success: false,
      error: 'invalid_response'
    });
  });

  it('does not retry an upload after a network failure', async () => {
    fetchMock.mockRejectedValueOnce(new TypeError('private details'));
    expect(await analyzeImage(image)).toEqual({
      success: false,
      error: 'network_error'
    });
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it('skips the upload when already canceled', async () => {
    const result = await analyzeImage(image, AbortSignal.abort());
    expect(result).toEqual({ success: false, error: 'canceled' });
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it('distinguishes cancellation during the upload from a network failure', async () => {
    const controller = new AbortController();
    fetchMock.mockImplementationOnce(async () => {
      controller.abort();
      throw controller.signal.reason;
    });
    const result = await analyzeImage(image, controller.signal);
    expect(result).toEqual({ success: false, error: 'canceled' });
  });
});
