<script lang="ts">
  import type { Analysis } from './contract';

  let { tags }: Analysis = $props();
  const colors = ['#6565ee', '#29b7a3', '#fc9063', '#609bfa', '#df77bb',
    '#efb43f', '#926bdb', '#50bfd5', '#99c653', '#f46a80'];
  const percent = new Intl.NumberFormat('es-CO', { style: 'percent', maximumFractionDigits: 2 });
  let selected = $state.raw<Analysis['tags'][number]>();
</script>

<section class={['flex min-w-0 flex-col rounded-3xl border border-line bg-white p-4 text-left 2xl:p-6', tags.length <= 10 && '@container']} aria-labelledby="tags-title">
  <h2 id="tags-title" class="mb-4 text-xl font-extrabold tracking-tight">Confianza por etiqueta</h2>
  {#if tags.length}
    <ul class="flex flex-wrap gap-2">
      {#each tags as tag, i (tag)}
        <li class="min-w-0 w-full @min-[30rem]:w-auto" style:--tone={colors[i % colors.length]}>
          <button title={String(tag.confidence)} class="flex w-full items-center gap-2 rounded-full bg-[color-mix(in_srgb,var(--tone)_15%,white)] px-3 py-1.5 text-left text-[13px] @min-[48rem]:text-base font-bold hover:ring-1 aria-pressed:ring-2"
            aria-pressed={selected === tag} onclick={() => selected = selected === tag ? undefined : tag}>
            <span class="grid size-5 shrink-0 place-items-center rounded-full bg-white text-xs ring-2 ring-(--tone)">{i + 1}</span>
            <span class="wrap-anywhere first-letter:uppercase">{tag.label}</span>
            <span class="ml-auto shrink-0 @min-[30rem]:sr-only">{percent.format(tag.confidence)}</span>
          </button>
          <div class="mt-1 h-2 rounded-full bg-line @min-[30rem]:hidden">
            <div class="h-full rounded-full bg-(--tone)" style:width={tag.confidence * 100 + '%'}></div>
          </div>
        </li>
      {/each}
    </ul>
    {#if selected !== undefined}
      <p class="mt-3 text-sm wrap-anywhere text-muted" role="status">
        <strong>{selected.label}</strong> · Confianza exacta <code>{selected.confidence}</code>
      </p>
    {/if}
    <div class="relative mt-5 hidden min-h-56 grow @min-[30rem]:block" aria-hidden="true">
      <div class="absolute inset-0 top-7 bottom-8 left-10">
        {#each [0, 25, 50, 75, 100] as tick (tick)}
          <div class="absolute w-full border-t border-dashed border-line" style:bottom={tick + '%'}>
            <span class="absolute -left-10 -translate-y-1/2 text-xs font-semibold text-muted">{tick}%</span>
          </div>
        {/each}
        <div class="flex h-full">
          {#each tags as tag, i (tag)}
            <div class="group relative flex flex-1 items-end justify-center">
              <div class="relative w-[68%] max-w-24 rounded-t-lg transition-opacity group-hover:opacity-100"
                style:background={colors[i % colors.length]} style:height={tag.confidence * 100 + '%'}
                class:opacity-30={selected !== undefined && selected !== tag} title={tag.label + ' · ' + tag.confidence}>
                <span class="absolute bottom-full left-1/2 -translate-x-1/2 pb-1 bg-white text-[11px] font-extrabold whitespace-nowrap tabular-nums @min-[35rem]:text-xs @min-[48rem]:text-sm">
                  {percent.format(tag.confidence).replace(/\s/g, '')}
                </span>
              </div>
              <span class="absolute top-full mt-2 text-xs font-bold text-muted">{i + 1}</span>
            </div>
          {/each}
        </div>
      </div>
    </div>
  {:else}
    <p role="status" class="my-auto text-muted">No se encontraron etiquetas. Prueba con una foto más nítida.</p>
  {/if}
</section>
