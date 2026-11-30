<script lang="ts">
  import { clip, formatRaw, formatRupiah } from '../lib/format'
  import { shop } from '../lib/shop.svelte'

  const cipher = $derived(shop.view === 'cipherteks')

  function productName(id: number | undefined): string {
    if (id === undefined) return '—'
    return shop.catalog?.products.find((p) => p.id === id)?.name ?? `P${id}`
  }

  function discountCode(id: number | undefined): string {
    if (id === undefined) return '—'
    return shop.catalog?.discounts.find((d) => d.id === id)?.code || 'tanpa kode'
  }
</script>

<section aria-labelledby="judul-riwayat">
  <h2 class="judul-bagian" id="judul-riwayat">Riwayat transaksi</h2>

  {#if shop.history.length === 0}
    <p class="catatan">
      {#if shop.pending === 'load' || shop.pending === 'open'}
        Memuat riwayat…
      {:else if shop.activeId}
        Belum ada transaksi. Pembelian dari panel Beli muncul di sini.
      {:else}
        Pilih atau aktifkan akun untuk melihat riwayat.
      {/if}
    </p>
  {:else}
    <div class="gulir">
      <table>
        <thead>
          <tr>
            <th scope="col">ID</th>
            <th scope="col">Produk</th>
            <th scope="col" class="angka lebar">Jumlah</th>
            <th scope="col" class="lebar">Diskon</th>
            <th scope="col" class="angka">Total</th>
            {#if cipher}<th scope="col">Cipherteks total</th>{/if}
          </tr>
        </thead>
        <tbody>
          {#each shop.history as row (row.transaction_id)}
            <tr>
              <th scope="row" class="kode">{row.transaction_id}</th>
              <td>
                {productName(row.metadata.value.product_id)}
                <span class="rincian">{row.metadata.value.quantity}×, {discountCode(row.metadata.value.discount_id)}</span>
              </td>
              <td class="angka lebar">{row.metadata.value.quantity ?? '—'}</td>
              <td class="lebar">{discountCode(row.metadata.value.discount_id)}</td>
              <td class="angka">{cipher ? formatRaw(row.total.value) : formatRupiah(row.total.value)}</td>
              {#if cipher}<td class="kode">{clip(row.total.ciphertext, 28)}</td>{/if}
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  {/if}
</section>

<style>
  section {
    display: grid;
    gap: var(--ruang-3);
  }
  .judul-bagian {
    margin-bottom: 0;
  }
  .gulir {
    overflow-x: auto;
  }
  th,
  td {
    padding: var(--ruang-3) var(--ruang-3);
    text-align: left;
    border-bottom: 1px solid var(--terpal-terang);
    white-space: nowrap;
  }
  th:first-child {
    padding-left: 0;
  }
  :is(th, td):last-child {
    padding-right: 0;
  }
  thead th {
    font-size: 0.8125rem;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    color: #c4d6ee;
    border-bottom-width: 2px;
  }
  .angka {
    text-align: right;
  }
  .rincian {
    display: none;
    font-size: 0.8125rem;
    color: #c4d6ee;
  }
  @media (max-width: 760px) {
    .lebar {
      display: none;
    }
    .rincian {
      display: block;
    }
    td:nth-child(2) {
      white-space: normal;
    }
  }
  .kode {
    font-family: var(--font-data);
    font-size: 0.8125rem;
    font-weight: 400;
  }
</style>
