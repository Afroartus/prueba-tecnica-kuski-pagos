<script lang="ts">
  import { onMount } from 'svelte';
  import { prefersReducedMotion } from 'svelte/motion';
  import { barProgress, delay, duration } from './barMotion';
  import type { Analysis } from './contract';

  type Props = {
    tags?: Analysis['tags'];
    pending: boolean;
    failed: boolean;
    previousHeights: number[];
    highlighted?: number;
  };

  let { tags, pending, failed, previousHeights, highlighted = $bindable() }: Props = $props();
  const colors = ['#6565ee', '#29b7a3', '#fc9063', '#609bfa', '#df77bb',
    '#efb43f', '#926bdb', '#50bfd5', '#99c653', '#f46a80'];
  const percent = new Intl.NumberFormat('es-CO', { style: 'percent', maximumFractionDigits: 2 });
  let selected = $state<number>();
  let pinned = $derived(selected === undefined ? undefined : tags?.[selected]);
  let elapsed = $state(Infinity);
  let bars = $derived(tags?.map((tag, i) => {
    const progress = barProgress(elapsed, i);
    return {
      tag,
      progress,
      value: percent.format(tag.confidence * progress)
    };
  }) ?? []);

  onMount(() => {
    if (!tags?.length || prefersReducedMotion.current) return;
    const end = duration + delay(tags.length - 1);
    const start = performance.now();
    elapsed = 0;
    function tick(now: number) {
      elapsed = prefersReducedMotion.current ? end : Math.max(0, now - start);
      if (elapsed < end) frame = requestAnimationFrame(tick);
    }
    let frame = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(frame);
  });

  function toggle(index: number) {
    selected = selected === index ? undefined : index;
    highlighted = selected;
  }
</script>

<section class={['flex min-w-0 flex-col rounded-3xl border border-line bg-white p-4 text-left 2xl:p-6', bars.length <= 10 && '@container']} aria-labelledby="tags-title">
  <h2 id="tags-title" class="mb-4 text-xl font-extrabold tracking-tight">Confianza por etiqueta</h2>
  {#if !tags}
    <p class="text-sm text-muted">
      {#if pending}Buscando etiquetas…
      {:else if failed}Sin resultados. Puedes reintentar o cambiar la imagen.
      {:else}Pulsa «Analizar» para ver las etiquetas de tu foto.{/if}
    </p>
  {:else if !tags.length}
    <p role="status" class="my-auto text-muted">No se encontraron etiquetas. Prueba con una foto más nítida.</p>
  {:else}
    <ul class="flex flex-wrap gap-2">
      {#each bars as { tag, progress, value }, i (tag)}
        <li class="reveal min-w-0 w-full @min-[30rem]:w-auto" style:--tone={colors[i % colors.length]}>
          <button class="flex w-full items-center gap-2 rounded-full bg-[color-mix(in_srgb,var(--tone)_15%,white)] px-3 py-1.5 text-left text-[13px] @min-[48rem]:text-base font-bold hover:ring-1 aria-pressed:ring-2"
            aria-pressed={selected === i} onclick={() => toggle(i)}
            onpointerenter={() => highlighted = i} onpointerleave={() => highlighted = selected}
            onfocus={() => highlighted = i} onblur={() => highlighted = selected}>
            <span class="grid size-5 shrink-0 place-items-center rounded-full bg-white text-xs ring-2 ring-(--tone)">{i + 1}</span>
            <span class="wrap-anywhere first-letter:uppercase">{tag.label}</span>
            <span class="sr-only">{percent.format(tag.confidence)}</span>
            <span aria-hidden="true" class="ml-auto shrink-0 tabular-nums @min-[30rem]:hidden">{value}</span>
          </button>
          <div class="mt-1 h-2 rounded-full bg-line @min-[30rem]:hidden">
            <div class="h-full origin-left rounded-full bg-(--tone)" style:width={tag.confidence * 100 + '%'} style:scale={progress + ' 1'}></div>
          </div>
        </li>
      {/each}
    </ul>
    {#if pinned}
      <p class="mt-3 text-sm wrap-anywhere text-muted" role="status">
        <strong>{pinned.label}</strong> · Confianza exacta <code>{pinned.confidence}</code>
      </p>
    {/if}
  {/if}
  {#if !tags || bars.length}
    <div class={['relative mt-5 min-h-56 grow', tags && 'hidden @min-[30rem]:block']} aria-hidden="true">
      <div class="absolute inset-0 top-7 bottom-8 left-10">
        {#each [0, 25, 50, 75, 100] as tick (tick)}
          <div class="absolute w-full border-t border-dashed border-line" style:bottom={tick + '%'}>
            <span class="absolute -left-10 -translate-y-1/2 text-xs font-semibold text-muted">{tick}%</span>
          </div>
        {/each}
        <div class="flex h-full">
          {#each bars as { tag, progress, value }, i (tag)}
            <div class="group relative flex flex-1 items-end justify-center">
              <div class="relative w-[68%] max-w-24 motion-safe:transition-opacity" style:height={tag.confidence * 100 + '%'}
                class:opacity-40={highlighted !== undefined && highlighted !== i} title={tag.label + ' · ' + tag.confidence}>
                <div class="h-full origin-bottom rounded-t-lg" style:background={colors[i % colors.length]} style:scale={'1 ' + progress}></div>
                <div class="absolute inset-0" style:translate={'0 ' + (1 - progress) * 100 + '%'}>
                  <span class="absolute bottom-full left-1/2 -translate-x-1/2 bg-white pb-1 text-[11px] font-extrabold whitespace-nowrap tabular-nums @min-[35rem]:text-xs @min-[48rem]:text-sm">
                    {value.replace(/\s/g, '')}
                  </span>
                </div>
              </div>
              <span class="absolute top-full mt-2 text-xs font-bold text-muted">{i + 1}</span>
            </div>
          {:else}
            {#each pending ? colors : previousHeights as bar, i (i)}
              <div class="flex flex-1 items-end justify-center">
                <div class={['w-[68%] origin-bottom rounded-t-lg', pending ? 'wave' : 'retire']}
                  style:background={colors[i % colors.length]} style:animation-delay={pending ? i * -90 + 'ms' : '0s'}
                  style:height={typeof bar === 'string' ? '80%' : bar * 100 + '%'}></div>
              </div>
            {/each}
          {/each}
        </div>
      </div>
    </div>
  {/if}
</section>
