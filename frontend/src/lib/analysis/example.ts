import type { Analysis } from './contract';

export const example: Analysis = {
  tags: [
    { label: 'perro perdiguero de oro', confidence: 1 },
    { label: 'Retriever', confidence: 1 },
    { label: 'perro deportivo', confidence: 1 },
    { label: 'perro', confidence: 1 },
    { label: 'perro de caza', confidence: 0.776724853515625 },
    { label: 'mascota', confidence: 0.717408065795898 },
    { label: 'canino', confidence: 0.6189075469970701 },
    { label: 'cachorro', confidence: 0.5269285964965821 },
    { label: 'lindo', confidence: 0.49588092803955097 },
    { label: 'oro', confidence: 0.430765571594238 }
  ]
};
