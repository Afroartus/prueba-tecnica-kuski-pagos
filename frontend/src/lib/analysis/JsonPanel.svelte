<script lang="ts">
  import type { Analysis } from './contract';

  type Props = {
    tags?: Analysis['tags'];
    pending: boolean;
    failed: boolean;
    highlighted?: number;
  };

  let { tags, pending, failed, highlighted }: Props = $props();
  let panel = $state<HTMLDivElement>();
  let json = $derived(JSON.stringify({ tags }, null, 2));
  let sections = $derived(json.split(/(?=^    \{|^  \])/m));
  const tokenPattern = /("(?:[^"\\]|\\.)*":?|[\d.e+-]+)/g;
  let feedback = $state('');

  $effect(() => {
    if (highlighted === undefined || !panel) return;
    const entry = panel.querySelector<HTMLElement>('[data-active="true"]');
    if (!entry) return;
    const bounds = panel.getBoundingClientRect();
    const target = entry.getBoundingClientRect();
    if (target.top < bounds.top || target.bottom > bounds.bottom) {
      panel.scrollTop += target.top - bounds.top - 16;
    }
  });

  function tokenColor(token: string) {
    if (token.endsWith('":')) return 'text-sky';
    if (token.startsWith('"')) return 'text-emerald-200';
    if (/^\d/.test(token)) return 'text-amber-200';
    return 'text-slate-300';
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(json);
      feedback = 'Copiado';
    } catch {
      feedback = 'Selecciona el texto para copiarlo.';
    }
  }
</script>

<section class="flex min-w-0 flex-col overflow-hidden rounded-3xl bg-[#192039] text-left text-white md:col-span-2 xl:col-span-1" aria-labelledby="json-title">
  <div class="flex flex-wrap items-center justify-between gap-2 border-b border-white/15 px-5 py-3">
    <h2 id="json-title" class="font-bold">Respuesta JSON</h2>
    <button disabled={!tags} class="disabled:cursor-default disabled:opacity-40 flex items-center gap-2 rounded-lg bg-white/10 px-3 py-2 text-xs font-bold hover:bg-white/20" onclick={copy}>
      <svg width="16" height="16" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
        <rect x="8" y="8" width="13" height="13" rx="2"/><path d="M15 5V4a2 2 0 0 0-2-2H4a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2h1"/>
      </svg>
      Copiar
    </button>
  </div>
  <p role="status" class="px-5 text-sm text-sky empty:hidden">{feedback}</p>
  <div class="relative h-80 grow xl:h-auto">
    {#if tags}
      <div bind:this={panel} class="absolute inset-0 overflow-auto p-4 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden focus-visible:-outline-offset-4" tabindex="0"
        role="textbox" aria-readonly="true" aria-multiline="true" aria-label="Datos del análisis">
        <pre class="reveal text-[13px] leading-relaxed wrap-anywhere whitespace-pre-wrap 2xl:text-sm"><code>{#each sections as section, i (i)}<span class="block rounded-md data-[active=true]:bg-white/15" data-active={i - 1 === highlighted}>{@render syntax(section)}</span>{/each}</code></pre>
      </div>
    {:else}
      <div class="p-5 font-mono text-sm text-sky">
        {#if pending}<span class="motion-safe:animate-pulse">Esperando respuesta…</span>
        {:else if failed}No hay una respuesta válida para mostrar.
        {:else}Esperando análisis<span aria-hidden="true" class="motion-safe:animate-pulse">▌</span>{/if}
      </div>
    {/if}
  </div>
</section>

{#snippet syntax(section: string)}
  {#each section.split(tokenPattern) as token, i (i)}<span class={tokenColor(token)}>{token}</span>{/each}
{/snippet}
