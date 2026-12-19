# Analizador de imágenes con IA

Selecciona una foto JPEG o PNG y pulsa **Analizar** para ver la imagen, un gráfico de confianza por etiqueta y la respuesta JSON. La aplicación admite por defecto hasta **5 MiB y 20 megapíxeles** por imagen.

La vista previa es local. Al solicitar el análisis, el servidor valida la imagen y la envía a [Imagga](https://imagga.com/). Las etiquetas describen la foto en conjunto y pueden contener errores.

[Inicio rápido](#inicio-rápido) · [Desarrollo local](#desarrollo-local) · [Pruebas](#pruebas) · [API](#contrato-http) · [Configuración](#variables-de-entorno) · [Versiones](#tecnologías-del-proyecto)

## Inicio rápido

Para ejecutar la aplicación completa basta con **Docker y Docker Compose**. Los comandos usan una terminal compatible con Bash. Para analizar fotos necesitas conexión a Internet y una [cuenta de Imagga](https://imagga.com/auth/signup) con cuota disponible.

### 1. Preparar el entorno

Si ya tienes el repositorio, ve a su raíz y omite los dos primeros comandos. Crea `.env` solo si aún no existe.

```sh
git clone https://github.com/Afroartus/prueba-tecnica-kuski-pagos.git
cd prueba-tecnica-kuski-pagos
cp -n .env.example .env
```

En `.env`, completa `IMAGGA_API_KEY` e `IMAGGA_API_SECRET` con tus credenciales. Deja `IMAGGA_LANGUAGE=es` para pedir etiquetas en español o usa `en` para inglés. Git y el contexto de compilación de Docker excluyen `.env`. Compose entrega las credenciales al servidor al iniciar el contenedor.

### 2. Iniciar con Docker Compose

```sh
docker compose up --build
```

La primera compilación instala las dependencias y ejecuta las pruebas de ambos componentes. Abre [127.0.0.1:8080](http://127.0.0.1:8080). Go sirve la interfaz compilada y la API desde el mismo origen. El puerto solo se publica en el equipo local.

Para detener y retirar el contenedor, ejecuta `docker compose down` desde la raíz en otra terminal. Si tienes Make, puedes usar `make up` y `make down` como atajos.

### 3. Probar la aplicación

La página de inicio reúne los requisitos, los criterios de calidad y los puntos adicionales de la prueba. Selecciona un punto para ver cómo se implementó y consultar los enlaces al código, las pruebas o la documentación.

Pulsa **Probar aplicación** para abrir el analizador o entra directamente en [127.0.0.1:8080/analyze](http://127.0.0.1:8080/analyze). El enlace **Presentación** te devuelve a la guía.

1. Explora la foto marcada como **Ejemplo**. El gráfico y el JSON usan [datos de ejemplo](frontend/src/lib/analysis/example.ts) y no consumen cuota.
2. Pulsa **Elegir imagen** o arrastra [dog.jpg](docs/img-test/dog.jpg). Pulsa **Analizar** y espera a que termine la animación. Cada envío válido puede consumir cuota, incluso si cancelas después de que Imagga reciba la solicitud.
3. En **Confianza por etiqueta**, enfoca una etiqueta con Tab o pasa el cursor para destacar su barra y su entrada en el JSON. Púlsala para fijar la selección y ver la confianza original entre 0 y 1. El gráfico muestra porcentajes con hasta dos decimales.
4. Usa **Copiar** para guardar la respuesta en el portapapeles o **Cambiar imagen** para probar otra foto.

Para comprobar un rechazo sin gastar cuota, selecciona [over-5MiB.png](docs/img-test/over-5MiB.png) con los límites predeterminados. Tras pulsar **Analizar**, verás un aviso de tamaño. Elige **Cambiar imagen** y selecciona una más pequeña.

## Desarrollo local

Como alternativa a Docker, usa Go 1.25 o posterior, Node.js 26 y pnpm 12.21.0. Prepara el mismo `.env` del inicio rápido. Si Docker sigue usando el puerto de la API, ejecuta `docker compose down` antes de continuar.

**Terminal 1 · API**. Desde la raíz del repositorio, ejecuta

```sh
cd backend
go mod download
go run ./cmd/api
```

La API escucha en `127.0.0.1:8080`. El [servidor](backend/cmd/api/main.go) lee `../.env` desde `backend/`. Las variables del proceso tienen prioridad, incluso cuando están vacías.

**Terminal 2 · Interfaz**. Desde la raíz del repositorio, ejecuta

```sh
cd frontend
pnpm install --frozen-lockfile
pnpm dev
```

Abre la [presentación](http://localhost:5173) o el [analizador](http://localhost:5173/analyze). Vite usa `WEB_PORT` y reenvía las rutas `/api/` a Go mediante `APP_HOST` y `APP_PORT`. Los puertos deben ser distintos. Para detener ambos procesos, pulsa Ctrl+C en cada terminal.

## Pruebas

Las pruebas automatizadas funcionan sin credenciales ni cuota. La instalación inicial de dependencias requiere conexión. Ejecuta cada bloque desde la raíz.

```sh
cd backend
go test ./...
go vet ./...
```

Las [pruebas del servicio](backend/internal/analysis/service_test.go) cubren el orden de las etiquetas, el límite, la lista vacía y la cancelación. Las [pruebas del adaptador](backend/internal/imagga/client_test.go) simulan Imagga con un servidor HTTPS local para comprobar la autenticación, la cuota agotada, las respuestas inválidas y los tiempos de espera.

```sh
cd frontend
pnpm install --frozen-lockfile
pnpm check
pnpm test
pnpm build
```

El primer chequeo valida los tipos y los componentes. Vitest prueba el proxy, el [cliente HTTP](frontend/tests/analysis.test.ts) y la animación de las barras. La compilación genera los archivos estáticos en `frontend/build/`. Para servirlos desde Go sin Docker, configura `STATIC_DIR=../frontend/build` antes de iniciar la API desde `backend/`.

### Comprobar la conexión sin consumir cuota

Con la aplicación en ejecución, envía un archivo vacío. La respuesta esperada es HTTP 400 con `{"error":{"code":"invalid_image"}}`. Para comprobar también el proxy de Vite en desarrollo, sustituye la dirección por `http://localhost:5173/api/analyze`.

```sh
curl -i -F 'image=@/dev/null;filename=empty.png' http://127.0.0.1:8080/api/analyze
```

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

Para hacer un análisis real desde la raíz, ajusta el puerto si cambiaste `APP_PORT`. Esta petición consume cuota si llega a Imagga.

```sh
APP_PORT=8080
IMAGE_PATH=docs/img-test/dog.jpg
curl --fail-with-body -F "image=@${IMAGE_PATH}" "http://127.0.0.1:${APP_PORT}/api/analyze"
```

Se comprobó el flujo desde el navegador con Docker e Imagga. En Insomnia, las dos versiones de la foto del perro devolvieron las mismas diez etiquetas con pequeñas variaciones de confianza.

## Contrato HTTP

`POST /api/analyze` recibe un formulario `multipart/form-data` con un único archivo en el campo `image`. La [especificación OpenAPI 3.0.3](contracts/openapi.yaml) define los formatos admitidos, los esquemas JSON y los ejemplos de respuesta.

Desde `backend`, ejecuta `go test -v ./internal/httpapi -run TestAnalyze` para enviar peticiones al [router de Gin](backend/internal/httpapi/router.go) en memoria. Las pruebas comprueban las respuestas JSON, la cancelación y que los archivos rechazados nunca lleguen al proveedor.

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

## Recorrido de una solicitud

1. El [cliente de SvelteKit](frontend/src/lib/analysis/client.ts) envía la imagen con `FormData`. El navegador genera el separador del formulario. Los reintentos son manuales para evitar consumos adicionales.
2. El [lector de Go](backend/internal/httpapi/upload.go) verifica el formato por contenido, el tamaño y las dimensiones antes de decodificar la imagen completa. El límite de bytes se aplica al archivo. El formulario dispone de 64 KiB adicionales para encabezados y separadores.
3. El [servicio](backend/internal/analysis/service.go) solicita etiquetas a través de la interfaz `Labeler`. El [adaptador de Imagga](backend/internal/imagga/client.go) envía la imagen por HTTPS y el [conversor](backend/internal/imagga/response.go) normaliza la confianza al intervalo de 0 a 1. Si falta la traducción, usa el nombre en inglés cuando está disponible.
4. El servicio ordena las etiquetas por confianza descendente, conserva el orden original en empates y aplica `TAG_LIMIT`. El navegador [valida la respuesta con Zod](frontend/src/lib/analysis/contract.ts) y muestra los resultados o un [mensaje de error](frontend/src/lib/analysis/messages.ts).

[Powered by Imagga](https://imagga.com/)

## Problemas frecuentes

| Síntoma | Qué revisar |
| --- | --- |
| Compose solicita una clave o el servidor no arranca | Comprueba que `.env` esté en la raíz y que ambas credenciales tengan valor. Revisa si hay variables exportadas que las sobrescriban. |
| Puerto ocupado o página inaccesible | Comprueba `docker compose ps`. Si el puerto está ocupado, ejecuta `docker compose down`, cambia `APP_PORT` en `.env` y vuelve a ejecutar `docker compose up --build`. Abre la URL con el nuevo puerto. |
| La API devuelve 413 o 415 | Usa un JPEG o PNG que respete ambos límites. Reintentar el mismo archivo puede volver a mostrar la animación, pero el servidor lo rechazará antes de consultar a Imagga. |
| El análisis devuelve 502, 503 o 504 | Comprueba las credenciales, la cuota disponible y la conexión a Imagga. Si el fallo es temporal, espera antes de reintentar. |

## Variables de entorno

| Variable | Valor de ejemplo | Uso |
| --- | --- | --- |
| `APP_HOST` | `127.0.0.1` | IP de escucha en desarrollo. Compose usa `0.0.0.0` dentro del contenedor. |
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
| Backend | Go 1.25 en Docker y 1.27.5 en desarrollo local |
| Adaptador de etiquetado | Imagga Tagging V2 |
| API HTTP | Gin 1.12.0 |
| Lectura de `.env` | godotenv 1.5.1 |
| Entorno web utilizado | Node.js 26.13.1 y pnpm 12.21.0 |
| Interfaz | Svelte 5.61.1, SvelteKit 2.70.4, TypeScript 6.0.3 y Tailwind CSS 4.3.5 |
| Compilación y pruebas web | Vite 8.4.4, adapter-static 3.0.11 y Vitest 4.1.12 |
| Validación de respuestas | Zod 4.6.7 |
| Distribución | Docker Engine 29.9.3 y Docker Compose 5.7.1 |
