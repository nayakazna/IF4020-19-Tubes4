import type {
  Account,
  Catalog,
  Reply,
  Sealed,
  Transaction,
  TransactResult,
  Wire,
} from './types'

const CIPHERTEXT_BYTES = 393_000
const ALPHABET = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/'

const catalog: Catalog = {
  products: [
    { id: 1, name: 'Kopi Arabika 250 g', price: 12500 },
    { id: 2, name: 'Teh Hijau 100 g', price: 8000 },
    { id: 3, name: 'Cokelat Batang', price: 15000 },
  ],
  discounts: [
    { id: 0, code: '', rate: 0, fixed_cut: 0 },
    { id: 1, code: 'HEMAT10', rate: 0.1, fixed_cut: 0 },
    { id: 2, code: 'POTONG500', rate: 0, fixed_cut: 500 },
    { id: 3, code: 'KOMBO', rate: 0.1, fixed_cut: 500 },
  ],
}

interface Ledger {
  hasKey: boolean
  balance: number
  history: { id: string; productId: number; discountId: number; quantity: number; total: number }[]
}

const ledgers = new Map<string, Ledger>()
let nextTransaction = 1

function cipher(): string {
  let out = ''
  for (let i = 0; i < 160; i++) out += ALPHABET[Math.floor(Math.random() * 64)]
  return out
}

function seal<T>(value: T, noisy = false): Sealed<T> {
  const decrypted = noisy && typeof value === 'number' ? ((value + (Math.random() - 0.5) * 2e-6) as T) : value
  return { value: decrypted, ciphertext: cipher(), bytes: CIPHERTEXT_BYTES }
}

function wire(method: Wire['method'], path: string, request: unknown, response: unknown): Wire {
  return { method, path, request, response }
}

function pause<T>(value: T): Promise<T> {
  return new Promise((resolve) => setTimeout(() => resolve(value), 160))
}

function ledgerOf(userId: string): Ledger {
  const ledger = ledgers.get(userId)
  if (!ledger) throw new Error(`Akun ${userId} belum diaktifkan`)
  return ledger
}

function bill(productId: number, discountId: number, quantity: number): number {
  const product = catalog.products.find((p) => p.id === productId)
  const discount = catalog.discounts.find((d) => d.id === discountId)
  if (!product || !discount) throw new Error('Produk atau kode diskon tidak dikenal')
  return product.price * quantity * (1 - discount.rate) - discount.fixed_cut
}

function record(userId: string, productId: number, discountId: number, quantity: number, total: number): string {
  const ledger = ledgerOf(userId)
  const id = `trx-${String(nextTransaction++).padStart(4, '0')}`
  ledger.history.push({ id, productId, discountId, quantity, total })
  ledger.balance -= total
  return id
}

function seedAccount(userId: string, balance: number) {
  ledgers.set(userId, { hasKey: true, balance, history: [] })
}

seedAccount('alya', 100000)
record('alya', 1, 1, 2, bill(1, 1, 2))
seedAccount('budi', 20000)
record('budi', 3, 0, 3, bill(3, 0, 3))

export const mockApi = {
  catalog: () => pause<Reply<Catalog>>({ data: catalog, wire: wire('GET', '/catalog', null, catalog) }),

  accounts: () =>
    pause<Reply<Account[]>>({
      data: [...ledgers].map(([user_id, l]) => ({ user_id, has_secret_key: l.hasKey })),
      wire: wire('GET', '/accounts', null, null),
    }),

  activate: (userId: string) => {
    if (ledgers.has(userId)) return Promise.reject(new Error(`Akun ${userId} sudah aktif`))
    seedAccount(userId, 0)
    const balance = seal(0, true)
    return pause<Reply<Account>>({
      data: { user_id: userId, has_secret_key: true },
      wire: wire(
        'POST',
        '/activate',
        { user_id: userId, public_context: cipher(), initial_balance: balance.ciphertext },
        { status: 'active', user_id: userId, balance: balance.ciphertext },
      ),
    })
  },

  balance: (userId: string) => {
    const balance = seal(ledgerOf(userId).balance, true)
    return pause<Reply<Sealed>>({
      data: balance,
      wire: wire('GET', `/balance/${userId}`, null, { user_id: userId, balance: balance.ciphertext }),
    })
  },

  topup: (userId: string, amount: number) => {
    const ledger = ledgerOf(userId)
    ledger.balance += amount
    const sent = seal(amount)
    const balance = seal(ledger.balance, true)
    return pause<Reply<Sealed>>({
      data: balance,
      wire: wire('POST', '/topup', { user_id: userId, amount: sent.ciphertext }, { user_id: userId, balance: balance.ciphertext }),
    })
  },

  transact: (userId: string, productId: number, discountId: number, quantity: number) => {
    const ledger = ledgerOf(userId)
    const total = bill(productId, discountId, quantity)
    const id = record(userId, productId, discountId, quantity, total)
    const sentQuantity = seal(quantity)
    const sentMetadata = seal({ product_id: productId, quantity, discount_id: discountId })
    const result: TransactResult = { transaction_id: id, total: seal(total, true), balance: seal(ledger.balance, true) }
    return pause<Reply<TransactResult>>({
      data: result,
      wire: wire(
        'POST',
        '/transact',
        { user_id: userId, product_id: productId, discount_id: discountId, quantity: sentQuantity.ciphertext, metadata: sentMetadata.ciphertext },
        { transaction_id: id, total: result.total.ciphertext, balance: result.balance.ciphertext },
      ),
    })
  },

  transactions: (userId: string) => {
    const rows: Transaction[] = ledgerOf(userId).history.map((h) => ({
      transaction_id: h.id,
      metadata: seal({ product_id: h.productId, quantity: h.quantity, discount_id: h.discountId }),
      total: seal(h.total, true),
    }))
    return pause<Reply<Transaction[]>>({
      data: rows.reverse(),
      wire: wire('GET', `/transactions/${userId}`, null, rows.map((r) => ({ transaction_id: r.transaction_id, metadata: r.metadata.ciphertext, total: r.total.ciphertext }))),
    })
  },

  exportKeys: (userId: string) => {
    ledgerOf(userId)
    const body = JSON.stringify({ catatan: 'Berkas tiruan, bukan kunci sungguhan', user_id: userId }, null, 2)
    return pause(new Blob([body], { type: 'application/json' }))
  },

  importKeys: (userId: string) => {
    ledgerOf(userId).hasKey = true
    return pause(undefined)
  },
}
