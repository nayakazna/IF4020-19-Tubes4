<script lang="ts">
  import { formatRupiah } from '../lib/format'
  import { shop } from '../lib/shop.svelte'
  import PriceCard from './PriceCard.svelte'

  const presets = [10000, 50000, 100000]

  let amount = $state<number | null>(null)

  const empty = $derived.by(() => {
    if (shop.pending === 'load' || shop.pending === 'open' || shop.pending === 'activate') return 'Memuat…'
    if (!shop.activeId) return 'Pilih akun'
    if (shop.active && !shop.active.has_secret_key) return 'Kunci hilang'
    return 'Belum ada'
  })
  const ready = $derived(!shop.busy && shop.active !== null && shop.active.has_secret_key)

  async function topup(event: SubmitEvent) {
    event.preventDefault()
    if (amount === null) return
    await shop.topup(amount)
    if (!shop.error) amount = null
  }
</script>

<section class="dompet" aria-label="Saldo">
  <PriceCard label="Saldo" sealed={shop.balance} tone="hijau" view={shop.view} warnNegative {empty} />
  <button class="tombol" type="button" disabled={!ready} onclick={() => shop.refreshBalance()}>
    {shop.pending === 'balance' ? 'Memeriksa…' : 'Periksa saldo'}
  </button>

  <form onsubmit={topup}>
    <label class="isian" for="nominal">Isi saldo (Rp)</label>
    <div class="cepat">
      {#each presets as preset (preset)}
        <button type="button" class="pilihan" aria-pressed={amount === preset} onclick={() => (amount = preset)}>
          {formatRupiah(preset)}
        </button>
      {/each}
    </div>
    <div class="baris">
      <input
        id="nominal"
        class="masukan"
        type="number"
        min="0"
        step="any"
        inputmode="decimal"
        bind:value={amount}
        placeholder="Nominal lain"
        required
      />
      <button class="tombol" disabled={!ready || amount === null || amount <= 0}>
        {shop.pending === 'topup' ? 'Mengisi…' : 'Isi saldo'}
      </button>
    </div>
  </form>
</section>

<style>
  .dompet,
  form {
    display: grid;
    gap: var(--ruang-3);
  }
  form {
    gap: var(--ruang-2);
    padding-top: var(--ruang-3);
    border-top: 2px solid var(--terpal-terang);
  }
  .cepat {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: var(--ruang-2);
  }
  .pilihan {
    padding: 8px 6px;
    border: 2px solid var(--terpal-terang);
    border-radius: 3px;
    background: var(--terpal-gelap);
    font-family: var(--font-angka);
    font-weight: 700;
    font-size: 1.125rem;
    font-variant-numeric: tabular-nums;
    transition: background-color 120ms, border-color 120ms;
  }
  .pilihan:hover {
    background: var(--terpal-terang);
  }
  .pilihan[aria-pressed='true'] {
    border-color: var(--kuning);
    background: var(--kuning);
    color: var(--tinta);
  }
  .baris {
    display: grid;
    grid-template-columns: 1fr auto;
    gap: var(--ruang-2);
  }
</style>
