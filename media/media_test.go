package media

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	appauth "encore.app/auth"
	encauth "encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"encore.dev/et"
	"github.com/google/uuid"
)

const (
	TestFileName = "sample.jpg"
)

// testPNG returns the bytes from media/testdata/TestFileName (or media/TestFileName) if it exists,
// otherwise generates a valid 100×100 RGBA PNG with a colour gradient.
func testPNG(t *testing.T) []byte {
	t.Helper()
	for _, p := range []string{filepath.Join("testdata", TestFileName), TestFileName} {
		if data, err := os.ReadFile(p); err == nil {
			return data
		}
	}
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 100; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 2), G: uint8(y * 2), B: 128, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("failed to encode test PNG: %v", err)
	}
	return buf.Bytes()
}

// setAuth injects a minimal authenticated identity into the test process so that
// Encore's auth.UserID() returns a valid UID for the duration of the test run.
func setAuth(uid string) {
	et.OverrideAuthInfo(encauth.UID(uid), &appauth.AuthData{})
}

func newSvc() *Service {
	return &Service{db: mediaDB}
}

// assertErrCode is a helper that fails the test when err is nil or has a
// different error code than the expected one.
func assertErrCode(t *testing.T, err error, code errs.ErrCode) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error with code %v, got nil", code)
	}
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("expected *errs.Error, got %T: %v", err, err)
	}
	if e.Code != code {
		t.Errorf("error code = %v, want %v", e.Code, code)
	}
}

// saveTestOutput writes data to testdata/output/<filename>. It does not fail the test on errors (e.g. in CI).
func saveTestOutput(t *testing.T, filename string, data []byte) {
	t.Helper()
	dir := filepath.Join("testdata", "output")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Logf("saveTestOutput: mkdir %s: %v", dir, err)
		return
	}
	path := filepath.Join(dir, filename)
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Logf("saveTestOutput: write %s: %v", path, err)
		return
	}
	t.Logf("saved test output: %s (%d bytes)", path, len(data))
}

// downloadCacheAndSave downloads an object from MediaCache by key and saves it into testdata/output.
func downloadCacheAndSave(t *testing.T, ctx context.Context, cacheKey, filename string) {
	t.Helper()
	r := MediaCache.Download(ctx, cacheKey)
	defer r.Close()
	data, err := io.ReadAll(r)
	if err != nil {
		t.Logf("downloadCacheAndSave: %v", err)
		return
	}
	saveTestOutput(t, filename, data)
}

// ─── Pure-function tests ───────────────────────────────────────────────────

func TestSafeStorageFilename(t *testing.T) {
	tests := []struct {
		name     string
		original string
		session  string
		want     string
	}{
		{"jpg", "photo.jpg", "s1", "s1.jpg"},
		{"png", "image.png", "s2", "s2.png"},
		{"webp", "img.webp", "s3", "s3.webp"},
		{"no extension", "filename", "s4", "s4.bin"},
		{"spaces in name", "my photo.jpg", "s5", "s5.jpg"},
		{"uppercase ext", "IMAGE.PNG", "s6", "s6.PNG"},
		{"dotfile becomes ext", ".hidden", "s7", "s7.hidden"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := safeStorageFilename(tt.original, tt.session)
			if got != tt.want {
				t.Errorf("safeStorageFilename(%q, %q) = %q, want %q",
					tt.original, tt.session, got, tt.want)
			}
		})
	}
}

// ─── Storage-settings tests ────────────────────────────────────────────────

