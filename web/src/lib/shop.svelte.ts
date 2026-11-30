import { api } from './api'
import { formatRupiah } from './format'
import type { Account, Catalog, Reply, Sealed, Transaction, View, Wire } from './types'

export type Action = 'load' | 'open' | 'activate' | 'balance' | 'topup' | 'buy' | 'export' | 'import'

export interface Receipt {
  transactionId: string
  total: Sealed
}

class Shop {
  view = $state<View>('plainteks')
  catalog = $state<Catalog | null>(null)
  accounts = $state<Account[]>([])
  activeId = $state<string | null>(null)
  balance = $state<Sealed | null>(null)
  receipt = $state<Receipt | null>(null)
  history = $state<Transaction[]>([])
  wire = $state<Wire | null>(null)
  pending = $state<Action | null>(null)
  error = $state<string | null>(null)
  notice = $state<string | null>(null)

  busy = $derived(this.pending !== null)

  active = $derived(this.accounts.find((a) => a.user_id === this.activeId) ?? null)
  overdrawn = $derived(this.balance !== null && this.balance.value < -0.5)

  async start() {
    await this.run('load', async () => {
      this.catalog = this.keep(await api.catalog())
      this.accounts = this.keep(await api.accounts())
      if (this.accounts.length > 0) await this.open(this.accounts[0].user_id)
    })
  }

  async open(userId: string) {
    await this.run('open', async () => {
      this.activeId = userId
      this.receipt = null
      this.balance = null
      this.history = []
      this.balance = this.keep(await api.balance(userId))
      this.history = this.keep(await api.transactions(userId))
    })
  }

  async activate(userId: string) {
    await this.run('activate', async () => {
      const account = this.keep(await api.activate(userId))
      this.accounts = [...this.accounts, account]
      this.activeId = account.user_id
      this.receipt = null
      this.balance = this.keep(await api.balance(account.user_id))
      this.history = []
      this.notice = `Akun ${account.user_id} aktif. Kuncinya tersimpan di perangkat ini.`
    })
  }

  async refreshBalance() {
    const userId = this.activeId
    if (!userId) return
    await this.run('balance', async () => {
      this.balance = this.keep(await api.balance(userId))
    })
  }

  async topup(amount: number) {
    const userId = this.activeId
    if (!userId) return
    await this.run('topup', async () => {
      this.balance = this.keep(await api.topup(userId, amount))
      this.notice = `Saldo bertambah ${formatRupiah(amount)}.`
    })
  }

  async buy(productId: number, discountId: number, quantity: number) {
    const userId = this.activeId
    if (!userId) return
    await this.run('buy', async () => {
      const result = this.keep(await api.transact(userId, productId, discountId, quantity))
      const transactWire = this.wire
      this.receipt = { transactionId: result.transaction_id, total: result.total }
      this.balance = result.balance
      this.notice = `Pembelian ${result.transaction_id} berhasil.`
      this.history = this.keep(await api.transactions(userId))
      this.wire = transactWire
    })
  }

  async exportKeys(): Promise<Blob | null> {
    const userId = this.activeId
    if (!userId) return null
    let blob: Blob | null = null
    await this.run('export', async () => {
      blob = await api.exportKeys(userId)
    })
    return blob
  }

  async importKeys(file: File) {
    const userId = this.activeId
    if (!userId) return
    await this.run('import', async () => {
      await api.importKeys(userId, file)
      this.accounts = this.keep(await api.accounts())
      this.balance = this.keep(await api.balance(userId))
      this.history = this.keep(await api.transactions(userId))
      this.notice = `Kunci akun ${userId} dipulihkan.`
    })
  }

  private keep<T>(reply: Reply<T>): T {
    this.wire = reply.wire
    return reply.data
  }

  dismissReceipt() {
    this.receipt = null
  }

  private async run(action: Action, work: () => Promise<void>) {
    this.pending = action
    this.error = null
    this.notice = null
    try {
      await work()
    } catch (failure) {
      this.error = failure instanceof Error ? failure.message : String(failure)
    } finally {
      this.pending = null
    }
  }
}

export const shop = new Shop()
