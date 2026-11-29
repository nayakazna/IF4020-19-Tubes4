export type View = 'plainteks' | 'cipherteks'

export interface Sealed<T = number> {
  value: T
  ciphertext: string
  bytes: number
}

export interface Product {
  id: number
  name: string
  price: number
}

export interface Discount {
  id: number
  code: string
  rate: number
  fixed_cut: number
}

export interface Catalog {
  products: Product[]
  discounts: Discount[]
}

export interface Account {
  user_id: string
  has_secret_key: boolean
}

export interface Metadata {
  product_id: number
  quantity: number
  discount_id: number
}

export interface Transaction {
  transaction_id: string
  metadata: Sealed<Metadata>
  total: Sealed
}

export interface TransactResult {
  transaction_id: string
  total: Sealed
  balance: Sealed
}

export interface Wire {
  method: 'GET' | 'POST'
  path: string
  request: unknown
  response: unknown
}

export interface Reply<T> {
  data: T
  // null when the local service answered without contacting the server
  wire: Wire | null
}
