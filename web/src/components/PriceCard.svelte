<script lang="ts">
  import { clip, formatBytes, formatRaw, formatRupiah } from '../lib/format'
  import type { Sealed, View } from '../lib/types'

  interface Props {
    label: string
    sealed: Sealed | null
    tone: 'hijau' | 'kuning' | 'jambu'
    view: View
    warnNegative?: boolean
    empty?: string
  }

  let { label, sealed, tone, view, warnNegative = false, empty = 'Belum ada' }: Props = $props()

  const overdrawn = $derived(warnNegative && sealed !== null && sealed.value < -0.5)
  const flipped = $derived(view === 'cipherteks')
</script>

<div class="kartu" class:terbalik={flipped} class:kurang={overdrawn} data-tone={tone}>
  <section class="muka depan" aria-hidden={flipped} inert={flipped}>
    <h3>{label}</h3>
    {#if sealed}
      <p class="angka">
        {#if overdrawn}<span class="minus" aria-label="minus">−</span>{formatRupiah(-sealed.value)}{:else}{formatRupiah(sealed.value)}{/if}
      </p>
      {#if overdrawn}<p class="tanda">Saldo kurang</p>{/if}
      <p class="sisa">{clip(sealed.ciphertext, 24)}</p>
    {:else}
      <p class="angka kosong">{empty}</p>
    {/if}
  </section>

  <section class="muka belakang" aria-hidden={!flipped} inert={!flipped}>
    <h3>{label}, sisi server</h3>
    {#if overdrawn}<p class="tanda">Saldo kurang</p>{/if}
    {#if sealed}
      <p class="data">{clip(sealed.ciphertext, 132)}</p>
      <dl>
        <div>
          <dt>Cipherteks</dt>
          <dd>{formatBytes(sealed.bytes)}</dd>
        </div>
        <div>
          <dt>Hasil dekripsi mentah</dt>
          <dd>{formatRaw(sealed.value)}</dd>
        </div>
      </dl>
    {:else}
      <p class="angka kosong">{empty}</p>
    {/if}
  </section>
</div>

<style>
  .kartu {
    --warna: var(--hijau);
    position: relative;
    display: grid;
    perspective: 1200px;
    transform-style: preserve-3d;
    transition: transform 650ms var(--ease-keluar);
    color: var(--tinta);
  }
  .kartu[data-tone='kuning'] {
    --warna: var(--kuning);
  }
  .kartu[data-tone='jambu'] {
    --warna: var(--jambu);
  }
  .kartu.terbalik {
    transform: rotateY(180deg);
  }
  .muka {
    grid-area: 1 / 1;
    min-height: 168px;
    padding: var(--ruang-4);
    background: var(--warna);
    border-radius: 3px;
    backface-visibility: hidden;
    display: flex;
    flex-direction: column;
    gap: var(--ruang-2);
  }
  .belakang {
    transform: rotateY(180deg);
  }
  h3 {
    margin: 0;
    font-size: 0.875rem;
    font-weight: 700;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }
  .angka {
    margin: 0;
    font-family: var(--font-angka);
    font-weight: 800;
    font-size: 3.5rem;
    line-height: 0.95;
    font-variant-numeric: tabular-nums;
  }
  .kosong {
    font-size: 2rem;
    opacity: 0.6;
  }
  .sisa {
    margin: auto 0 0;
  }
  .sisa,
  .data {
    font-family: var(--font-data);
    font-size: 0.75rem;
  }
  .data {
    margin: 0;
    overflow-wrap: anywhere;
    line-height: 1.5;
  }
  dl {
    margin: auto 0 0;
    display: grid;
    gap: var(--ruang-2);
  }
  dl div {
    display: flex;
    justify-content: space-between;
    gap: var(--ruang-3);
    font-size: 0.8125rem;
  }
  dt {
    font-weight: 600;
  }
  dd {
    margin: 0;
    font-family: var(--font-data);
    font-variant-numeric: tabular-nums;
  }

  .kurang .muka {
    --warna: var(--jambu);
    background:
      repeating-linear-gradient(135deg, var(--tinta) 0 10px, var(--jambu) 10px 20px) top / 100% 14px no-repeat,
      var(--jambu);
    padding-top: calc(var(--ruang-4) + 14px);
  }
  .minus {
    display: inline-block;
    margin-right: 0.12em;
    padding: 0 0.16em;
    background: var(--tinta);
    color: var(--jambu);
    line-height: 0.85;
  }
  .tanda {
    margin: 0;
    align-self: flex-start;
    padding: 2px 8px;
    background: var(--tinta);
    color: var(--jambu);
    font-weight: 700;
    font-size: 0.8125rem;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }
</style>
