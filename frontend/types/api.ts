export interface ApiMeta {
  page: number
  per_page: number
  total: number
}

export interface ApiErrorBody {
  code: string
  message: string
  details?: unknown
}

export interface ApiEnvelope<T> {
  success: boolean
  data: T
  meta: ApiMeta | null
  error: ApiErrorBody | null
}

export interface User {
  id: string
  name: string
  email: string
  role: 'user' | 'super_admin'
  status: 'active' | 'suspended'
  avatar_url: string | null
  created_at: string
}

export interface Wallet {
  id: string
  user_id: string
  balance: number
  updated_at: string
}

export interface WalletSummary {
  wallet: Wallet
  daily_claimed_today: boolean
  daily_claim_amount: number
  daily_topup_used: number
  daily_topup_limit: number
  max_wallet_balance: number
  topup_mode: 'auto' | 'manual'
}

export interface WalletTransaction {
  id: string
  wallet_id: string
  direction: 'credit' | 'debit'
  type: 'signup_bonus' | 'daily_claim' | 'topup' | 'voucher_redeem' | 'purchase' | 'refund' | 'admin_adjust'
  amount: number
  balance_after: number
  ref_type: string | null
  ref_id: string | null
  note: string | null
  created_at: string
}

export interface TopupRequest {
  id: string
  user_id: string
  amount: number
  status: 'pending' | 'approved' | 'rejected'
  mode: 'auto' | 'manual'
  halu_payment_code: string
  channel_label: string
  note: string | null
  reviewed_at: string | null
  created_at: string
}

export interface Category {
  id: string
  parent_id: string | null
  name: string
  slug: string
  sort_order: number
  children?: Category[]
}

export interface PriceTier {
  id: string
  min_qty: number
  max_qty: number | null
  price: number
}

export interface ProductVariant {
  id: string
  sku: string
  name: string
  stock: number
  image_url: string | null
  is_active: boolean
}

export interface ProductImage {
  id: string
  url: string
  sort_order: number
}

export interface ProductSummary {
  id: string
  title: string
  slug: string
  moq: number
  is_featured: boolean
  rating_avg: number
  rating_count: number
  sold_count: number
  min_price: number
  max_price: number
  thumbnail: string | null
  store_name: string
  store_slug: string
  store_city: string
  category_name: string
}

export interface ProductDetail {
  id: string
  title: string
  slug: string
  description: string
  status: string
  moq: number
  is_featured: boolean
  rating_avg: number
  rating_count: number
  sold_count: number
  store: {
    id: string
    name: string
    slug: string
    city: string
    description: string | null
  }
  category: Category
  images: ProductImage[]
  variants: ProductVariant[]
  price_tiers: PriceTier[]
  created_at: string
}

export interface Review {
  id: string
  user_name: string
  rating: number
  body: string
  created_at: string
}

export interface Banner {
  id: string
  title: string
  image_url: string
  link_url: string | null
  sort_order: number
  active?: boolean
}

export interface ShippingMethod {
  code: string
  name: string
  eta: string
  cost: number
}

export interface PublicSettings {
  site_name: string
  disclaimer_text: string
  maintenance_mode: boolean
  topup_mode: 'auto' | 'manual'
  daily_claim_amount: number
  shipping_methods?: ShippingMethod[]
}

export interface Address {
  id: string
  user_id: string
  label: string
  recipient: string
  phone: string
  city: string
  address_text: string
  is_default: boolean
  created_at: string
}

export interface CartItemDetail {
  id: string
  product_id: string
  product_slug: string
  title: string
  variant_id: string
  variant_name: string
  sku: string
  thumbnail: string | null
  qty: number
  moq: number
  stock: number
  unit_price: number
  subtotal: number
  selected: boolean
  is_available: boolean
  issue?: string
}

export interface CartStoreGroup {
  store_id: string
  store_name: string
  store_slug: string
  store_city: string
  subtotal: number
  is_self_owned: boolean
  items: CartItemDetail[]
}

export interface CartResponse {
  stores: CartStoreGroup[]
  selected_subtotal: number
  total_items: number
}

export interface CheckoutPreviewStore {
  store_id: string
  store_name: string
  shipping_method: ShippingMethod
  voucher_code?: string
  subtotal: number
  discount: number
  shipping_cost: number
  total: number
  items: CartItemDetail[]
}

