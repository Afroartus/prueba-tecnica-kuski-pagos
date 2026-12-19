<script lang="ts">
  type Props = {
    url?: string;
    pending: boolean;
    onInvalid: () => void;
  };

  let { url, pending, onInvalid }: Props = $props();
</script>

<div class="relative mx-auto w-fit max-w-full overflow-hidden rounded-3xl shadow-lg shadow-ink/10">
  {#if url}
    {#key url}
      <img class="reveal max-h-[clamp(15rem,100svh-24rem,62svh)] object-contain" src={url}
        alt="Vista previa de tu imagen" onerror={onInvalid} />
    {/key}
    {#if pending}
      <div class="scan absolute inset-x-0 h-0.5 bg-white" aria-hidden="true"></div>
    {/if}
  {:else}
    <img class="aspect-square w-full" src="/example.jpg" alt="Golden retriever con una pelota roja en un parque" />
    <span class="absolute top-4 left-4 rounded-full bg-ink/85 px-3 py-1.5 text-xs font-bold text-white">Ejemplo</span>
  {/if}
</div>
