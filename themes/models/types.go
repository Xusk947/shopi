package models

import (
	"encoding/json"
	"time"
)

type Theme struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description,omitempty"`
	Version     string    `json:"version"`
	IsPublished bool      `json:"is_published"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ThemeGlobals struct {
	ID          string          `json:"id"`
	ThemeID     string          `json:"theme_id"`
	Colors      json.RawMessage `json:"colors"`
	Typography  json.RawMessage `json:"typography"`
	Spacing     json.RawMessage `json:"spacing"`
	Borders     json.RawMessage `json:"borders"`
	Shadows     json.RawMessage `json:"shadows"`
	OtherStyles json.RawMessage `json:"other_styles"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type ColorScheme struct {
	Primary     string            `json:"primary"`
	Secondary   string            `json:"secondary"`
	Accent      string            `json:"accent"`
	Background  string            `json:"background"`
	Foreground  string            `json:"foreground"`
	Muted       string            `json:"muted"`
	MutedFg     string            `json:"muted_foreground"`
	Card        string            `json:"card"`
	CardFg      string            `json:"card_foreground"`
	Popover     string            `json:"popover"`
	PopoverFg   string            `json:"popover_foreground"`
	Border      string            `json:"border"`
	Input       string            `json:"input"`
	Ring        string            `json:"ring"`
	Destructive string            `json:"destructive"`
	Success     string            `json:"success"`
	Warning     string            `json:"warning"`
	Info        string            `json:"info"`
	Custom      map[string]string `json:"custom,omitempty"`
}

type Typography struct {
	FontFamily     string            `json:"font_family"`
	FontFamilyMono string            `json:"font_family_mono"`
	FontSizeBase   string            `json:"font_size_base"`
	FontSizes      map[string]string `json:"font_sizes"`
	FontWeights    map[string]string `json:"font_weights"`
	LineHeights    map[string]string `json:"line_heights"`
	LetterSpacings map[string]string `json:"letter_spacings,omitempty"`
}

type Spacing struct {
	Base  string            `json:"base"`
	Scale map[string]string `json:"scale"`
}

type Borders struct {
	Radius map[string]string `json:"radius"`
	Width  map[string]string `json:"width"`
}

type Shadows struct {
	Small  string `json:"small"`
	Medium string `json:"medium"`
	Large  string `json:"large"`
	XLarge string `json:"xlarge"`
	Inner  string `json:"inner"`
}

type ThemeComponent struct {
	ID            string          `json:"id"`
	ThemeID       string          `json:"theme_id"`
	ComponentName string          `json:"component_name"`
	ComponentType string          `json:"component_type"`
	Config        json.RawMessage `json:"config"`
	Styles        json.RawMessage `json:"styles"`
	Variants      json.RawMessage `json:"variants"`
	DefaultProps  json.RawMessage `json:"default_props"`
	Template      json.RawMessage `json:"template"`
	SortOrder     int             `json:"sort_order"`
	IsActive      bool            `json:"is_active"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

type ComponentConfig struct {
	ClassName  string                 `json:"class_name,omitempty"`
	BaseStyles map[string]interface{} `json:"base_styles,omitempty"`
	CustomCSS  string                 `json:"custom_css,omitempty"`
}

type ComponentVariant struct {
	Name   string                 `json:"name"`
	Styles map[string]interface{} `json:"styles"`
}

type ShopTheme struct {
	ID          string     `json:"id"`
	ShopID      string     `json:"shop_id"`
	ThemeID     string     `json:"theme_id"`
	IsActive    bool       `json:"is_active"`
	ActivatedAt *time.Time `json:"activated_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type ThemeVersion struct {
	ID        string          `json:"id"`
	ThemeID   string          `json:"theme_id"`
	Version   string          `json:"version"`
	Snapshot  json.RawMessage `json:"snapshot"`
	CreatedBy *string         `json:"created_by,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
}

type ThemeSnapshot struct {
	Theme      Theme            `json:"theme"`
	Globals    ThemeGlobals     `json:"globals"`
	Components []ThemeComponent `json:"components"`
}

type ThemePage struct {
	ID           string          `json:"id"`
	ThemeID      string          `json:"theme_id"`
	Route        string          `json:"route"`
	Title        string          `json:"title"`
	Description  *string         `json:"description,omitempty"`
	MetaData     json.RawMessage `json:"meta_data"`
	IsDynamic    bool            `json:"is_dynamic"`
	LayoutConfig json.RawMessage `json:"layout_config"`
	SEOConfig    json.RawMessage `json:"seo_config"`
	IsActive     bool            `json:"is_active"`
	SortOrder    int             `json:"sort_order"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

type PageComponent struct {
	ID          string          `json:"id"`
	PageID      string          `json:"page_id"`
	ComponentID string          `json:"component_id"`
	Section     string          `json:"section"`
	SortOrder   int             `json:"sort_order"`
	Props       json.RawMessage `json:"props"`
	Conditions  json.RawMessage `json:"conditions"`
	IsActive    bool            `json:"is_active"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}