func TestGetOrCreateStorageSettings_CreatesDefaults(t *testing.T) {
	ctx := context.Background()
	shopID := "shop-" + uuid.New().String()

	s, err := newSvc().getOrCreateStorageSettings(ctx, shopID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.ShopID != shopID {
		t.Errorf("ShopID = %q, want %q", s.ShopID, shopID)
	}
	if s.MaxFileSizeBytes != DefaultMaxFileSize {
		t.Errorf("MaxFileSizeBytes = %d, want %d", s.MaxFileSizeBytes, DefaultMaxFileSize)
	}
	if s.MaxStorageBytes != DefaultMaxStorage {
		t.Errorf("MaxStorageBytes = %d, want %d", s.MaxStorageBytes, DefaultMaxStorage)
	}
	if s.UsedStorageBytes != 0 {
		t.Errorf("UsedStorageBytes = %d, want 0", s.UsedStorageBytes)
	}
}

func TestGetOrCreateStorageSettings_Idempotent(t *testing.T) {
	ctx := context.Background()
	shopID := "shop-" + uuid.New().String()
	svc := newSvc()

	s1, err := svc.getOrCreateStorageSettings(ctx, shopID)
	if err != nil {
		t.Fatalf("first call: %v", err)
	}
	s2, err := svc.getOrCreateStorageSettings(ctx, shopID)
	if err != nil {
		t.Fatalf("second call: %v", err)
	}
	if s1.MaxFileSizeBytes != s2.MaxFileSizeBytes || s1.MaxStorageBytes != s2.MaxStorageBytes {
		t.Error("second call returned different settings than the first")
	}
}

func TestUpdateStorageLimits(t *testing.T) {
	ctx := context.Background()
	setAuth("test-user")
	shopID := "shop-" + uuid.New().String()

	newMax := int64(5 * 1024 * 1024)       // 5 MB
	newStorage := int64(512 * 1024 * 1024) // 512 MB

	got, err := newSvc().UpdateStorageLimits(ctx, shopID, &UpdateStorageLimitsParams{
		MaxFileSizeBytes: &newMax,
		MaxStorageBytes:  &newStorage,
	})
	if err != nil {
		t.Fatalf("UpdateStorageLimits: %v", err)
	}
	if got.MaxFileSizeBytes != newMax {
		t.Errorf("MaxFileSizeBytes = %d, want %d", got.MaxFileSizeBytes, newMax)
	}
	if got.MaxStorageBytes != newStorage {
		t.Errorf("MaxStorageBytes = %d, want %d", got.MaxStorageBytes, newStorage)
	}
}

func TestGetStorageUsage_NewShop(t *testing.T) {
	ctx := context.Background()
	setAuth("test-user")
	shopID := "shop-" + uuid.New().String()

	got, err := newSvc().GetStorageUsage(ctx, shopID)
	if err != nil {
		t.Fatalf("GetStorageUsage: %v", err)
	}
	if got.ShopID != shopID {
		t.Errorf("ShopID = %q, want %q", got.ShopID, shopID)
	}
	if got.UsedStorageBytes != 0 {
		t.Errorf("UsedStorageBytes = %d, want 0", got.UsedStorageBytes)
	}
}

// ─── Media CRUD error cases ────────────────────────────────────────────────

func TestGetMediaByID_NotFound(t *testing.T) {
	ctx := context.Background()
	_, err := newSvc().getMediaByID(ctx, uuid.New().String())
	assertErrCode(t, err, errs.NotFound)
}

func TestDeleteMedia_NotFound(t *testing.T) {
	ctx := context.Background()
	setAuth("test-user")
	err := newSvc().DeleteMedia(ctx, uuid.New().String())
	assertErrCode(t, err, errs.NotFound)
}

func TestListMedia_Empty(t *testing.T) {
	ctx := context.Background()
	setAuth("test-user")
	shopID := "shop-" + uuid.New().String()

	resp, err := newSvc().ListMedia(ctx, &ListMediaParams{ShopID: shopID})
	if err != nil {
		t.Fatalf("ListMedia: %v", err)
	}
	if resp.Total != 0 || len(resp.Media) != 0 {
		t.Errorf("expected empty list, got total=%d items=%d", resp.Total, len(resp.Media))
	}
}

func TestListMedia_WithRecords(t *testing.T) {
	ctx := context.Background()
	setAuth("test-user")
	shopID := "shop-" + uuid.New().String()

	ids := [2]string{uuid.New().String(), uuid.New().String()}
	for _, id := range ids {
		id := id // pin for closure
		_, err := mediaDB.Exec(ctx, `
			INSERT INTO media_files (id, shop_id, original_filename, mime_type, file_size_bytes, storage_key, created_at, updated_at)
			VALUES ($1, $2, 'test.jpg', 'image/jpeg', 1024, $3, NOW(), NOW())
		`, id, shopID, "test/"+id+".jpg")
		if err != nil {
			t.Fatalf("insert media: %v", err)
		}
		t.Cleanup(func() { _, _ = mediaDB.Exec(ctx, `DELETE FROM media_files WHERE id = $1`, id) })
	}

	resp, err := newSvc().ListMedia(ctx, &ListMediaParams{ShopID: shopID, Limit: 10})
	if err != nil {
		t.Fatalf("ListMedia: %v", err)
	}
	if resp.Total != 2 {
		t.Errorf("Total = %d, want 2", resp.Total)
	}
	if len(resp.Media) != 2 {
		t.Errorf("len(Media) = %d, want 2", len(resp.Media))
	}
}

func TestListMedia_Pagination(t *testing.T) {
	ctx := context.Background()
	setAuth("test-user")
	shopID := "shop-" + uuid.New().String()

	const total = 5
	for i := 0; i < total; i++ {
		id := uuid.New().String()
		_, err := mediaDB.Exec(ctx, `
			INSERT INTO media_files (id, shop_id, original_filename, mime_type, file_size_bytes, storage_key, created_at, updated_at)
			VALUES ($1, $2, 'test.jpg', 'image/jpeg', 1024, $3, NOW(), NOW())
		`, id, shopID, "test/"+id+".jpg")
		if err != nil {
			t.Fatalf("insert: %v", err)
		}
		// Go 1.22+ loop variables are per-iteration; no capture needed.
		t.Cleanup(func() { _, _ = mediaDB.Exec(ctx, `DELETE FROM media_files WHERE id = $1`, id) })
	}

	page1, err := newSvc().ListMedia(ctx, &ListMediaParams{ShopID: shopID, Limit: 3, Offset: 0})
	if err != nil {
		t.Fatalf("page 1: %v", err)
	}
	if page1.Total != total {
		t.Errorf("Total = %d, want %d", page1.Total, total)
	}
	if len(page1.Media) != 3 {
		t.Errorf("page 1 len = %d, want 3", len(page1.Media))
	}

	page2, err := newSvc().ListMedia(ctx, &ListMediaParams{ShopID: shopID, Limit: 3, Offset: 3})
	if err != nil {
		t.Fatalf("page 2: %v", err)
	}
	if len(page2.Media) != 2 {
		t.Errorf("page 2 len = %d, want 2", len(page2.Media))
	}
}

func TestDeleteMedia_RemovesRecord(t *testing.T) {
	ctx := context.Background()
	setAuth("test-user")
	svc := newSvc()
	shopID := "shop-" + uuid.New().String()
	id := uuid.New().String()
	storageKey := "test/" + id + ".jpg"

	// storage settings must exist because DeleteMedia updates used_storage_bytes
	if _, err := svc.getOrCreateStorageSettings(ctx, shopID); err != nil {
		t.Fatalf("getOrCreateStorageSettings: %v", err)
	}
	_, err := mediaDB.Exec(ctx, `
		INSERT INTO media_files (id, shop_id, original_filename, mime_type, file_size_bytes, storage_key, created_at, updated_at)
		VALUES ($1, $2, 'del.jpg', 'image/jpeg', 512, $3, NOW(), NOW())
	`, id, shopID, storageKey)
	if err != nil {
		t.Fatalf("insert: %v", err)
	}

	if err := svc.DeleteMedia(ctx, id); err != nil {
		t.Fatalf("DeleteMedia: %v", err)
	}

	_, err = svc.getMediaByID(ctx, id)
	assertErrCode(t, err, errs.NotFound)
}

// ─── Upload-session error cases ────────────────────────────────────────────

func TestCompleteUpload_SessionNotFound(t *testing.T) {
	ctx := context.Background()
	setAuth("test-user")
	_, err := newSvc().CompleteUpload(ctx, &CompleteUploadParams{SessionID: uuid.New().String()})
	assertErrCode(t, err, errs.NotFound)
}

func TestCompleteUpload_AlreadyCompleted(t *testing.T) {
	ctx := context.Background()
	setAuth("test-user")
	shopID := "shop-" + uuid.New().String()
	sessionID := uuid.New().String()
	storageKey := "test/" + sessionID + ".png"

	_, err := mediaDB.Exec(ctx, `
		INSERT INTO upload_sessions (id, shop_id, presigned_url, storage_key, expires_at, completed, created_at)
		VALUES ($1, $2, 'http://example.com', $3, $4, true, NOW())
	`, sessionID, shopID, storageKey, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("insert session: %v", err)
	}
	t.Cleanup(func() { _, _ = mediaDB.Exec(ctx, `DELETE FROM upload_sessions WHERE id = $1`, sessionID) })

	_, err = newSvc().CompleteUpload(ctx, &CompleteUploadParams{SessionID: sessionID})
	assertErrCode(t, err, errs.FailedPrecondition)
}

func TestCompleteUpload_ExpiredSession(t *testing.T) {
	ctx := context.Background()
	setAuth("test-user")
	shopID := "shop-" + uuid.New().String()
	sessionID := uuid.New().String()
	storageKey := "test/" + sessionID + ".png"

	_, err := mediaDB.Exec(ctx, `
		INSERT INTO upload_sessions (id, shop_id, presigned_url, storage_key, expires_at, completed, created_at)
		VALUES ($1, $2, 'http://example.com', $3, $4, false, NOW())
	`, sessionID, shopID, storageKey, time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatalf("insert session: %v", err)
	}
	t.Cleanup(func() { _, _ = mediaDB.Exec(ctx, `DELETE FROM upload_sessions WHERE id = $1`, sessionID) })

	_, err = newSvc().CompleteUpload(ctx, &CompleteUploadParams{SessionID: sessionID})
	assertErrCode(t, err, errs.FailedPrecondition)
}

// ─── File-size / quota enforcement ────────────────────────────────────────

func TestCreateUploadURL_FileTooLarge(t *testing.T) {
	ctx := context.Background()
	setAuth("test-user")
	svc := newSvc()
	shopID := "shop-" + uuid.New().String()

	tinyLimit := int64(1024) // 1 KB
	if _, err := svc.UpdateStorageLimits(ctx, shopID, &UpdateStorageLimitsParams{MaxFileSizeBytes: &tinyLimit}); err != nil {
		t.Fatalf("UpdateStorageLimits: %v", err)
	}

	_, err := svc.CreateUploadURL(ctx, &CreateUploadURLParams{
		ShopID:   shopID,
		Filename: "big.png",
		MimeType: "image/png",
		FileSize: 2048, // 2 KB -  exceeds the 1 KB limit
	})
	assertErrCode(t, err, errs.InvalidArgument)
}

func TestCreateUploadURL_StorageQuotaExceeded(t *testing.T) {
	ctx := context.Background()
	setAuth("test-user")
	svc := newSvc()
	shopID := "shop-" + uuid.New().String()

	tinyStorage := int64(500) // 500 bytes total quota
	if _, err := svc.UpdateStorageLimits(ctx, shopID, &UpdateStorageLimitsParams{MaxStorageBytes: &tinyStorage}); err != nil {
		t.Fatalf("UpdateStorageLimits: %v", err)
	}

	_, err := svc.CreateUploadURL(ctx, &CreateUploadURLParams{
		ShopID:   shopID,
		Filename: "file.png",
		MimeType: "image/png",
		FileSize: 600, // exceeds 500 byte quota
	})
	assertErrCode(t, err, errs.ResourceExhausted)
}

// ─── Image processing integration ─────────────────────────────────────────

// TestProcessAndSaveMedia_PNG uploads a PNG to MediaOriginals, runs the full
// processing pipeline and verifies DB persistence + WebP conversion.
func TestProcessAndSaveMedia_PNG(t *testing.T) {
	ctx := context.Background()
	svc := newSvc()
	shopID := "shop-" + uuid.New().String()
	mediaID := uuid.New().String()
	storageKey := shopID + "/" + mediaID + "/" + mediaID + ".png"

	imgData := testPNG(t)
	w := MediaOriginals.Upload(ctx, storageKey)
	if _, err := w.Write(imgData); err != nil {
		w.Abort(err)
		t.Fatalf("write to storage: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("finalize upload: %v", err)
	}

	attrs, err := MediaOriginals.Attrs(ctx, storageKey)
	if err != nil {
		t.Fatalf("Attrs: %v", err)
	}

	altText := "test image"
	filename := "sample.png"
	media, err := svc.processAndSaveMedia(ctx, mediaID, shopID, storageKey, attrs, &altText, &filename)
	if err != nil {
		t.Fatalf("processAndSaveMedia: %v", err)
	}

	t.Cleanup(func() {
		_, _ = mediaDB.Exec(ctx, `DELETE FROM media_cache WHERE media_id = $1`, mediaID)
		_, _ = mediaDB.Exec(ctx, `DELETE FROM media_files WHERE id = $1`, mediaID)
		_ = MediaOriginals.Remove(ctx, storageKey)
		if media.WebpStorageKey != nil {
			_ = MediaCache.Remove(ctx, *media.WebpStorageKey)
		}
	})

	if media.ID != mediaID {
		t.Errorf("ID = %q, want %q", media.ID, mediaID)
	}
	if media.ShopID != shopID {
		t.Errorf("ShopID = %q, want %q", media.ShopID, shopID)
	}
	if media.OriginalFilename != filename {
		t.Errorf("OriginalFilename = %q, want %q", media.OriginalFilename, filename)
	}
	if media.Width == nil || *media.Width <= 0 {
		t.Error("Width should be a positive integer")
	}
	if media.Height == nil || *media.Height <= 0 {
		t.Error("Height should be a positive integer")
	}
	if media.WebpStorageKey == nil {
		t.Error("PNG input should produce a WebP conversion; WebpStorageKey must not be nil")
	}
	if media.FileSizeBytes <= 0 {
		t.Errorf("FileSizeBytes = %d, want > 0", media.FileSizeBytes)
	}

	// Verify DB persistence
	saved, err := svc.getMediaByID(ctx, mediaID)
	if err != nil {
		t.Fatalf("getMediaByID after save: %v", err)
	}
	if saved.StorageKey != storageKey {
		t.Errorf("persisted StorageKey = %q, want %q", saved.StorageKey, storageKey)
	}
	if saved.AltText == nil || *saved.AltText != altText {
		t.Errorf("persisted AltText = %v, want %q", saved.AltText, altText)
	}
	if media.WebpStorageKey != nil {
		downloadCacheAndSave(t, ctx, *media.WebpStorageKey, "ProcessAndSaveMedia_PNG_webp.webp")
	}
}

// TestProcessAndSaveMedia_FilenameFromKey verifies that when no original filename
// is supplied the service derives one from the storage key.
func TestProcessAndSaveMedia_FilenameFromKey(t *testing.T) {
	ctx := context.Background()
	svc := newSvc()
	shopID := "shop-" + uuid.New().String()
	mediaID := uuid.New().String()
	storageKey := shopID + "/" + mediaID + "/" + mediaID + ".png"

	w := MediaOriginals.Upload(ctx, storageKey)
	if _, err := w.Write(testPNG(t)); err != nil {
		w.Abort(err)
		t.Fatalf("write: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	attrs, err := MediaOriginals.Attrs(ctx, storageKey)
	if err != nil {
		t.Fatalf("Attrs: %v", err)
	}

	media, err := svc.processAndSaveMedia(ctx, mediaID, shopID, storageKey, attrs, nil, nil)
	if err != nil {
		t.Fatalf("processAndSaveMedia: %v", err)
	}

	t.Cleanup(func() {
		_, _ = mediaDB.Exec(ctx, `DELETE FROM media_cache WHERE media_id = $1`, mediaID)
		_, _ = mediaDB.Exec(ctx, `DELETE FROM media_files WHERE id = $1`, mediaID)
		_ = MediaOriginals.Remove(ctx, storageKey)
		if media.WebpStorageKey != nil {
			_ = MediaCache.Remove(ctx, *media.WebpStorageKey)
		}
	})

	if media.OriginalFilename == "" {
		t.Error("OriginalFilename should not be empty when derived from storage key")
	}
	if media.WebpStorageKey != nil {
		downloadCacheAndSave(t, ctx, *media.WebpStorageKey, "ProcessAndSaveMedia_FilenameFromKey_webp.webp")
	}
}

// TestGetOrCreateTransformedImage verifies that an already-processed image is
// resized on first request and returned from cache on subsequent requests.
func TestGetOrCreateTransformedImage(t *testing.T) {
	ctx := context.Background()
	svc := newSvc()
	shopID := "shop-" + uuid.New().String()
	mediaID := uuid.New().String()
	storageKey := shopID + "/" + mediaID + "/" + mediaID + ".png"

	// Upload original to MediaOriginals
	w := MediaOriginals.Upload(ctx, storageKey)
	if _, err := w.Write(testPNG(t)); err != nil {
		w.Abort(err)
		t.Fatalf("write: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	attrs, err := MediaOriginals.Attrs(ctx, storageKey)
	if err != nil {
		t.Fatalf("Attrs: %v", err)
	}

	media, err := svc.processAndSaveMedia(ctx, mediaID, shopID, storageKey, attrs, nil, nil)
	if err != nil {
		t.Fatalf("processAndSaveMedia: %v", err)
	}

	t.Cleanup(func() {
		_, _ = mediaDB.Exec(ctx, `DELETE FROM media_cache WHERE media_id = $1`, mediaID)
		_, _ = mediaDB.Exec(ctx, `DELETE FROM media_files WHERE id = $1`, mediaID)
		_ = MediaOriginals.Remove(ctx, storageKey)
		if media.WebpStorageKey != nil {
			_ = MediaCache.Remove(ctx, *media.WebpStorageKey)
		}
	})

	params := TransformParams{Width: 50, Height: 50, Fit: "cover"}

	key, err := svc.getOrCreateTransformedCacheKey(ctx, media, params)
	if err != nil {
		t.Fatalf("getOrCreateTransformedCacheKey: %v", err)
	}
	if key != "" {
		downloadCacheAndSave(t, ctx, key, "GetOrCreateTransformedImage_50x50_cover.webp")
	}

	url1, err := svc.getOrCreateTransformedImage(ctx, media, params)
	if err != nil {
		t.Fatalf("first getOrCreateTransformedImage: %v", err)
	}
	if url1 == "" {
		t.Error("expected non-empty URL from first transform call")
	}

	// Second call must hit the DB cache and return the same URL
	url2, err := svc.getOrCreateTransformedImage(ctx, media, params)
	if err != nil {
		t.Fatalf("second getOrCreateTransformedImage: %v", err)
	}
	if url1 != url2 {
		t.Errorf("cached URL mismatch: first=%q second=%q", url1, url2)
	}
}

// ─── Sample PNG: real photo (dimensions, quality, transforms) ───────────────

// TestSamplePNG_ProcessAndDimensions uses testdata/sample.png (or media/sample.png),
// runs the full pipeline, and checks dimensions, WebP presence, and a reasonable output size.
func TestSamplePNG_ProcessAndDimensions(t *testing.T) {
	imgData := testPNG(t)
	img, _, err := image.Decode(bytes.NewReader(imgData))
	if err != nil {
		t.Fatalf("decode test PNG: %v", err)
	}
	expectedW := img.Bounds().Dx()
	expectedH := img.Bounds().Dy()

	ctx := context.Background()
	svc := newSvc()
	shopID := "shop-" + uuid.New().String()
	mediaID := uuid.New().String()
	storageKey := shopID + "/" + mediaID + "/" + mediaID + ".png"

	w := MediaOriginals.Upload(ctx, storageKey)
	if _, err := w.Write(imgData); err != nil {
		w.Abort(err)
		t.Fatalf("write: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	attrs, err := MediaOriginals.Attrs(ctx, storageKey)
	if err != nil {
		t.Fatalf("Attrs: %v", err)
	}

	media, err := svc.processAndSaveMedia(ctx, mediaID, shopID, storageKey, attrs, nil, nil)
	if err != nil {
		t.Fatalf("processAndSaveMedia: %v", err)
	}

	t.Cleanup(func() {
		_, _ = mediaDB.Exec(ctx, `DELETE FROM media_cache WHERE media_id = $1`, mediaID)
		_, _ = mediaDB.Exec(ctx, `DELETE FROM media_files WHERE id = $1`, mediaID)
		_ = MediaOriginals.Remove(ctx, storageKey)
		if media.WebpStorageKey != nil {
			_ = MediaCache.Remove(ctx, *media.WebpStorageKey)
		}
	})

	if media.Width == nil || *media.Width != expectedW {
		t.Errorf("Width = %v, want %d", media.Width, expectedW)
	}
	if media.Height == nil || *media.Height != expectedH {
		t.Errorf("Height = %v, want %d", media.Height, expectedH)
	}
	if media.FileSizeBytes <= 0 {
		t.Errorf("FileSizeBytes = %d, want > 0", media.FileSizeBytes)
	}
	if media.WebpStorageKey == nil {
		t.Error("WebpStorageKey must be set (PNG → WebP conversion)")
	}
	if media.WebpStorageKey != nil {
		downloadCacheAndSave(t, ctx, *media.WebpStorageKey, "SamplePNG_ProcessAndDimensions_webp.webp")
	}
}

// TestSamplePNG_TransformsSizesAndFit checks resizing across sizes and fit modes:
// cover, contain, fill -  verifies dimensions and cached file size for each.
// Uses a single media and runs transforms sequentially (no subtests) to keep access
// to cached objects in an isolated test environment.
func TestSamplePNG_TransformsSizesAndFit(t *testing.T) {
	ctx := context.Background()
	svc := newSvc()
	shopID := "shop-" + uuid.New().String()
	mediaID := uuid.New().String()
	storageKey := shopID + "/" + mediaID + "/" + mediaID + ".png"

	w := MediaOriginals.Upload(ctx, storageKey)
	if _, err := w.Write(testPNG(t)); err != nil {
		w.Abort(err)
		t.Fatalf("write: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	attrs, err := MediaOriginals.Attrs(ctx, storageKey)
	if err != nil {
		t.Fatalf("Attrs: %v", err)
	}

	media, err := svc.processAndSaveMedia(ctx, mediaID, shopID, storageKey, attrs, nil, nil)
	if err != nil {
		t.Fatalf("processAndSaveMedia: %v", err)
	}

	t.Cleanup(func() {
		_, _ = mediaDB.Exec(ctx, `DELETE FROM media_cache WHERE media_id = $1`, mediaID)
		_, _ = mediaDB.Exec(ctx, `DELETE FROM media_files WHERE id = $1`, mediaID)
		_ = MediaOriginals.Remove(ctx, storageKey)
		if media.WebpStorageKey != nil {
			_ = MediaCache.Remove(ctx, *media.WebpStorageKey)
		}
	})

	if media.WebpStorageKey == nil {
		t.Fatal("need WebP in cache for transforms; processAndSaveMedia should set WebpStorageKey")
	}

	tests := []struct {
		name    string
		width   int
		height  int
		fit     string
		expectW int // 0 = only check that <= width/height (contain)
		expectH int
	}{
		{"small square cover", 80, 80, "cover", 80, 80},
		{"small square contain", 80, 80, "contain", 0, 0},
		{"small square fill", 80, 80, "fill", 80, 80},
		{"wide thumb cover", 200, 100, "cover", 200, 100},
		{"wide thumb contain", 200, 100, "contain", 0, 0},
		{"tall thumb cover", 100, 200, "cover", 100, 200},
		{"medium cover", 400, 300, "cover", 400, 300},
	}

	for _, tt := range tests {
		params := TransformParams{Width: tt.width, Height: tt.height, Fit: tt.fit}
		key, err := svc.getOrCreateTransformedCacheKey(ctx, media, params)
		if err != nil {
			t.Fatalf("%s: getOrCreateTransformedCacheKey: %v", tt.name, err)
		}
		if key == "" {
			t.Fatalf("%s: expected non-empty cache key", tt.name)
		}

		paramsStr := "w=" + strconv.Itoa(tt.width) + "&h=" + strconv.Itoa(tt.height) + "&fit=" + tt.fit
		var cacheW, cacheH int
		var fileSize int64
		err = mediaDB.QueryRow(ctx, `
			SELECT width, height, file_size_bytes FROM media_cache
			WHERE media_id = $1 AND transform_params = $2
		`, mediaID, paramsStr).Scan(&cacheW, &cacheH, &fileSize)
		if err != nil {
			t.Fatalf("%s: query cache row: %v", tt.name, err)
		}
		if fileSize <= 0 {
			t.Errorf("%s: file_size_bytes = %d, want > 0", tt.name, fileSize)
		}
		if tt.expectW > 0 && tt.expectH > 0 {
			if cacheW != tt.expectW || cacheH != tt.expectH {
				t.Errorf("%s: dimensions = %dx%d, want %dx%d", tt.name, cacheW, cacheH, tt.expectW, tt.expectH)
			}
		} else {
			if cacheW > tt.width || cacheH > tt.height {
				t.Errorf("%s: contain dimensions %dx%d must be <= %dx%d", tt.name, cacheW, cacheH, tt.width, tt.height)
			}
		}
		// Save the cached transform result into testdata/output for inspection.
		downloadCacheAndSave(t, ctx, key, "Transforms_"+strconv.Itoa(tt.width)+"x"+strconv.Itoa(tt.height)+"_"+tt.fit+".webp")
	}
}
