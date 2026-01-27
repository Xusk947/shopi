package media

import (
	"time"

	"encore.dev/storage/objects"
	"encore.dev/storage/sqldb"
)

//encore:service
type Service struct {
	db *sqldb.Database
}

var mediaDB = sqldb.NewDatabase("media", sqldb.DatabaseConfig{
	Migrations: "./migrations",
})

var MediaOriginals = objects.NewBucket("media-originals", objects.BucketConfig{
	Versioned: false,
})

var MediaCache = objects.NewBucket("media-cache", objects.BucketConfig{
	Public: true,
})

func initService() (*Service, error) {
	return &Service{db: mediaDB}, nil
}

const (
	DefaultMaxFileSize   int64 = 20 * 1024 * 1024       // 20MB
	DefaultMaxStorage    int64 = 2 * 1024 * 1024 * 1024 // 2GB
	PresignedURLDuration       = 15 * time.Minute
)

type ShopStorageSettings struct {
	ShopID           string    `json:"shop_id"`
	MaxFileSizeBytes int64     `json:"max_file_size_bytes"`
	MaxStorageBytes  int64     `json:"max_storage_bytes"`
	UsedStorageBytes int64     `json:"used_storage_bytes"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type MediaFile struct {
	ID               string    `json:"id"`
	ShopID           string    `json:"shop_id"`
	OriginalFilename string    `json:"original_filename"`
	MimeType         string    `json:"mime_type"`
	FileSizeBytes    int64     `json:"file_size_bytes"`
	Width            *int      `json:"width"`
	Height           *int      `json:"height"`
	StorageKey       string    `json:"storage_key"`
	WebpStorageKey   *string   `json:"webp_storage_key"`
	AltText          *string   `json:"alt_text"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
	URL              string    `json:"url,omitempty"`
}

type MediaCacheEntry struct {
	ID              string    `json:"id"`
	MediaID         string    `json:"media_id"`
	TransformParams string    `json:"transform_params"`
	StorageKey      string    `json:"storage_key"`
	FileSizeBytes   int64     `json:"file_size_bytes"`
	Width           *int      `json:"width"`
	Height          *int      `json:"height"`
	CreatedAt       time.Time `json:"created_at"`
}

type UploadSession struct {
	ID           string    `json:"id"`
	ShopID       string    `json:"shop_id"`
	PresignedURL string    `json:"presigned_url"`
	StorageKey   string    `json:"storage_key"`
	ExpiresAt    time.Time `json:"expires_at"`
	Completed    bool      `json:"completed"`
	MediaID      *string   `json:"media_id"`
	CreatedAt    time.Time `json:"created_at"`
}
