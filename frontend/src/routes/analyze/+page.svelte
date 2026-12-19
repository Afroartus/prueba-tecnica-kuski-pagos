<script lang="ts">
  import { resolve } from '$app/paths';
  import { onDestroy } from 'svelte';
  import { analyzeImage, type RequestError } from '$lib/analysis/client';
  import type { Analysis } from '$lib/analysis/contract';
  import { errorMessages } from '$lib/analysis/messages';
  import ConfidenceList from '$lib/analysis/ConfidenceList.svelte';
  import JsonPanel from '$lib/analysis/JsonPanel.svelte';
  import { example } from '$lib/analysis/example';
  import Preview from '$lib/analysis/Preview.svelte';
  import '../../app.css';

  type Photo = { file: File; url: string };
  type State =
    | { phase: 'idle'; message?: string }
    | { phase: 'ready'; photo: Photo }
    | { phase: 'sending'; photo: Photo; controller: AbortController }
    | { phase: 'done'; photo: Photo; analysis: Analysis }
    | { phase: 'failed'; photo: Photo; error: RequestError };

  let session = $state.raw<State>({ phase: 'idle' });
  let photo = $derived(session.phase === 'idle' ? undefined : session.photo);
  let pending = $derived(session.phase === 'sending');
  let analysis = $derived(session.phase === 'idle' ? example : session.phase === 'done' ? session.analysis : null);
  let highlighted = $state<number>();
  let previousHeights = $state.raw<number[]>([]);
  let dragging = $state(false);
  let picker: HTMLInputElement;
  let help: HTMLDialogElement;

  function releasePhoto() {
    if (session.phase === 'sending') session.controller.abort();
    highlighted = undefined;
    if (photo) URL.revokeObjectURL(photo.url);
  }

  onDestroy(releasePhoto);

  function reset(message?: string) {
    releasePhoto();
    session = { phase: 'idle', message };
  }

  function drop(event: DragEvent) {
    event.preventDefault();
    dragging = false;
    if (!help.open) select(event.dataTransfer?.files ?? null);
  }

  function select(files: FileList | null) {
    if (pending || !files?.length) return;
    const file = files[0];
    if (files.length !== 1 || !file) return reset('Elige una sola imagen por análisis.');
    if (!['image/jpeg', 'image/png'].includes(file.type)) {
      return reset(errorMessages.unsupported_media_type);
    }
    if (!file.size) return reset(errorMessages.invalid_image);

    previousHeights = analysis?.tags.map(tag => tag.confidence) ?? [];
    releasePhoto();
    session = {
      phase: 'ready',
      photo: { file, url: URL.createObjectURL(file) }
    };
  }

  async function analyze() {
    if (session.phase !== 'ready' && session.phase !== 'failed') return;
    previousHeights = [];
    const selected = session.photo;
    const controller = new AbortController();
    session = { phase: 'sending', photo: selected, controller };
    const result = await analyzeImage(selected.file, controller.signal);
    if (controller.signal.aborted) return;
    session = result.success
      ? { phase: 'done', photo: selected, analysis: result.data }
      : { phase: 'failed', photo: selected, error: result.error };
  }

  function cancel() {
    if (session.phase !== 'sending') return;
    session.controller.abort();
    session = { phase: 'ready', photo: session.photo };
  }
</script>

<svelte:window
  ondragover={(event) => {
    event.preventDefault();
    dragging = !pending && !help.open && event.dataTransfer?.types.includes('Files') === true;
  }}
  ondragleave={(event) => { if (!event.relatedTarget) dragging = false; }}
  ondrop={drop}
/>

