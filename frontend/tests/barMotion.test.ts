import { describe, expect, it } from 'vitest';
import { barProgress } from '../src/lib/analysis/barMotion';

describe('bar animation', () => {
  it('starts each bar 60 ms after the preceding one', () => {
    expect(barProgress(90, 0)).toBeGreaterThan(barProgress(90, 1));
    expect(barProgress(90, 1)).toBeGreaterThan(0);
    expect(barProgress(90, 2)).toBe(0);
  });

  it('reaches the exact target after 650 ms and stays there', () => {
    expect(barProgress(649, 0)).toBeLessThan(1);
    expect(barProgress(650, 0)).toBe(1);
    expect(barProgress(650, 1)).toBeLessThan(1);
    expect(barProgress(710, 1)).toBe(1);
    expect(barProgress(Infinity, 1)).toBe(1);
  });

  it('caps the delay for large responses', () => {
    expect(barProgress(1190, 999)).toBe(1);
  });
});
