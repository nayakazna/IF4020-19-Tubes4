<script lang="ts">
  import { shop } from '../lib/shop.svelte'

  let newId = $state('')
  let picker: HTMLInputElement

  async function activate(event: SubmitEvent) {
    event.preventDefault()
    const id = newId.trim()
    if (!id) return
    await shop.activate(id)
    if (!shop.error) newId = ''
  }

  async function exportKeys() {
    const blob = await shop.exportKeys()
    if (!blob || !shop.activeId) return
    const link = document.createElement('a')
    link.href = URL.createObjectURL(blob)
    link.download = `${shop.activeId}-kunci.json`
    link.click()
    URL.revokeObjectURL(link.href)
  }

  async function importKeys() {
    const file = picker.files?.[0]
    if (file) await shop.importKeys(file)
    picker.value = ''
  }
</script>

<nav aria-label="Akun" id="akun">
  <h2 class="judul-bagian">Akun</h2>

  {#if shop.accounts.length === 0}
    <p class="catatan">Belum ada akun. Aktifkan akun pertama. Kuncinya dibuat di perangkat ini.</p>
  {:else}
    <ul>
      {#each shop.accounts as account (account.user_id)}
        <li>
          <button
            type="button"
            class="akun"
            aria-pressed={shop.activeId === account.user_id}
            onclick={() => shop.open(account.user_id)}
          >
            <strong>{account.user_id}</strong>
            <span class:hilang={!account.has_secret_key}>
              {account.has_secret_key ? 'Kunci ada di perangkat' : 'Kunci rahasia hilang'}
            </span>
          </button>
        </li>
      {/each}
    </ul>
  {/if}

  <form onsubmit={activate}>
    <label class="isian">
      ID pengguna baru
      <input bind:value={newId} placeholder="mis. citra" autocomplete="off" />
    </label>
    <button class="tombol utama" disabled={shop.busy || !newId.trim()}>
      {shop.pending === 'activate' ? 'Membuat kunci…' : 'Aktifkan akun'}
    </button>
  </form>

  <section class="kunci">
    <h3>Kunci {shop.activeId ?? 'akun'}</h3>
    <div class="aksi">
      <button class="tombol" type="button" disabled={!shop.activeId || shop.busy} onclick={exportKeys}>
        {shop.pending === 'export' ? 'Mengekspor…' : 'Ekspor kunci'}
      </button>
      <button class="tombol" type="button" disabled={!shop.activeId || shop.busy} onclick={() => picker.click()}>
        {shop.pending === 'import' ? 'Mengimpor…' : 'Impor kunci'}
      </button>
    </div>
    <input bind:this={picker} type="file" class="sr-only" tabindex="-1" onchange={importKeys} />
    {#if shop.active && !shop.active.has_secret_key}
      <p class="peringatan">Kunci rahasia akun ini tidak ada di perangkat. Impor berkas kunci untuk membuka saldo dan riwayat.</p>
    {/if}
  </section>
</nav>

<style>
  nav {
    display: grid;
    gap: var(--ruang-4);
    align-content: start;
  }
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
    display: grid;
    gap: var(--ruang-2);
  }
  .akun {
    width: 100%;
    display: grid;
    gap: 2px;
    padding: var(--ruang-3) var(--ruang-4);
    text-align: left;
    background: var(--terpal-gelap);
    border: 2px solid transparent;
    border-radius: 3px;
  }
  .akun:hover {
    background: var(--terpal-terang);
  }
  .akun[aria-pressed='true'] {
    background: var(--kertas);
    color: var(--tinta);
    border-color: var(--kuning);
  }
  .akun span {
    font-size: 0.8125rem;
  }
  .hilang {
    font-weight: 700;
    color: var(--jambu);
  }
  .akun[aria-pressed='false'] .hilang {
    color: #ffb3cd;
  }
  form {
    display: grid;
    gap: var(--ruang-3);
    padding-top: var(--ruang-4);
    border-top: 2px solid var(--terpal-terang);
  }
  .kunci {
    display: grid;
    gap: var(--ruang-3);
    padding-top: var(--ruang-4);
    border-top: 2px solid var(--terpal-terang);
  }
  h3 {
    margin: 0;
    font-size: 0.875rem;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }
  .aksi {
    display: grid;
    gap: var(--ruang-2);
  }
  @media (max-width: 1100px) {
    .aksi {
      grid-template-columns: 1fr 1fr;
    }
  }
</style>