{#if dragging}
  <div class="pointer-events-none fixed inset-3 z-10 grid place-items-center rounded-3xl border-2 border-dashed border-accent bg-canvas/95 text-xl font-bold">
    Suelta una imagen JPEG o PNG
  </div>
{/if}

<svelte:head>
  <title>Analizador de imágenes con IA</title>
  <meta name="description" content="Identifica el contenido de una foto JPEG o PNG y consulta la confianza de cada etiqueta." />
</svelte:head>

<div class="flex min-h-svh flex-col">
  <header class="flex items-center justify-between px-4 py-3 sm:px-6 sm:py-4">
    <a href={resolve('/')} class="flex items-center gap-2 text-sm font-bold hover:text-accent">
      <img src="/ia.svg" alt="" width="40" height="40" />
      Presentación
    </a>
    <button class="flex min-h-11 items-center gap-2 text-sm font-bold hover:text-accent"
      onclick={() => help.showModal()}>
      <svg aria-hidden="true" width="21" height="21" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
        <circle cx="12" cy="12" r="10" />
        <path d="M9 9a3 3 0 1 1 4 2.83Q12 12 12 14m0 2v2" />
      </svg>
      Cómo funciona
    </button>
  </header>

  <main class="my-auto w-full px-[max(1rem,3vw)] py-5 text-center">
    <input hidden type="file" bind:this={picker} accept="image/jpeg,image/png" disabled={pending}
      onchange={() => { select(picker.files); picker.value = ''; }} />

    <h1 class={['leading-tight font-extrabold tracking-[-0.05em] text-balance',
      session.phase === 'idle' ? 'text-[clamp(1.85rem,min(5vw,6svh),4.5rem)]' : 'text-3xl sm:text-4xl']}>
      {#if session.phase === 'idle'}¿Qué hay en tu foto?
      {:else if session.phase === 'done'}Resultados del análisis
      {:else if pending}Analizando tu imagen…
      {:else}Vista previa{/if}
    </h1>
    {#if session.phase === 'idle'}
      <p class="mt-2 text-balance text-muted sm:text-lg 2xl:text-xl">Explora este ejemplo o sube tu propia imagen para descubrir qué contiene.</p>
    {/if}

    <div class="mt-[max(1.75rem,5svh)] grid gap-5 md:grid-cols-[minmax(0,2fr)_minmax(0,3fr)] xl:grid-cols-[28%_minmax(0,1fr)_25%] 2xl:gap-8">
      <div class="min-w-0">
        <Preview url={photo?.url} {pending} onInvalid={() => reset(errorMessages.invalid_image)} />
        {#if photo && session.phase !== 'done'}
          <div class="mt-2 flex items-center justify-center gap-4 text-sm">
            <span class="truncate text-muted" title={photo.file.name}>{photo.file.name}</span>
            {#if !pending}
              <button class="link" onclick={() => reset()}>Quitar</button>
            {/if}
          </div>
        {/if}

        {#if session.phase === 'idle'}
          <button class="mx-auto mt-5 flex w-full flex-col items-center gap-3 rounded-xl px-3 py-1"
            onclick={() => picker.click()}>
            <span class="action pointer-events-none w-full">
              <svg aria-hidden="true" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <path d="M12 15V3m-5 5 5-5 5 5M4 14v5q0 2 2 2h12q2 0 2-2v-5" />
              </svg>
              Elegir imagen
            </span>
            <span class="pointer-events-none text-sm text-muted">o arrastra aquí un archivo JPEG o PNG</span>
          </button>
          {#if session.message}
            <p role="alert" class="mt-3 font-semibold text-red-800">{session.message}</p>
          {/if}
        {:else if session.phase === 'done'}
          <div class="mt-6 flex flex-wrap items-center justify-center gap-x-6 gap-y-2">
            <button class="action" onclick={() => picker.click()}>Cambiar imagen</button>
            <button class="link" onclick={() => reset()}>Quitar</button>
          </div>
        {:else if pending}
          <p role="status" class="mt-3 text-muted">Buscando etiquetas. Esto puede tardar unos segundos.</p>
          <button class="link mt-5" onclick={(event) => { if (event.detail < 2) cancel(); }}>Cancelar análisis</button>
        {:else}
          {#if session.phase === 'failed'}
            <p role="alert" class="mt-4 text-red-800">{errorMessages[session.error]}</p>
          {/if}
          <div class="mt-5 flex flex-wrap items-center justify-center gap-x-6 gap-y-2">
            <button class="action" onclick={analyze}>
              {session.phase === 'failed' ? 'Reintentar' : 'Analizar'}
            </button>
            <button class="link" onclick={() => picker.click()}>Cambiar imagen</button>
          </div>
        {/if}
        {#if !pending && session.phase !== 'done'}
          <p class="mx-auto mt-3 max-w-md text-sm leading-relaxed text-balance text-muted">
            <svg class="mr-1 inline align-text-bottom" aria-hidden="true" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <rect x="4" y="10" width="16" height="11" rx="3" />
              <path d="M7 10V7a5 5 0 0 1 10 0v3M12 14v3" />
            </svg>
            Al pulsar «{session.phase === 'failed' ? 'Reintentar' : 'Analizar'}», tu imagen se enviará a Imagga.
          </p>
        {/if}
      </div>
      {#if session.phase === 'done' && analysis?.tags.length}
        <p role="status" class="sr-only">Análisis completado. Etiquetas ordenadas por nivel de confianza.</p>
      {/if}
      {#key analysis}
        <ConfidenceList tags={analysis?.tags} {pending} {previousHeights} failed={session.phase === 'failed'} bind:highlighted />
        <JsonPanel tags={analysis?.tags} {highlighted} {pending} failed={session.phase === 'failed'} />
      {/key}
    </div>
  </main>

  <footer class="flex flex-wrap justify-center gap-x-5 gap-y-1 py-4 text-sm text-muted">
    <span>Hecho por <strong>Andrés Roa</strong></span>
    <a class="hover:underline" href="https://imagga.com/" rel="noreferrer" target="_blank">Powered by <strong>Imagga</strong> ↗</a>
  </footer>
</div>

<dialog bind:this={help} aria-labelledby="help-title" class="m-auto w-[90%] max-w-md rounded-3xl p-7 text-ink backdrop:bg-ink/50">
  <h2 id="help-title" class="text-2xl font-bold">Cómo funciona</h2>
  <p class="my-4">Elige un JPEG o PNG para verlo en tu dispositivo. Al pulsar «Analizar», el servidor valida la imagen y la envía a Imagga.</p>
  <p>Cada porcentaje indica la confianza de la IA en una etiqueta. Las etiquetas describen la foto completa y pueden contener errores.</p>
  <form method="dialog" class="mt-6"><button class="action">Cerrar</button></form>
</dialog>
