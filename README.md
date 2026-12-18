# Analizador de imágenes con IA

Aplicación web para identificar el contenido de una fotografía. Al seleccionar una imagen JPEG o PNG y pulsar **Analizar**, el usuario podrá ver la foto junto a una lista de etiquetas ordenadas por confianza, como «Perro» (98 %) y «Parque» (91 %).

> **Estado del proyecto** · El [contrato de la API](contracts/openapi.yaml) y la [plantilla de configuración](.env.example) están disponibles para revisión. El servidor, la interfaz y la integración con el proveedor de IA están pendientes de implementación.

## Cómo funcionará el análisis

1. **Selección.** El navegador mostrará una vista previa local. La imagen se enviará al servidor solo cuando el usuario pulse **Analizar**.
2. **Validación.** El servidor comprobará el formato, el tamaño del archivo y las dimensiones de la imagen antes de enviarla al proveedor externo. Los límites de bytes y píxeles se aplicarán por separado porque una foto muy comprimida puede ocupar mucha memoria al decodificarse.
3. **Etiquetado.** El servidor consultará a Imagga y convertirá las puntuaciones a una escala de 0 a 1. La interfaz mostrará el progreso de la consulta y presentará los resultados como porcentajes.

## Contrato HTTP

`POST /api/analyze` recibe un formulario `multipart/form-data` con un único archivo en el campo `image`. La [especificación OpenAPI 3.0.3](contracts/openapi.yaml) define los formatos admitidos, los esquemas JSON y los ejemplos de respuesta.

### Análisis completado

Ejemplo de respuesta `200 OK` para una foto de un perro en un parque.

```json
{
  "tags": [
    { "label": "Perro", "confidence": 0.98 },
    { "label": "Parque", "confidence": 0.91 }
  ]
}
```

Cada etiqueta contiene un nombre (`label`) y su nivel de confianza (`confidence`). Si el análisis termina sin identificar elementos, la API devuelve `200 OK` con `{"tags": []}`.

### Errores

El estado HTTP indica la categoría del fallo. El campo `error.code` permite a la interfaz decidir qué mensaje mostrar. Por ejemplo, si la imagen supera el límite de píxeles, la API responde con `413` y `{"error":{"code":"image_too_large"}}`.

| HTTP | Código | Motivo |
| --- | --- | --- |
| 400 | `invalid_image` | Formulario mal formado o archivo ausente, vacío, duplicado o corrupto. |
| 413 | `image_too_large` | La imagen excede el límite de bytes o de píxeles. |
| 415 | `unsupported_media_type` | El tipo de petición o el formato de imagen no es compatible. |
| 500 | `internal_error` | El servidor encontró un error inesperado. |
| 502 | `provider_error` | El proveedor falló o devolvió una respuesta incompatible. |
| 503 | `provider_unavailable` | Se agotó la cuota o el proveedor está temporalmente fuera de servicio. |
| 504 | `provider_timeout` | El proveedor superó el tiempo de espera. |

## Configuración local

Para preparar el entorno en un clon nuevo, copia la plantilla desde la raíz del repositorio.

```sh
cp .env.example .env
```

Puedes revisar el contrato sin credenciales. Para realizar análisis reales, necesitarás una [cuenta de Imagga](https://imagga.com/auth/signup). Guarda la clave y el secreto en `.env`, que está excluido de Git. Solo el servidor debe tener acceso a estas credenciales.

| Variable | Valor de ejemplo | Uso |
| --- | --- | --- |
| `APP_PORT` | `8080` | Puerto de la API y de la aplicación en Docker. |
| `WEB_PORT` | `5173` | Puerto de Vite durante el desarrollo. |
| `MAX_IMAGE_BYTES` | `5242880` | Tamaño máximo del archivo en bytes (5 MiB). |
| `MAX_IMAGE_PIXELS` | `20000000` | Límite de ancho × alto (20 megapíxeles). |
| `PROVIDER_TIMEOUT` | `15s` | Tiempo máximo de espera por consulta al proveedor. |
| `TAG_LIMIT` | `10` | Número máximo de etiquetas por respuesta. |
| `AI_PROVIDER` | `imagga` | Proveedor de análisis seleccionado. |
| `IMAGGA_TAGS_URL` | `https://api.imagga.com/v2/tags` | Endpoint de etiquetado de Imagga. |
| `IMAGGA_API_KEY` | Sin valor | Clave de la cuenta de Imagga. |
| `IMAGGA_API_SECRET` | Sin valor | Secreto asociado a la clave. |
| `IMAGGA_LANGUAGE` | `es` | Idioma solicitado para las etiquetas. |

## Tecnologías previstas

| Área | Tecnologías |
| --- | --- |
| API y análisis | Go, Gin e Imagga Tagging V2 |
| Interfaz y validación de respuestas | Svelte 5, SvelteKit, TypeScript, Tailwind CSS y Zod |
| Desarrollo y pruebas | Vite, pnpm, Vitest y los paquetes de Go `testing` y `net/http/httptest` |
| Ejecución local | Docker y Docker Compose |
