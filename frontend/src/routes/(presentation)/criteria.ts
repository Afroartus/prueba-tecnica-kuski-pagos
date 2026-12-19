export const repository = 'https://github.com/Afroartus/prueba-tecnica-kuski-pagos';

export type Criterion = {
  title: string;
  evidence: string;
  links: Record<string, string>;
};

export const sections: Record<string, Criterion[]> = {
  Requisitos: [
    {
      title: 'API de análisis',
      evidence: 'Go y Gin reciben una imagen por POST /api/analyze en el campo image de un formulario multipart. La API devuelve las etiquetas en JSON, ordenadas por confianza.',
      links: { 'Ver endpoint': '/blob/main/backend/internal/httpapi/analyze.go', 'Contrato OpenAPI': '/blob/main/contracts/openapi.yaml' }
    },
    {
      title: 'Integración con Imagga',
      evidence: 'El servidor envía la foto a Imagga y convierte las puntuaciones al intervalo de 0 a 1. La consulta real se comprobó con imágenes JPEG y PNG.',
      links: { 'Cliente de Imagga': '/blob/main/backend/internal/imagga/client.go', 'Ver conversión': '/blob/main/backend/internal/imagga/response.go' }
    },
    {
      title: 'Credenciales de entorno',
      evidence: 'El servidor lee la clave y el secreto desde el entorno. La plantilla se entrega sin valores privados y Docker excluye .env de la compilación.',
      links: { 'Plantilla': '/blob/main/.env.example', 'Configuración': '/blob/main/backend/cmd/api/config.go' }
    },
    {
      title: 'Interfaz y resultados',
      evidence: 'SvelteKit permite elegir o arrastrar una foto, iniciar el análisis y seguir el progreso. La imagen permanece junto al gráfico de etiquetas y la respuesta JSON.',
      links: { 'Ver interfaz': '/blob/main/frontend/src/routes/analyze/+page.svelte', 'Ver gráfico': '/blob/main/frontend/src/lib/analysis/ConfidenceList.svelte' }
    },
    {
      title: 'Comunicación asíncrona',
      evidence: 'Fetch envía el archivo a la API sin recargar la página. El usuario puede cancelar la petición y Zod valida la respuesta antes de mostrarla.',
      links: { 'Cliente HTTP': '/blob/main/frontend/src/lib/analysis/client.ts', 'Esquemas': '/blob/main/frontend/src/lib/analysis/contract.ts' }
    },
    {
      title: 'Git, ramas y entregables',
      evidence: 'El repositorio público incluye las ramas integradas mediante pull requests, el historial de cambios y el README con versiones, instalación y configuración.',
      links: { 'Historial': '/commits/main/', 'PR integradas': '/pulls?q=is%3Apr+is%3Amerged', 'README': '/blob/main/README.md' }
    },
  ],
  Calidad: [
    {
      title: 'Flujo completo',
      evidence: 'En el analizador, selecciona dog.jpg y pulsa Analizar. Comprueba la vista previa, el progreso y las etiquetas. Esta prueba usa cuota de Imagga.',
      links: { 'Imágenes de prueba': '/tree/main/docs/img-test' }
    },
    {
      title: 'Organización del código',
      evidence: 'El servicio de análisis ordena y limita las etiquetas. La interfaz Labeler permite sustituir Imagga sin modificar esas reglas. El frontend separa la petición, la validación y la vista.',
      links: { 'Servicio': '/blob/main/backend/internal/analysis/service.go', 'Frontend': '/tree/main/frontend/src/lib/analysis' }
    },
    {
      title: 'Manejo de errores',
      evidence: 'La API diferencia archivos inválidos, límites, fallos del proveedor y tiempos de espera. Si el archivo excede el límite, elige otra imagen. Reintentar puede volver a mostrar el escáner.',
      links: { 'Mensajes': '/blob/main/frontend/src/lib/analysis/messages.ts', 'Pruebas HTTP': '/blob/main/backend/internal/httpapi/analyze_test.go' }
    },
    {
      title: 'Historial de cambios',
      evidence: 'Las entregas separan el contrato, el servicio, la integración con Imagga, la interfaz y Docker. Consulta los cambios de cada rama en las PR integradas.',
      links: { 'Commits': '/commits/main/', 'Pull requests': '/pulls?q=is%3Apr+is%3Amerged' }
    },
    {
      title: 'Guía de ejecución',
      evidence: 'Se verificaron las instrucciones desde una copia limpia, tanto con Docker Compose como con Go y Vite en dos terminales.',
      links: { 'Inicio rápido': '#inicio-rápido', 'Desarrollo local': '#desarrollo-local' }
    },
    {
      title: 'Experiencia de uso',
      evidence: 'La interfaz muestra el progreso, permite cancelar y destaca la etiqueta, su barra y el valor en JSON al recorrer los resultados con el teclado.',
      links: { 'Ver interacción': '/blob/main/frontend/src/lib/analysis/ConfidenceList.svelte' }
    },
  ],
  Extras: [
    {
      title: 'Docker y Compose',
      evidence: 'Una compilación en etapas genera la interfaz y el ejecutable de Go. El contenedor sirve ambos en un solo puerto local.',
      links: { 'Dockerfile': '/blob/main/Dockerfile', 'Compose': '/blob/main/docker-compose.yml' }
    },
    {
      title: 'Pruebas automatizadas',
      evidence: 'Las pruebas de Go cubren la API y el servicio. Un servidor HTTPS local simula Imagga sin consumir cuota. Vitest comprueba el cliente y el gráfico.',
      links: { 'Pruebas de la API': '/blob/main/backend/internal/httpapi/analyze_test.go', 'Pruebas de Imagga': '/blob/main/backend/internal/imagga/client_test.go', 'Frontend': '/tree/main/frontend/tests' }
    },
    {
      title: 'Diseño adaptable',
      evidence: 'En pantallas estrechas el gráfico usa barras horizontales. Se probó a 320 px con etiquetas largas y se respetan las preferencias de movimiento reducido.',
      links: { 'Gráfico': '/blob/main/frontend/src/lib/analysis/ConfidenceList.svelte', 'Estilos': '/blob/main/frontend/src/app.css' }
    },
    {
      title: 'Validación de imágenes',
      evidence: 'Go verifica el formato por contenido, el tamaño y la cantidad de píxeles antes de consultar al proveedor. Los límites predeterminados son 5 MiB y 20 megapíxeles.',
      links: { 'Validación': '/blob/main/backend/internal/httpapi/upload.go', 'Casos límite': '/blob/main/backend/internal/httpapi/upload_test.go' }
    },
  ],
};
