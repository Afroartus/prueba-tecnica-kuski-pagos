<script lang="ts">
  import { resolve } from '$app/paths';
  import '../../app.css';
  import { repository, sections, type Criterion } from './criteria';

  let section = $state('Requisitos');
  let items = $derived(sections[section] ?? []);
  let selected = $state.raw<Criterion | undefined>(sections.Requisitos?.[0]);

  function changeSection(name: string) {
    section = name;
    selected = items[0];
  }
</script>

<svelte:head>
  <title>Prueba técnica Kushki · Analizador de imágenes</title>
  <meta name="description" content="Explora los requisitos, el código y las pruebas del analizador de imágenes con IA." />
</svelte:head>

<div class="min-h-svh bg-[radial-gradient(ellipse_at_50%_0%,#efeaff,#fbfaff_60%)] pb-8">
  <header class="flex items-center justify-between px-[4vw] py-5">
    <div class="flex items-center gap-3 text-lg font-extrabold tracking-tight">
      <img src="/ia.svg" width="40" height="40" alt="" />
      <span class="hidden sm:inline">Analizador de imágenes</span>
    </div>
    <div class="flex items-center gap-2 text-sm sm:gap-3">
      <a href={repository} target="_blank" rel="noreferrer" aria-label="GitHub"
        class="flex min-h-12 items-center gap-2 rounded-xl border border-line bg-white px-3 font-bold hover:text-accent sm:px-5">
        <svg aria-hidden="true" width="19" height="19" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9">
          <path d="M9 22v-4c-4 1-4-2-6-2m12 6v-4q0-1.5-1-2c4-.5 7-2 7-7q0-2-1.5-3.5Q20 4 19 2q-2 .2-4 1.5a13 13 0 0 0-6 0Q7 2.2 5 2q-1 2-.5 3.5Q3 7 3 9q0 6 7 7-1 .5-1 2" />
        </svg>
        <span class="hidden sm:inline">GitHub</span>
      </a>
      <a href={resolve('/analyze')} class="action px-3 sm:px-5">
        <svg aria-hidden="true" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M6 4l14 8-14 8z" />
        </svg>
        Probar aplicación
      </a>
    </div>
  </header>

  <main class="mx-auto mt-[3vh] w-[92%] max-w-4xl">
    <div class="text-center">
      <p class="text-xs font-extrabold tracking-[.14em] text-accent uppercase">Desarrollo full-stack con IA</p>
      <h1 class="mt-2 mb-3 text-[clamp(1.75rem,3.55vw,4.25rem)] leading-tight font-extrabold tracking-[-.05em]">
        Prueba técnica <span class="text-accent">Kushki</span>
      </h1>
      <div class="mx-auto mt-5 max-w-[76ch] space-y-2 text-left text-sm leading-relaxed text-muted sm:text-base">
        <p>
          <strong class="text-ink">El reto</strong> era crear una aplicación web que permitiera subir una foto,
          analizarla con un servicio de IA y ver las etiquetas junto a la imagen sin recargar la página.
        </p>
        <p>
          <strong class="text-ink">La solución</strong> usa una API en Go y Gin para validar la imagen y enviarla a Imagga.
          La interfaz en SvelteKit muestra el progreso y las etiquetas ordenadas por confianza.
          El flujo se probó con fotos JPEG y PNG, y las pruebas automatizadas cubren archivos inválidos y fallos del proveedor.
        </p>
      </div>
    </div>

    <nav aria-label="Secciones de evaluación" class="mt-6 mb-4 flex rounded-2xl bg-[#eeecf6] p-1">
      {#each Object.entries(sections) as [name, entries] (name)}
        <button aria-pressed={name === section} onclick={() => changeSection(name)}
          class="min-h-11 flex-1 rounded-xl text-xs font-bold text-muted aria-pressed:bg-white aria-pressed:text-accent aria-pressed:shadow-sm sm:text-sm">
          {name} <span class="ml-1 rounded-md bg-accent/10 px-1.5 text-xs">{entries.length}</span>
        </button>
      {/each}
    </nav>
    {#each items as item (item.title)}
      {@const active = selected === item}
      <article class={['mb-2.5 rounded-2xl border bg-white', active ? 'border-accent/40 shadow-sm' : 'border-line']}>
        <button aria-expanded={active} onclick={() => selected = active ? undefined : item}
          class="flex w-full items-center gap-2 px-3 py-4 text-left text-sm font-bold hover:text-accent sm:gap-3 sm:px-5 sm:text-base">
          <svg aria-hidden="true" class="size-6 shrink-0 rounded-full bg-emerald-100 p-1 text-emerald-800"
            viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3"><path d="m4 12 5 5 11-11" /></svg>
          {item.title}
          <svg aria-hidden="true" class={['ml-auto size-4 shrink-0', active && 'rotate-180 text-accent']}
            viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="m5 9 7 7 7-7" /></svg>
        </button>
        {#if active}
          <div class="reveal px-4 pb-4 text-sm leading-relaxed text-muted sm:pr-6 sm:pl-14">
            <p>{item.evidence}</p>
            <div class="mt-3 flex flex-wrap gap-x-5 gap-y-2 text-[.825rem] font-bold text-accent">
              {#each Object.entries(item.links) as [label, path] (path)}
                <a href={repository + path} target="_blank" rel="noreferrer" class="hover:underline">{label} ↗</a>
              {/each}
            </div>
          </div>
        {/if}
      </article>
    {/each}
  </main>
</div>
