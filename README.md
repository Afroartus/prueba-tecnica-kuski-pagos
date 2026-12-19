# Analizador de imágenes con IA

Aplicación web para identificar el contenido de una fotografía. Al seleccionar una imagen JPEG o PNG y pulsar **Analizar**, el usuario ve la foto junto a una lista de etiquetas ordenadas por confianza, como «Perro» (98 %) y «Parque» (91 %).

**Verificación.** Se comprobó el análisis desde el navegador con la aplicación en Docker y una cuenta real de Imagga. En Insomnia, las versiones JPEG y PNG de una misma foto devolvieron las mismas diez etiquetas con pequeñas variaciones de confianza. Las pruebas automatizadas del adaptador simulan Imagga con un servidor HTTPS local y no consumen cuota.

## Ejecutar con Docker Compose

Desde la raíz del repositorio, crea la configuración si aún no tienes un archivo `.env`.

```sh
cp -n .env.example .env
```

Completa `IMAGGA_API_KEY` e `IMAGGA_API_SECRET` con las credenciales de tu [cuenta de Imagga](https://imagga.com/auth/signup). Compose las pasa al servidor al iniciar el contenedor. El archivo `.env` queda fuera de la compilación.

```sh
docker compose up --build
```

Abre [127.0.0.1:8080](http://127.0.0.1:8080). Si el puerto está ocupado, cambia `APP_PORT` en `.env` antes de arrancar y abre la dirección con el nuevo puerto. Go sirve la interfaz compilada y la API desde el mismo origen. El puerto solo se publica en el equipo local.

La primera compilación descarga las dependencias y ejecuta las pruebas de ambos componentes. Para detener y retirar el contenedor, ejecuta `docker compose down` en otra terminal. Si tienes Make, puedes usar `make up` y `make down` como atajos.

## Probar el backend

Con Go 1.25 o posterior, ejecuta estos comandos desde la raíz del repositorio. La primera ejecución descarga las dependencias de Go. Las pruebas funcionan sin credenciales, Docker ni conexión con Imagga.

```sh
cd backend
go test ./...
go vet ./...
```

El [servicio de análisis](backend/internal/analysis/service.go) define la interfaz `Labeler` para obtener etiquetas con una confianza entre 0 y 1. Así, cada proveedor puede adaptar su respuesta sin cambiar las reglas de selección. El servicio ordena las etiquetas de mayor a menor confianza y después aplica el límite. En caso de empate, conserva el orden del proveedor.

Las [pruebas unitarias](backend/internal/analysis/service_test.go) cubren también la lista vacía, los errores del proveedor y la cancelación antes de iniciar la consulta.

### Validación de imágenes

El [lector de archivos](backend/internal/httpapi/upload.go) acepta un único archivo en el campo `image`. El límite `MAX_IMAGE_BYTES` se aplica al archivo. El formulario completo dispone de 64 KiB adicionales para los encabezados y separadores multipart.

El lector identifica JPEG y PNG por su contenido. Primero comprueba las dimensiones frente a `MAX_IMAGE_PIXELS` y después decodifica la imagen completa para detectar archivos dañados. Los bytes originales se conservan en memoria para el análisis.

Desde `backend`, ejecuta `go test -v ./internal/httpapi` para probar los límites exactos, los archivos truncados y los formularios inválidos sin iniciar el servidor.

### Integración con Imagga

El [adaptador](backend/internal/imagga/client.go) envía la imagen mediante HTTPS y usa autenticación básica. El [conversor de etiquetas](backend/internal/imagga/response.go) divide la puntuación por 100 y busca el nombre en el idioma configurado. Si falta la traducción, usa el nombre en inglés cuando está disponible.

Las [pruebas del adaptador](backend/internal/imagga/client_test.go) utilizan un servidor local con credenciales ficticias. Verifican la petición multipart, las respuestas inválidas, los límites de tamaño, la cuota agotada y el tiempo de espera. Puedes ejecutarlas desde `backend` con `go test -v ./internal/imagga`.

[Powered by Imagga](https://imagga.com/)

## Ejecutar el frontend

Usa Node.js y pnpm con las versiones de [Tecnologías del proyecto](#tecnologías-del-proyecto). Prepara el archivo `.env` según la [configuración local](#configuración-local). Para probar la conexión con Go, deja la [API en ejecución](#arrancar-la-api). En una segunda terminal, desde la raíz del repositorio, ejecuta

```sh
cd frontend
pnpm install --frozen-lockfile
pnpm dev
```

Abre [localhost:5173](http://localhost:5173) para ver la página inicial. Vite usa `WEB_PORT` y reenvía las rutas `/api/` a Go mediante `APP_HOST` y `APP_PORT`. Los puertos deben ser distintos. Las credenciales de Imagga pertenecen al backend.

Para comprobar el proxy sin consumir cuota, envía un archivo vacío al puerto de Vite. La API debe devolver `400 invalid_image`.

```sh
curl -i -F 'image=@/dev/null;filename=empty.png' http://localhost:5173/api/analyze
```

### Verificar el frontend

Desde `frontend/`, ejecuta los siguientes comandos con las dependencias instaladas. No requieren credenciales ni un servidor activo.

```sh
pnpm check
pnpm test
pnpm build
```

El primer comando verifica los tipos y los componentes. Vitest verifica la configuración del proxy, el cliente HTTP y los tiempos de la animación de las barras. La compilación prerenderiza la página y escribe en `frontend/build/` los archivos estáticos. Para servirlos desde Go sin Docker, configura `STATIC_DIR=../frontend/build` al [arrancar la API](#arrancar-la-api) desde `backend`.

### Cliente de análisis

El [cliente HTTP](frontend/src/lib/analysis/client.ts) envía una imagen con `FormData` a `/api/analyze`. El navegador genera el separador multipart. No hay reintentos automáticos, ya que repetir una solicitud podría consumir cuota adicional.

Los [esquemas de Zod](frontend/src/lib/analysis/contract.ts) verifican los datos recibidos antes de que la interfaz los use. Una lista vacía es un resultado válido. Una confianza fuera del intervalo de 0 a 1 o enviada como texto invalida la respuesta. En caso de error, el cliente comprueba que el código corresponda al estado HTTP y la interfaz puede mostrar un [mensaje en español](frontend/src/lib/analysis/messages.ts) sin exponer el cuerpo original.

Para ejecutar solo las [pruebas del cliente](frontend/tests/analysis.test.ts), usa `pnpm test tests/analysis.test.ts` desde `frontend/`. Las pruebas sustituyen Fetch para reproducir respuestas válidas, errores HTTP, fallos de red y cancelaciones sin consumir cuota.

## Cómo probar el análisis desde el navegador

1. Abre la página con el frontend y la API en ejecución. La foto marcada como **Ejemplo**, su gráfico y el JSON usan [datos de ejemplo](frontend/src/lib/analysis/example.ts). Puedes explorarlos sin consumir cuota.
2. Pulsa **Elegir imagen** o arrastra [dog.jpg](docs/img-test/dog.jpg) a la página. La vista previa se genera en tu dispositivo. Los tres paneles permanecen visibles y se retiran los resultados anteriores. Puedes cambiar o quitar la foto antes de enviarla.
3. Pulsa **Analizar**. La API comprueba el formato, el tamaño y las dimensiones. Si la imagen es válida, la envía a Imagga. La onda de barras indica que la solicitud sigue en curso. Las puntuaciones aparecen cuando llega la respuesta. Cada envío puede consumir cuota, incluso si cancelas después de que Imagga reciba la solicitud.
4. En **Confianza por etiqueta**, cada número y color vincula una etiqueta con su barra. Los porcentajes se muestran con hasta dos decimales. Pasa el cursor por una etiqueta o enfócala con Tab para destacar su barra y la entrada correspondiente del JSON. Púlsala para fijar la selección y ver el valor original entre 0 y 1. Si activas la reducción de movimiento del sistema, las puntuaciones aparecen sin animación. En pantallas estrechas las barras se muestran en horizontal.
5. En **Respuesta JSON**, pulsa **Copiar** para obtener los datos validados del análisis con las puntuaciones sin redondear.
6. Pulsa **Cambiar imagen** para iniciar un análisis nuevo. Si la solicitud falla, **Reintentar** permite volver a enviar la misma foto.

Para probar un rechazo sin consultar a Imagga, usa [over-5MiB.png](docs/img-test/over-5MiB.png) con el límite predeterminado de 5 MiB. Al pulsar **Analizar**, debe aparecer el aviso de tamaño con la opción de cambiar de imagen.

## Contrato HTTP

`POST /api/analyze` recibe un formulario `multipart/form-data` con un único archivo en el campo `image`. La [especificación OpenAPI 3.0.3](contracts/openapi.yaml) define los formatos admitidos, los esquemas JSON y los ejemplos de respuesta.

Desde `backend`, ejecuta `go test -v ./internal/httpapi -run TestAnalyze` para enviar peticiones al [router de Gin](backend/internal/httpapi/analyze.go) en memoria. Las pruebas comprueban las respuestas JSON, la cancelación y que los archivos rechazados nunca lleguen al proveedor.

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
cp -n .env.example .env
```

Puedes revisar el contrato sin credenciales. Para realizar análisis reales, necesitarás una [cuenta de Imagga](https://imagga.com/auth/signup). Guarda la clave y el secreto en `.env`, que está excluido de Git. Solo el servidor debe tener acceso a estas credenciales.

El [punto de entrada](backend/cmd/api/main.go) lee el archivo `.env` de la raíz cuando se ejecuta desde `backend`. Las variables del proceso tienen prioridad, incluso cuando están vacías. Si ya tienes un archivo de una versión anterior, incorpora `APP_HOST` y `SERVER_READ_TIMEOUT` y usa `IMAGGA_BASE_URL` sin la ruta de etiquetado. El servidor valida la configuración antes de abrir el puerto.

### Arrancar la API

Después de configurar las credenciales, ejecuta desde la raíz del repositorio

```sh
cd backend
go run ./cmd/api
```

Con los valores de ejemplo, la API escucha en `127.0.0.1:8080`. Para probar sin enviar una foto ni consumir cuota, ejecuta en otra terminal

```sh
curl -i -F 'image=@/dev/null;filename=empty.png' http://127.0.0.1:8080/api/analyze
```

La respuesta esperada es HTTP 400 con `{"error":{"code":"invalid_image"}}`.

### Pruebas manuales con imágenes de ejemplo

Las cuatro imágenes están en [`docs/img-test/`](docs/img-test/). Con la API en ejecución y los límites de [`.env.example`](.env.example), puedes reproducir estos casos en Insomnia.

1. Crea una petición `POST` a `http://127.0.0.1:8080/api/analyze`.
2. En **Body → Multipart Form**, agrega un campo `image` de tipo **File**. Deja que Insomnia genere el encabezado `Content-Type` y el separador `boundary`.
3. Selecciona un archivo por petición y compara la respuesta con la tabla. Si Insomnia bloquea la lectura, autoriza la carpeta `docs/img-test/` en sus preferencias.

| Archivo | Resolución | Tamaño | Qué comprueba | Respuesta esperada |
| --- | --- | --- | --- | --- |
| [over-5MiB.png](docs/img-test/over-5MiB.png) | 3000 × 2000 | 5,73 MiB | Supera los 5 MiB permitidos | `413` · `image_too_large` |
| [over-20MP.png](docs/img-test/over-20MP.png) | 5000 × 4001 | 139 KiB | Supera los 20 millones de píxeles | `413` · `image_too_large` |
| [dog.png](docs/img-test/dog.png) | 1254 × 1254 | 2,56 MiB | Análisis de un PNG válido | `200` · JSON con `tags` |
| [dog.jpg](docs/img-test/dog.jpg) | 1254 × 1254 | 430 KiB | Análisis de la misma imagen en JPEG | `200` · JSON con `tags` |

**Consumo de cuota.** La API rechaza los dos primeros archivos antes de contactar a Imagga. Los dos últimos se envían al proveedor y pueden consumir cuota. Las etiquetas y puntuaciones pueden variar entre formatos.

Para probar errores de formulario, envía dos campos `image` con `dog.jpg` en la misma petición (`400 invalid_image`) o envía `dog.png` como cuerpo binario con `Content-Type: image/png` (`415 unsupported_media_type`).

También puedes ejecutar estas peticiones desde la raíz del repositorio. La segunda realiza un análisis real.

```sh
curl -i -F 'image=@docs/img-test/over-20MP.png' http://127.0.0.1:8080/api/analyze
curl -i -F 'image=@docs/img-test/dog.jpg' http://127.0.0.1:8080/api/analyze
```

### Variables de entorno

| Variable | Valor de ejemplo | Uso |
| --- | --- | --- |
| `APP_HOST` | `127.0.0.1` | Dirección IP de escucha local. |
| `SERVER_READ_TIMEOUT` | `30s` | Tiempo máximo de lectura de la petición y de espera entre solicitudes. |
| `APP_PORT` | `8080` | Puerto de la API y de la aplicación en Docker. |
| `STATIC_DIR` | Vacío | Directorio de la interfaz compilada. Vacío para ejecutar solo la API. Docker usa `/app/public`. |
| `WEB_PORT` | `5173` | Puerto de Vite durante el desarrollo. |
| `MAX_IMAGE_BYTES` | `5242880` | Tamaño máximo del archivo en bytes (5 MiB). |
| `MAX_IMAGE_PIXELS` | `20000000` | Límite de ancho × alto (20 megapíxeles). |
| `PROVIDER_TIMEOUT` | `15s` | Tiempo máximo de espera por consulta al proveedor. |
| `MAX_PROVIDER_RESPONSE_BYTES` | `1048576` | Tamaño máximo de la respuesta del proveedor en bytes (1 MiB). |
| `TAG_LIMIT` | `10` | Número máximo de etiquetas por respuesta. |
| `AI_PROVIDER` | `imagga` | Proveedor de análisis seleccionado. |
| `IMAGGA_BASE_URL` | `https://api.imagga.com` | URL base HTTPS de Imagga. El adaptador agrega `/v2/tags` y el idioma configurado. |
| `IMAGGA_API_KEY` | Sin valor | Clave de la cuenta de Imagga. |
| `IMAGGA_API_SECRET` | Sin valor | Secreto asociado a la clave. |
| `IMAGGA_LANGUAGE` | `es` | Idioma solicitado para las etiquetas. |

## Tecnologías del proyecto

| Área | Tecnologías |
| --- | --- |
| Caso de uso y pruebas actuales | Go 1.25 o posterior, con la biblioteca estándar |
| Adaptador de etiquetado | Imagga Tagging V2 |
| API HTTP | Gin 1.12.0 |
| Lectura de `.env` | godotenv 1.5.1 |
| Entorno web utilizado | Node.js 26.13.1 y pnpm 12.21.0 |
| Interfaz | Svelte 5.61.1, SvelteKit 2.70.4, TypeScript 6.0.3 y Tailwind CSS 4.3.5 |
| Compilación y pruebas web | Vite 8.4.4, adapter-static 3.0.11 y Vitest 4.1.12 |
| Validación de respuestas | Zod 4.6.7 |
| Distribución | Docker y Docker Compose |
