<script lang="ts">
  import { formatDiscount, formatRupiah } from '../lib/format'
  import { shop } from '../lib/shop.svelte'
  import PriceCard from './PriceCard.svelte'

  interface Props {
    productId: number | null
  }

  let { productId }: Props = $props()

  let quantity = $state<number | null>(1)
  let discountId = $state(0)

  const product = $derived(shop.catalog?.products.find((p) => p.id === productId))
  const discount = $derived(shop.catalog?.discounts.find((d) => d.id === discountId))
  const count = $derived(quantity !== null && Number.isInteger(quantity) && quantity >= 1 ? quantity : null)

  // The same formula the server evaluates on ciphertext, computed here in
  // plaintext so the buyer sees the amount before paying.
  const subtotal = $derived(product && count ? product.price * count : 0)
  const rateCut = $derived(discount ? subtotal * discount.rate : 0)
  const fixedCut = $derived(discount ? discount.fixed_cut : 0)
  const estimate = $derived(subtotal - rateCut - fixedCut)
  const shortfall = $derived(shop.balance !== null && count ? estimate - shop.balance.value : 0)

  const ready = $derived(
    !shop.busy && shop.active !== null && shop.active.has_secret_key && product !== undefined && count !== null,
  )

  function step(by: number) {
    quantity = Math.max(1, (count ?? 1) + by)
  }

  async function buy(event: SubmitEvent) {
    event.preventDefault()
    if (productId === null || count === null) return
    await shop.buy(productId, discountId, count)
  }
</script>

<section aria-labelledby="judul-beli">
  <h2 class="judul-bagian" id="judul-beli">Beli</h2>

  {#if !product}
    <p class="catatan">Pilih produk di katalog.</p>
  {:else}
    <form onsubmit={buy}>
      <p class="produk">
        <span>{product.name}</span>
        <span class="angka">{formatRupiah(product.price)}</span>
      </p>

      <div class="baris">
        <div class="isian">
          <label for="jumlah">Jumlah</label>
          <div class="langkah">
            <button type="button" aria-label="Kurangi jumlah" disabled={count === null || count <= 1} onclick={() => step(-1)}>
              <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M3 8h10" /></svg>
            </button>
            <input id="jumlah" class="masukan" type="number" min="1" step="1" inputmode="numeric" bind:value={quantity} required />
            <button type="button" aria-label="Tambah jumlah" onclick={() => step(1)}>
              <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M3 8h10M8 3v10" /></svg>
            </button>
          </div>
        </div>
        <label class="isian">
          Kode diskon
          <select class="masukan" bind:value={discountId}>
            {#each shop.catalog?.discounts ?? [] as d (d.id)}
              <option value={d.id}>{formatDiscount(d.code, d.rate, d.fixed_cut)}</option>
            {/each}
          </select>
        </label>
      </div>

      {#if count}
        <dl class="rincian">
          <div>
            <dt>{count} × {formatRupiah(product.price)}</dt>
            <dd>{formatRupiah(subtotal)}</dd>
          </div>
          {#if rateCut > 0}
            <div>
              <dt>Diskon {Math.round((discount?.rate ?? 0) * 100)}%</dt>
              <dd>−{formatRupiah(rateCut)}</dd>
            </div>
          {/if}
          {#if fixedCut > 0}
            <div>
              <dt>Potongan</dt>
              <dd>−{formatRupiah(fixedCut)}</dd>
            </div>
          {/if}
          <div class="total">
            <dt>Perkiraan total</dt>
            <dd>{formatRupiah(estimate)}</dd>
          </div>
        </dl>
      {:else}
        <p class="catatan">Jumlah harus bilangan bulat minimal 1.</p>
      {/if}

      {#if shortfall > 0.5}
        <p class="peringatan">
          Saldo kurang {formatRupiah(shortfall)}. Server tetap memotong saldo, jadi saldo akan negatif.
        </p>
      {/if}

      <button class="tombol utama" disabled={!ready}>
        {shop.pending === 'buy' ? 'Membayar…' : count ? `Bayar ${formatRupiah(estimate)}` : 'Bayar'}
      </button>
    </form>
  {/if}

  {#if shop.receipt}
    <div class="struk">
      <PriceCard label={`Tagihan ${shop.receipt.transactionId}`} sealed={shop.receipt.total} tone="kuning" view={shop.view} />
      <button class="tombol" type="button" onclick={() => shop.dismissReceipt()}>Tutup tagihan</button>
    </div>
  {/if}
</section>

<style>
  section,
  form,
  .struk {
    display: grid;
    gap: var(--ruang-3);
  }
  .judul-bagian {
    margin-bottom: 0;
  }
  .produk {
    margin: 0;
    display: flex;
    justify-content: space-between;
    align-items: baseline;
    gap: var(--ruang-3);
    font-weight: 650;
  }
  .angka,
  dd {
    font-family: var(--font-angka);
    font-weight: 700;
    font-size: 1.25rem;
    font-variant-numeric: tabular-nums;
  }
  .baris {
    display: grid;
    grid-template-columns: 136px 1fr;
    gap: var(--ruang-3);
  }
  .langkah {
    display: grid;
    grid-template-columns: 36px 1fr 36px;
  }
  .langkah input {
    min-width: 0;
    border-radius: 0;
    border-inline: 0;
    text-align: center;
    appearance: textfield;
  }
  .langkah input::-webkit-inner-spin-button,
  .langkah input::-webkit-outer-spin-button {
    appearance: none;
    margin: 0;
  }
  .langkah button {
    display: grid;
    place-items: center;
    padding: 0;
    border: 2px solid var(--tinta);
    background: var(--kertas);
    color: var(--tinta);
    transition: background-color 120ms;
  }
  .langkah button:first-child {
    border-radius: 3px 0 0 3px;
  }
  .langkah button:last-child {
    border-radius: 0 3px 3px 0;
  }
  .langkah button:hover:not(:disabled) {
    background: var(--kuning);
  }
  svg {
    width: 16px;
    height: 16px;
    fill: none;
    stroke: currentColor;
    stroke-width: 2.5;
    stroke-linecap: round;
  }
  .rincian {
    margin: 0;
    display: grid;
    gap: var(--ruang-1);
  }
  .rincian div {
    display: flex;
    justify-content: space-between;
    align-items: baseline;
    gap: var(--ruang-3);
  }
  dt {
    font-size: 0.875rem;
    color: #c4d6ee;
  }
  dd {
    margin: 0;
  }
  .rincian .total {
    margin-top: var(--ruang-1);
    padding-top: var(--ruang-2);
    border-top: 2px solid var(--terpal-terang);
  }
  .total dt {
    font-weight: 700;
    color: var(--teks-terpal);
  }
  .total dd {
    font-size: 1.75rem;
    color: var(--kuning);
  }
</style>
