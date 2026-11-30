<script lang="ts">
  import { formatRupiah } from '../lib/format'
  import { shop } from '../lib/shop.svelte'

  interface Props {
    selectedId: number | null
    onselect: (id: number) => void
  }

  let { selectedId, onselect }: Props = $props()
</script>

<section aria-labelledby="judul-katalog">
  <h2 class="judul-bagian" id="judul-katalog">Katalog</h2>

  {#if shop.catalog}
    <ul>
      {#each shop.catalog.products as product (product.id)}
        <li>
          <button
            type="button"
            class="baris"
            aria-pressed={selectedId === product.id}
            onclick={() => onselect(product.id)}
          >
            <span class="tanda" aria-hidden="true"></span>
            <span class="nama">
              {product.name}
              <small>P{product.id}</small>
            </span>
            <span class="label-harga">{formatRupiah(product.price)}</span>
          </button>
        </li>
      {/each}
    </ul>
  {:else}
    <p class="catatan">Memuat katalog…</p>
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
  ul {
    margin: var(--ruang-2) 0 0;
    padding: 0;
    list-style: none;
    display: grid;
    gap: var(--ruang-2);
  }
  .baris {
    width: 100%;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--ruang-4);
    padding: var(--ruang-3) var(--ruang-4);
    text-align: left;
    background: var(--terpal-gelap);
    border: 2px solid transparent;
    border-radius: 3px;
  }
  .baris:hover {
    background: var(--terpal-terang);
  }
  .baris[aria-pressed='true'] {
    border-color: var(--kuning);
    background: var(--terpal-gelap);
  }
  .tanda {
    flex: none;
    display: grid;
    place-items: center;
    width: 20px;
    height: 20px;
    border: 2px solid var(--teks-terpal);
    border-radius: 50%;
  }
  .baris[aria-pressed='true'] .tanda {
    border-color: var(--kuning);
  }
  .baris[aria-pressed='true'] .tanda::after {
    content: '';
    width: 10px;
    height: 10px;
    border-radius: 50%;
    background: var(--kuning);
  }
  .nama {
    flex: 1;
    display: grid;
    font-weight: 650;
    font-size: 1.0625rem;
  }
  small {
    font-family: var(--font-data);
    font-size: 0.75rem;
    font-weight: 400;
    color: #c4d6ee;
  }
  .label-harga {
    position: relative;
    padding: 6px 14px 6px 30px;
    background: var(--kertas);
    color: var(--tinta);
    font-family: var(--font-angka);
    font-weight: 800;
    font-size: 2.25rem;
    line-height: 0.95;
    font-variant-numeric: tabular-nums;
    clip-path: polygon(14px 0, 100% 0, 100% 100%, 14px 100%, 0 50%);
  }
  .label-harga::before {
    content: '';
    position: absolute;
    left: 11px;
    top: 50%;
    width: 7px;
    height: 7px;
    margin-top: -3.5px;
    border-radius: 50%;
    background: var(--terpal-gelap);
  }
</style>
