<script lang="ts">
  import { shop } from '../lib/shop.svelte'
  import type { View } from '../lib/types'

  const modes: { id: View; label: string }[] = [
    { id: 'plainteks', label: 'Plainteks' },
    { id: 'cipherteks', label: 'Cipherteks' },
  ]
</script>

<header>
  <h1>NKA Shop</h1>
  <p class="akun">
    {#if shop.active}
      <a href="#akun">Akun aktif <strong>{shop.active.user_id}</strong>, ganti</a>
    {:else}
      Belum ada akun aktif
    {/if}
  </p>
  <div class="mode" role="radiogroup" aria-label="Tampilan">
    {#each modes as mode}
      <button
        type="button"
        role="radio"
        aria-checked={shop.view === mode.id}
        class:aktif={shop.view === mode.id}
        onclick={() => (shop.view = mode.id)}
      >
        {mode.label}
      </button>
    {/each}
  </div>
</header>

<style>
  header {
    display: flex;
    align-items: center;
    gap: var(--ruang-5);
    padding: var(--ruang-4) var(--ruang-5);
    background: var(--tinta);
    border-bottom: 4px solid var(--kuning);
  }
  h1 {
    margin: 0;
    font-family: var(--font-angka);
    font-weight: 800;
    font-size: 2.25rem;
    letter-spacing: 0.03em;
    text-transform: uppercase;
    color: var(--kuning);
    line-height: 1;
  }
  .akun {
    margin: 0;
    margin-left: auto;
    color: #c4d6ee;
  }
  .akun a {
    color: inherit;
    text-underline-offset: 3px;
  }
  .akun strong {
    color: var(--teks-terpal);
  }
  .mode {
    display: flex;
    border: 2px solid var(--kuning);
    border-radius: 3px;
    overflow: hidden;
  }
  .mode button {
    padding: 8px 16px;
    border: 0;
    background: transparent;
    font-weight: 700;
    color: var(--kuning);
  }
  .mode button.aktif {
    background: var(--kuning);
    color: var(--tinta);
  }
  @media (max-width: 640px) {
    header {
      flex-wrap: wrap;
      gap: var(--ruang-3);
    }
    .akun {
      order: 3;
      margin-left: 0;
      width: 100%;
    }
    .mode {
      margin-left: auto;
    }
  }
</style>
