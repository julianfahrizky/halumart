package domain

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	Status       string    `json:"status"`
	TokenVersion int       `json:"-"`
	AvatarURL    *string   `json:"avatar_url"`
	CreatedAt    time.Time `json:"created_at"`
}

type Wallet struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Balance   int64     `json:"balance"`
	UpdatedAt time.Time `json:"updated_at"`
}

type WalletTransaction struct {
	ID             uuid.UUID  `json:"id"`
	WalletID       uuid.UUID  `json:"wallet_id"`
	Direction      string     `json:"direction"`
	Type           string     `json:"type"`
	Amount         int64      `json:"amount"`
	BalanceAfter   int64      `json:"balance_after"`
	RefType        *string    `json:"ref_type"`
	RefID          *uuid.UUID `json:"ref_id"`
	Note           *string    `json:"note"`
	IdempotencyKey *string    `json:"idempotency_key,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

type TopupRequest struct {
	ID              uuid.UUID  `json:"id"`
	UserID          uuid.UUID  `json:"user_id"`
	Amount          int64      `json:"amount"`
	Status          string     `json:"status"`
	Mode            string     `json:"mode"`
	HaluPaymentCode string     `json:"halu_payment_code"`
	ChannelLabel    string     `json:"channel_label"`
	Note            *string    `json:"note"`
	ReviewedAt      *time.Time `json:"reviewed_at"`
	CreatedAt       time.Time  `json:"created_at"`
}

type Store struct {
	ID             uuid.UUID `json:"id"`
	OwnerID        uuid.UUID `json:"owner_id"`
	Name           string    `json:"name"`
	Slug           string    `json:"slug"`
	City           string    `json:"city"`
	Description    *string   `json:"description"`
	LogoURL        *string   `json:"logo_url"`
	VirtualRevenue int64     `json:"virtual_revenue,omitempty"`
	Status         string    `json:"status"`
}

type Category struct {
	ID        uuid.UUID   `json:"id"`
	ParentID  *uuid.UUID  `json:"parent_id"`
	Name      string      `json:"name"`
	Slug      string      `json:"slug"`
	SortOrder int         `json:"sort_order"`
	Children  []*Category `json:"children,omitempty"`
}

type PriceTier struct {
	ID     uuid.UUID `json:"id"`
	MinQty int       `json:"min_qty"`
	MaxQty *int      `json:"max_qty"`
	Price  int64     `json:"price"`
}

type ProductVariant struct {
	ID       uuid.UUID `json:"id"`
	SKU      string    `json:"sku"`
	Name     string    `json:"name"`
	Stock    int       `json:"stock"`
	ImageURL *string   `json:"image_url"`
	IsActive bool      `json:"is_active"`
}

type ProductImage struct {
	ID        uuid.UUID `json:"id"`
	URL       string    `json:"url"`
	SortOrder int       `json:"sort_order"`
}

type ProductSummary struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	Slug        string    `json:"slug"`
	MOQ         int       `json:"moq"`
	IsFeatured  bool      `json:"is_featured"`
	RatingAvg   float64   `json:"rating_avg"`
	RatingCount int       `json:"rating_count"`
	SoldCount   int       `json:"sold_count"`
	MinPrice    int64     `json:"min_price"`
	MaxPrice    int64     `json:"max_price"`
	Thumbnail   *string   `json:"thumbnail"`
	StoreName   string    `json:"store_name"`
	StoreSlug   string    `json:"store_slug"`
	StoreCity   string    `json:"store_city"`
	Category    string    `json:"category_name"`
}

type ProductDetail struct {
	ID          uuid.UUID        `json:"id"`
	Title       string           `json:"title"`
	Slug        string           `json:"slug"`
	Description string           `json:"description"`
	Status      string           `json:"status"`
	MOQ         int              `json:"moq"`
	IsFeatured  bool             `json:"is_featured"`
	RatingAvg   float64          `json:"rating_avg"`
	RatingCount int              `json:"rating_count"`
	SoldCount   int              `json:"sold_count"`
	Store       Store            `json:"store"`
	Category    Category         `json:"category"`
	Images      []ProductImage   `json:"images"`
	Variants    []ProductVariant `json:"variants"`
	PriceTiers  []PriceTier      `json:"price_tiers"`
	CreatedAt   time.Time        `json:"created_at"`
}

type Review struct {
	ID        uuid.UUID `json:"id"`
	UserName  string    `json:"user_name"`
	Rating    int       `json:"rating"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

type Banner struct {
	ID        uuid.UUID `json:"id"`
	Title     string    `json:"title"`
	ImageURL  string    `json:"image_url"`
	LinkURL   *string   `json:"link_url"`
	SortOrder int       `json:"sort_order"`
	Active    bool      `json:"active"`
}

type ShippingMethod struct {
	Code string `json:"code"`
	Name string `json:"name"`
	ETA  string `json:"eta"`
	Cost int64  `json:"cost"`
}

type PublicSettings struct {
	SiteName        string           `json:"site_name"`
	DisclaimerText  string           `json:"disclaimer_text"`
	MaintenanceMode bool             `json:"maintenance_mode"`
	TopupMode       string           `json:"topup_mode"`
	DailyClaim      int64            `json:"daily_claim_amount"`
	ShippingMethods []ShippingMethod `json:"shipping_methods"`
}

type Address struct {
	ID          uuid.UUID `json:"id"`
	UserID      uuid.UUID `json:"user_id"`
	Label       string    `json:"label"`
	Recipient   string    `json:"recipient"`
	Phone       string    `json:"phone"`
	City        string    `json:"city"`
	AddressText string    `json:"address_text"`
	IsDefault   bool      `json:"is_default"`
	CreatedAt   time.Time `json:"created_at"`
}

type CartItemDetail struct {
	ID          uuid.UUID `json:"id"`
	ProductID   uuid.UUID `json:"product_id"`
	ProductSlug string    `json:"product_slug"`
	Title       string    `json:"title"`
	VariantID   uuid.UUID `json:"variant_id"`
	VariantName string    `json:"variant_name"`
	SKU         string    `json:"sku"`
	Thumbnail   *string   `json:"thumbnail"`
	Qty         int       `json:"qty"`
	MOQ         int       `json:"moq"`
	Stock       int       `json:"stock"`
	UnitPrice   int64     `json:"unit_price"`
	Subtotal    int64     `json:"subtotal"`
	Selected    bool      `json:"selected"`
	IsAvailable bool      `json:"is_available"`
	Issue       *string   `json:"issue,omitempty"`
}

type CartStoreGroup struct {
	StoreID       uuid.UUID        `json:"store_id"`
	StoreName     string           `json:"store_name"`
	StoreSlug     string           `json:"store_slug"`
	StoreCity     string           `json:"store_city"`
	Subtotal      int64            `json:"subtotal"`
	IsSelfOwned   bool             `json:"is_self_owned"`
	Items         []CartItemDetail `json:"items"`
}

type CartResponse struct {
	Stores           []CartStoreGroup `json:"stores"`
	SelectedSubtotal int64            `json:"selected_subtotal"`
	TotalItems       int              `json:"total_items"`
}

type CheckoutStoreInput struct {
	StoreID            uuid.UUID `json:"store_id"`
	ShippingMethodCode string    `json:"shipping_method_code"`
	VoucherCode        string    `json:"voucher_code,omitempty"`
}

type CheckoutRequest struct {
	AddressID uuid.UUID            `json:"address_id"`
	Stores    []CheckoutStoreInput `json:"stores"`
}

type CheckoutPreviewStore struct {
	StoreID        uuid.UUID        `json:"store_id"`
	StoreName      string           `json:"store_name"`
	ShippingMethod ShippingMethod   `json:"shipping_method"`
	VoucherCode    string           `json:"voucher_code,omitempty"`
	Subtotal       int64            `json:"subtotal"`
	Discount       int64            `json:"discount"`
	ShippingCost   int64            `json:"shipping_cost"`
	Total          int64            `json:"total"`
	Items          []CartItemDetail `json:"items"`
}

type CheckoutPreviewResponse struct {
	Address       Address                `json:"address"`
	Stores        []CheckoutPreviewStore `json:"stores"`
	GrandSubtotal int64                  `json:"grand_subtotal"`
	GrandDiscount int64                  `json:"grand_discount"`
	GrandShipping int64                  `json:"grand_shipping"`
	GrandTotal    int64                  `json:"grand_total"`
	WalletBalance int64                  `json:"wallet_balance"`
	Sufficient    bool                   `json:"sufficient"`
	Shortfall     int64                  `json:"shortfall"`
}

type Order struct {
	ID                     uuid.UUID      `json:"id"`
	OrderNo                string         `json:"order_no"`
	CheckoutGroupID        uuid.UUID      `json:"checkout_group_id"`
	UserID                 uuid.UUID      `json:"user_id"`
	BuyerName              string         `json:"buyer_name,omitempty"`
	StoreID                uuid.UUID      `json:"store_id"`
	StoreName              string         `json:"store_name"`
	StoreSlug              string         `json:"store_slug,omitempty"`
	Status                 string         `json:"status"`
	Subtotal               int64          `json:"subtotal"`
	Discount               int64          `json:"discount"`
	ShippingCost           int64          `json:"shipping_cost"`
	Total                  int64          `json:"total"`
	AddressSnapshot        map[string]any `json:"address_snapshot"`
	ShippingMethodSnapshot map[string]any `json:"shipping_method_snapshot"`
	CancelledReason        *string        `json:"cancelled_reason,omitempty"`
	CompletedAt            *time.Time     `json:"completed_at,omitempty"`
	CreatedAt              time.Time      `json:"created_at"`
	UpdatedAt              time.Time      `json:"updated_at"`
}

type OrderItem struct {
	ID                  uuid.UUID `json:"id"`
	OrderID             uuid.UUID `json:"order_id"`
	ProductID           uuid.UUID `json:"product_id"`
	ProductSlug         string    `json:"product_slug,omitempty"`
	VariantID           uuid.UUID `json:"variant_id"`
	TitleSnapshot       string    `json:"title_snapshot"`
	VariantNameSnapshot string    `json:"variant_name_snapshot"`
	UnitPrice           int64     `json:"unit_price"`
	Qty                 int       `json:"qty"`
	Subtotal            int64     `json:"subtotal"`
	HasReviewed         bool      `json:"has_reviewed"`
}

type OrderTracking struct {
	ID         uuid.UUID `json:"id"`
	OrderID    uuid.UUID `json:"order_id"`
	Status     string    `json:"status"`
	Message    string    `json:"message"`
	OccurredAt time.Time `json:"occurred_at"`
}

type OrderDetail struct {
	Order    Order           `json:"order"`
	Items    []OrderItem     `json:"items"`
	Tracking []OrderTracking `json:"tracking"`
}

type CheckoutResult struct {
	CheckoutGroupID uuid.UUID `json:"checkout_group_id"`
	TotalAmount     int64     `json:"total_amount"`
	BalanceAfter    int64     `json:"balance_after"`
	Orders          []Order   `json:"orders"`
}

type Notification struct {
	ID        uuid.UUID  `json:"id"`
	UserID    uuid.UUID  `json:"user_id"`
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	RefType   *string    `json:"ref_type"`
	RefID     *uuid.UUID `json:"ref_id"`
	ReadAt    *time.Time `json:"read_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type Voucher struct {
	ID           uuid.UUID `json:"id"`
	Code         string    `json:"code"`
	Purpose      string    `json:"purpose"`
	DiscountType string    `json:"discount_type"`
	Value        int64     `json:"value"`
	MaxDiscount  *int64    `json:"max_discount"`
	MinSpend     int64     `json:"min_spend"`
	Quota        int       `json:"quota"`
	Used         int       `json:"used"`
	PerUserLimit int       `json:"per_user_limit"`
	StartsAt     time.Time `json:"starts_at"`
	EndsAt       time.Time `json:"ends_at"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
}

type AuditLog struct {
	ID         uuid.UUID      `json:"id"`
	AdminID    uuid.UUID      `json:"admin_id"`
	AdminName  string         `json:"admin_name,omitempty"`
	Action     string         `json:"action"`
	Entity     string         `json:"entity"`
	EntityID   *string        `json:"entity_id"`
	BeforeData map[string]any `json:"before_data,omitempty"`
	AfterData  map[string]any `json:"after_data,omitempty"`
	Reason     *string        `json:"reason,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
}

type AdminDashboardStats struct {
	TotalUsers           int64  `json:"total_users"`
	ActiveStores         int64  `json:"active_stores"`
	OrdersToday          int64  `json:"orders_today"`
	TotalCirculatingHalu int64  `json:"total_circulating_halu"`
	PendingTopups        int64  `json:"pending_topups"`
	TopupMode            string `json:"topup_mode"`
}

