package products

import (
	"time"

	"encore.dev/storage/sqldb"
)

//encore:service
type Service struct {
	db *sqldb.Database
}

var productsDB = sqldb.NewDatabase("products", sqldb.DatabaseConfig{
	Migrations: "./migrations",
})

func initService() (*Service, error) {
	return &Service{db: productsDB}, nil
}

type ProductStatus string

const (
	StatusDraft    ProductStatus = "draft"
	StatusActive   ProductStatus = "active"
	StatusArchived ProductStatus = "archived"
)

type Product struct {
	ID          string        `json:"id"`
	ShopID      string        `json:"shop_id"`
	Title       string        `json:"title"`
	Description *string       `json:"description"`
	Slug        string        `json:"slug"`
	Status      ProductStatus `json:"status"`
	Vendor      *string       `json:"vendor"`
	ProductType *string       `json:"product_type"`
	Tags        []string      `json:"tags"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
	PublishedAt *time.Time    `json:"published_at"`

	Options  []ProductOption  `json:"options,omitempty"`
	Variants []ProductVariant `json:"variants,omitempty"`
	ImageIDs []string         `json:"image_ids,omitempty"` // References to media service
}

type ProductOption struct {
	ID        string               `json:"id"`
	ProductID string               `json:"product_id"`
	Name      string               `json:"name"`
	Position  int                  `json:"position"`
	Values    []ProductOptionValue `json:"values,omitempty"`
	CreatedAt time.Time            `json:"created_at"`
}

type ProductOptionValue struct {
	ID       string   `json:"id"`
	OptionID string   `json:"option_id"`
	Value    string   `json:"value"`
	Position int      `json:"position"`
	ImageIDs []string `json:"image_ids,omitempty"` // References to media service
}

type ProductVariant struct {
	ID                string    `json:"id"`
	ProductID         string    `json:"product_id"`
	Title             string    `json:"title"`
	SKU               *string   `json:"sku"`
	Barcode           *string   `json:"barcode"`
	Price             *float64  `json:"price"`
	CompareAtPrice    *float64  `json:"compare_at_price"`
	CostPerItem       *float64  `json:"cost_per_item"`
	InventoryQuantity int       `json:"inventory_quantity"`
	Weight            *float64  `json:"weight"`
	WeightUnit        string    `json:"weight_unit"`
	RequiresShipping  bool      `json:"requires_shipping"`
	IsTaxable         bool      `json:"is_taxable"`
	Position          int       `json:"position"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`

	OptionValues []ProductOptionValue `json:"option_values,omitempty"`
	ImageIDs     []string             `json:"image_ids,omitempty"` // References to media service
}
