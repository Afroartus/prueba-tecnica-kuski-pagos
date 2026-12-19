import { cubicOut } from 'svelte/easing';

export const duration = 650;

export function delay(index: number) {
  return Math.min(index, 9) * 60;
}

export function barProgress(elapsed: number, index: number) {
  const fraction = (elapsed - delay(index)) / duration;
  return cubicOut(Math.min(1, Math.max(0, fraction)));
}
