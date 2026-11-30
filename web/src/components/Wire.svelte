<script lang="ts">
  import { shop } from '../lib/shop.svelte'

  function shorten(_key: string, value: unknown): unknown {
    return typeof value === 'string' && value.length > 48 ? `${value.slice(0, 40)}… (${value.length} karakter)` : value
  }

  const request = $derived(shop.wire ? JSON.stringify(shop.wire.request, shorten, 2) : '')
  const response = $derived(shop.wire ? JSON.stringify(shop.wire.response, shorten, 2) : '')
</script>

<section aria-labelledby="judul-wire">
  <h2 class="judul-bagian" id="judul-wire">Lalu lintas ke server</h2>
  {#if shop.wire}
    <p class="rute"><strong>{shop.wire.method}</strong> {shop.wire.path}</p>
    {#if shop.wire.request}
      <h3>Permintaan</h3>
      <pre>{request}</pre>
    {/if}
    <h3>Respons</h3>
    <pre>{response}</pre>
  {:else}
    <p class="catatan">Belum ada permintaan.</p>
  {/if}
</section>

<style>
  section {
    display: grid;
    gap: var(--ruang-2);
  }
  .judul-bagian {
    margin-bottom: 0;
  }
  h3 {
    margin: var(--ruang-2) 0 0;
    font-size: 0.8125rem;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    color: #c4d6ee;
  }
  .rute {
    margin: 0;
    font-family: var(--font-data);
    font-size: 0.875rem;
  }
  pre {
    margin: 0;
    padding: var(--ruang-3);
    overflow-x: auto;
    background: var(--tinta);
    border-radius: 3px;
    font-family: var(--font-data);
    font-size: 0.75rem;
    line-height: 1.6;
    color: var(--hijau);
  }
</style>