export interface CheckoutPreviewResponse {
  address: Address
  stores: CheckoutPreviewStore[]
  grand_subtotal: number
  grand_discount: number
  grand_shipping: number
  grand_total: number
  wallet_balance: number
  sufficient: boolean
  shortfall: number
}

export interface Order {
  id: string
  order_no: string
  checkout_group_id: string
  user_id: string
  buyer_name?: string
  store_id: string
  store_name: string
  store_slug?: string
  status: 'pending_confirmation' | 'processing' | 'shipped' | 'in_transit' | 'completed' | 'cancelled' | 'refunded'
  subtotal: number
  discount: number
  shipping_cost: number
  total: number
  address_snapshot: Record<string, string>
  shipping_method_snapshot: Record<string, string | number>
  cancelled_reason?: string | null
  completed_at?: string | null
  created_at: string
  updated_at: string
}

export interface OrderItem {
  id: string
  order_id: string
  product_id: string
  product_slug?: string
  variant_id: string
  title_snapshot: string
  variant_name_snapshot: string
  unit_price: number
  qty: number
  subtotal: number
  has_reviewed: boolean
}

export interface OrderTracking {
  id: string
  order_id: string
  status: string
  message: string
  occurred_at: string
}

export interface OrderDetail {
  order: Order
  items: OrderItem[]
  tracking: OrderTracking[]
}

export interface CheckoutResult {
  checkout_group_id: string
  total_amount: number
  balance_after: number
  orders: Order[]
}

export interface NotificationItem {
  id: string
  user_id: string
  title: string
  body: string
  ref_type: string | null
  ref_id: string | null
  read_at: string | null
  created_at: string
}

export interface Store {
  id: string
  owner_id: string
  name: string
  slug: string
  city: string
  description: string | null
  logo_url: string | null
  virtual_revenue: number
  status: 'active' | 'suspended'
}

export interface SellerProductItem {
  id: string
  category_id: string
  category_name: string
  title: string
  slug: string
  description: string
  status: string
  moq: number
  sold_count: number
  thumbnail: string | null
  variants: ProductVariant[]
  price_tiers: PriceTier[]
  created_at: string
}

export interface Voucher {
  id: string
  code: string
  purpose: 'wallet_topup' | 'checkout_discount'
  discount_type: 'fixed' | 'percent'
  value: number
  max_discount: number | null
  min_spend: number
  quota: number
  used: number
  per_user_limit: number
  starts_at: string
  ends_at: string
  is_active: boolean
  created_at: string
}

export interface AuditLog {
  id: string
  admin_id: string
  admin_name?: string
  action: string
  entity: string
  entity_id: string | null
  before_data?: Record<string, unknown>
  after_data?: Record<string, unknown>
  reason?: string | null
  created_at: string
}

export interface AdminDashboardStats {
  total_users: number
  active_stores: number
  orders_today: number
  total_circulating_halu: number
  pending_topups: number
  topup_mode: 'auto' | 'manual'
}

export interface AdminUserRow extends User {
  wallet_balance: number
}

export interface AdminProductRow {
  id: string
  title: string
  slug: string
  status: string
  moq: number
  is_featured: boolean
  sold_count: number
  store_name: string
  category_name: string
}

export interface AdminTopupRow extends TopupRequest {
  user_name: string
  user_email: string
}

export interface AdminLedgerRow extends WalletTransaction {
  user_name: string
  user_email: string
}

export interface ChatProductSnippet {
  id: string
  title: string
  slug: string
  price: number
  thumbnail: string | null
}

export interface SellerChatRoomItem {
  id: string
  partner_store_id: string
  partner_store_name: string
  partner_store_slug: string
  partner_store_city: string
  partner_store_logo: string | null
  last_message: string
  last_message_at: string
  unread_count: number
}

export interface SellerChatMessage {
  id: string
  room_id: string
  sender_store_id: string
  product_id?: string | null
  product?: ChatProductSnippet | null
  content: string
  read_at: string | null
  created_at: string
}

export interface SellerChatReadPayload {
  room_id: string
  reader_store_id: string
  read_at: string
}

export type SellerChatWsEvent =
  | { type: 'new_message'; payload: SellerChatMessage }
  | { type: 'messages_read'; payload: SellerChatReadPayload }

