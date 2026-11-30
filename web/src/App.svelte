<script lang="ts">
  import { onMount } from 'svelte'
  import Catalog from './components/Catalog.svelte'
  import Checkout from './components/Checkout.svelte'
  import Header from './components/Header.svelte'
  import History from './components/History.svelte'
  import Rail from './components/Rail.svelte'
  import Wallet from './components/Wallet.svelte'
  import Wire from './components/Wire.svelte'
  import { shop } from './lib/shop.svelte'

  let productId = $state<number | null>(null)

  onMount(() => shop.start())
</script>

<Header />

<div class="kerangka">
  <aside class="kiri"><Rail /></aside>

  <main>
    <div class="pesan" aria-live="polite">
      {#if shop.view === 'cipherteks'}
        <p class="mode-cipher">
          Tampilan cipherteks. Kartu menunjukkan cipherteks yang disimpan dan dihitung server, beserta hasil dekripsi mentah di
          perangkat ini. Panel lalu lintas di bawah riwayat memuat permintaan terakhir ke server.
        </p>
      {/if}
      {#if shop.error}
        <p class="galat" role="alert">{shop.error}</p>
      {/if}
      {#if shop.notice}
        <p class="kabar">
          <span>{shop.notice}</span>
          <button type="button" aria-label="Tutup pesan" onclick={() => (shop.notice = null)}>
            <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M4 4l8 8M12 4l-8 8" /></svg>
          </button>
        </p>
      {/if}
      {#if shop.overdrawn}
        <p class="peringatan" role="alert">
          Saldo negatif. Tagihan melebihi saldo. Server tetap memotongnya karena tidak bisa memeriksa angkanya. Isi saldo untuk menutup selisihnya.
        </p>
      {/if}
    </div>
    <div class="katalog"><Catalog selectedId={productId} onselect={(id) => (productId = id)} /></div>
    <div class="riwayat"><History /></div>
    {#if shop.view === 'cipherteks'}
      <div class="lalu-lintas"><Wire /></div>
    {/if}
  </main>

  <aside class="kanan">
    <div class="saldo"><Wallet /></div>
    <div class="beli"><Checkout {productId} /></div>
  </aside>
</div>

<style>
  .kerangka {
    display: grid;
    grid-template-columns: 260px minmax(0, 1fr) 360px;
    gap: var(--ruang-5);
    padding: var(--ruang-5);
    max-width: 1500px;
    margin: 0 auto;
    align-items: start;
  }
  main,
  .kanan {
    display: grid;
    gap: var(--ruang-5);
  }
  .kanan {
    gap: var(--ruang-6);
  }
  .pesan {
    display: grid;
    gap: var(--ruang-3);
  }
  .pesan:empty {
    display: none;
  }
  .mode-cipher {
    margin: 0;
    padding: var(--ruang-3) var(--ruang-4);
    border: 2px solid var(--hijau);
    border-radius: 3px;
    background: var(--tinta);
    font-size: 0.875rem;
  }
  .kabar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--ruang-3);
  }
  .kabar button {
    display: grid;
    place-items: center;
    width: 28px;
    height: 28px;
    flex: none;
    padding: 0;
    border: 0;
    border-radius: 3px;
    background: transparent;
    color: var(--tinta);
  }
  .kabar button:hover {
    background: var(--kuning);
  }
  .kabar svg {
    width: 16px;
    height: 16px;
    fill: none;
    stroke: currentColor;
    stroke-width: 2.5;
    stroke-linecap: round;
  }
  @media (max-width: 1100px) {
    .kerangka {
      grid-template-columns: minmax(0, 1fr) 340px;
    }
    .kiri {
      grid-column: 1 / -1;
    }
  }
  @media (max-width: 760px) {
    .kerangka {
      grid-template-columns: minmax(0, 1fr);
      padding: var(--ruang-4);
    }
    main,
    .kanan {
      display: contents;
    }
    .pesan {
      order: 0;
    }
    .saldo {
      order: 1;
    }
    .katalog {
      order: 2;
    }
    .beli {
      order: 3;
    }
    .riwayat {
      order: 4;
    }
    .lalu-lintas {
      order: 5;
    }
    .kiri {
      order: 6;
    }
  }
</style>
