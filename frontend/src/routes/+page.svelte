<script lang="ts">
  import '../app.css';
</script>

<svelte:head>
  <title>Analizador de imágenes con IA</title>
</svelte:head>

<main class="grid min-h-svh place-items-center bg-stone-50 px-6 text-center text-slate-950">
  <section class="max-w-lg">
    <svg aria-hidden="true" class="mx-auto mb-7 w-24" viewBox="0 0 96 80">
      <rect x="8" y="5" width="82" height="63" rx="12" fill="#fed7aa" transform="rotate(9 49 36)" />
      <rect x="4" y="10" width="82" height="64" rx="12" fill="#0f5e55" />
      <circle cx="62" cy="29" r="8" fill="#fcd594" />
      <path d="M12 61 35 32 55 57 65 46 78 63H12Z" fill="#ccfbdf" />
    </svg>
    <h1 class="text-4xl font-semibold tracking-tight text-balance sm:text-5xl">
      Analizador de imágenes con IA
    </h1>
    <p class="mt-4 leading-relaxed text-slate-600">
      Próximamente podrás identificar objetos en fotos JPEG y PNG y ver el nivel de confianza de cada etiqueta.
    </p>
  </section>
</main>
