package model

import "time"

type Seller struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Email     string    `json:"email" db:"email"`
	Password  string    `json:"-" db:"password_hash"`
	Currency  string    `json:"currency" db:"default_currency"`
	Status    int       `json:"status" db:"status"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type Platform struct {
	ID         int64  `json:"id" db:"id"`
	SellerID   int64  `json:"seller_id" db:"seller_id"`
	Type       string `json:"type" db:"type"` // amazon, shopify, shopee
	Name       string `json:"name" db:"name"`
	AuthToken  string `json:"-" db:"auth_token"`
	StoreID    string `json:"store_id" db:"store_id"`
	Status     int    `json:"status" db:"status"`
}

type Product struct {
	ID          int64     `json:"id" db:"id"`
	SellerID    int64     `json:"seller_id" db:"seller_id"`
	SKU         string    `json:"sku" db:"sku"`
	Title       string    `json:"title" db:"title"`
	Category    string    `json:"category" db:"category"`
	CostPrice   float64   `json:"cost_price" db:"cost_price"`
	Weight      float64   `json:"weight" db:"weight"` // kg
	ImageURL    string    `json:"image_url" db:"image_url"`
	Status      int       `json:"status" db:"status"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type Warehouse struct {
	ID       int64   `json:"id" db:"id"`
	SellerID int64   `json:"seller_id" db:"seller_id"`
	Name     string  `json:"name" db:"name"`
	Location string  `json:"location" db:"location"`
	Country  string  `json:"country" db:"country"`
}

type Inventory struct {
	ID           int64 `json:"id" db:"id"`
	WarehouseID  int64 `json:"warehouse_id" db:"warehouse_id"`
	ProductID    int64 `json:"product_id" db:"product_id"`
	AvailableQty int   `json:"available_qty" db:"available_qty"`
	LockedQty    int   `json:"locked_qty" db:"locked_qty"`
}

type Order struct {
	ID             int64     `json:"id" db:"id"`
	SellerID       int64     `json:"seller_id" db:"seller_id"`
	PlatformID     int64     `json:"platform_id" db:"platform_id"`
	PlatformOrderNo string  `json:"platform_order_no" db:"platform_order_no"`
	BuyerName      string    `json:"buyer_name" db:"buyer_name"`
	Country        string    `json:"country" db:"country"`
	Currency       string    `json:"currency" db:"currency"`
	Amount         float64   `json:"amount" db:"amount"`
	ShippingFee    float64   `json:"shipping_fee" db:"shipping_fee"`
	PlatformFee    float64   `json:"platform_fee" db:"platform_fee"`
	Status         string    `json:"status" db:"status"` // pending, shipped, delivered, cancelled
	TrackingNo     string    `json:"tracking_no" db:"tracking_no"`
	LogisticsCo    string    `json:"logistics_co" db:"logistics_co"`
	OrderedAt      time.Time `json:"ordered_at" db:"ordered_at"`
	SyncedAt       time.Time `json:"synced_at" db:"synced_at"`
}

type OrderItem struct {
	ID        int64   `json:"id" db:"id"`
	OrderID   int64   `json:"order_id" db:"order_id"`
	ProductID int64   `json:"product_id" db:"product_id"`
	SKU       string  `json:"sku" db:"sku"`
	Title     string  `json:"title" db:"title"`
	Quantity  int     `json:"quantity" db:"quantity"`
	UnitPrice float64 `json:"unit_price" db:"unit_price"`
}

type PurchaseOrder struct {
	ID         int64     `json:"id" db:"id"`
	SellerID   int64     `json:"seller_id" db:"seller_id"`
	SupplierID int64     `json:"supplier_id" db:"supplier_id"`
	TotalCost  float64   `json:"total_cost" db:"total_cost"`
	Currency   string    `json:"currency" db:"currency"`
	Status     string    `json:"status" db:"status"` // draft, submitted, received
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

type Supplier struct {
	ID       int64  `json:"id" db:"id"`
	SellerID int64  `json:"seller_id" db:"seller_id"`
	Name     string `json:"name" db:"name"`
	Contact  string `json:"contact" db:"contact"`
	Phone    string `json:"phone" db:"phone"`
	Country  string `json:"country" db:"country"`
}

type ProfitRecord struct {
	ID            int64    `json:"id" db:"id"`
	SellerID      int64    `json:"seller_id" db:"seller_id"`
	OrderID       int64    `json:"order_id" db:"order_id"`
	Revenue       float64  `json:"revenue" db:"revenue"`
	Cost          float64  `json:"cost" db:"cost"`
	ShippingCost  float64  `json:"shipping_cost" db:"shipping_cost"`
	PlatformFee   float64  `json:"platform_fee" db:"platform_fee"`
	ExchangeRate  float64  `json:"exchange_rate" db:"exchange_rate"`
	Profit        float64  `json:"profit" db:"profit"`
	Margin        float64  `json:"margin" db:"margin"`
	Currency      string   `json:"currency" db:"currency"`
}

type ExchangeRate struct {
	ID        int64     `json:"id" db:"id"`
	From      string    `json:"from" db:"from_curr"`
	To        string    `json:"to" db:"to_curr"`
	Rate      float64   `json:"rate" db:"rate"`
	Date      string    `json:"date" db:"date"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}
