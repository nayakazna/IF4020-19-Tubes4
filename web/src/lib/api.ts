import { mockApi } from './mock'
import type { Account, Catalog, Reply, Sealed, Transaction, TransactResult } from './types'

const useMock = import.meta.env.VITE_MOCK !== 'false'

async function call<T>(method: 'GET' | 'POST', path: string, body?: unknown): Promise<Reply<T>> {
  const response = await fetch(`/api${path}`, {
    method,
    headers: body ? { 'Content-Type': 'application/json' } : undefined,
    body: body ? JSON.stringify(body) : undefined,
  })
  await ensureOk(response)
  return response.json()
}

async function ensureOk(response: Response) {
  if (!response.ok) {
    const problem = await response.json().catch(() => ({ message: response.statusText }))
    throw new Error(problem.message ?? response.statusText)
  }
}

const live = {
  catalog: () => call<Catalog>('GET', '/catalog'),
  accounts: () => call<Account[]>('GET', '/accounts'),
  activate: (userId: string) => call<Account>('POST', '/accounts', { user_id: userId }),
  balance: (userId: string) => call<Sealed>('GET', `/accounts/${userId}/balance`),
  topup: (userId: string, amount: number) => call<Sealed>('POST', `/accounts/${userId}/topup`, { amount }),
  transact: (userId: string, productId: number, discountId: number, quantity: number) =>
    call<TransactResult>('POST', `/accounts/${userId}/transact`, {
      product_id: productId,
      discount_id: discountId,
      quantity,
    }),
  transactions: (userId: string) => call<Transaction[]>('GET', `/accounts/${userId}/transactions`),
  exportKeys: async (userId: string) => {
    const response = await fetch(`/api/accounts/${userId}/keys`)
    await ensureOk(response)
    return response.blob()
  },
  importKeys: async (userId: string, file: File) => {
    await ensureOk(await fetch(`/api/accounts/${userId}/keys`, { method: 'POST', body: file }))
  },
}

export const api: typeof live = useMock ? (mockApi as unknown as typeof live) : live
