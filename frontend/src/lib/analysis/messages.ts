import type { RequestError } from './client';

export const errorMessages: Record<RequestError, string> = {
  invalid_image: 'No pudimos leer la imagen. Elige otro archivo JPEG o PNG.',
  image_too_large: 'La imagen supera el límite de tamaño o de píxeles. Prueba con una más pequeña.',
  unsupported_media_type: 'Elige una imagen en formato JPEG o PNG.',
  internal_error: 'El servidor no pudo completar el análisis. Inténtalo de nuevo.',
  provider_error: 'El servicio de análisis no pudo procesar la imagen. Vuelve a intentarlo.',
  provider_unavailable: 'El servicio de análisis no está disponible. Inténtalo más tarde.',
  provider_timeout: 'El análisis tardó demasiado. Vuelve a intentarlo.',
  network_error: 'Se perdió la conexión con el servidor. Comprueba tu conexión e inténtalo de nuevo.',
  invalid_response: 'La respuesta del servidor no es válida. Inténtalo de nuevo.',
  canceled: 'Cancelaste el análisis. Puedes volver a intentarlo.'
};
