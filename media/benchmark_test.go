package media

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
)

func TestImageProcessingPerformance(t *testing.T) {
	ctx := context.Background()
	svc := newSvc()
	shopID := "bench-" + uuid.New().String()
	mediaID := uuid.New().String()
	storageKey := shopID + "/" + mediaID + "/" + mediaID + ".png"

	imgData := benchmarkTestPNG(t)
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

	testCases := []struct {
		name   string
		width  int
		height int
		fit    string
	}{
		{"50x50_cover", 50, 50, "cover"},
		{"50x50_fill", 50, 50, "fill"},
		{"100x100_cover", 100, 100, "cover"},
		{"100x100_fill", 100, 100, "fill"},
		{"400x400_cover", 400, 400, "cover"},
		{"400x400_fill", 400, 400, "fill"},
		{"200x100_cover", 200, 100, "cover"},
		{"200x100_fill", 200, 100, "fill"},
	}

	duration := 10 * time.Second
	results := make([]benchmarkResult, 0, len(testCases))

	for _, tc := range testCases {
		result := runBenchmarkCase(t, ctx, svc, media, tc.name, tc.width, tc.height, tc.fit, duration)
		results = append(results, result)
	}

	generateExcelReport(results, t)
}

type benchmarkResult struct {
	Name        string
	Width       int
	Height      int
	Fit         string
	Count       int
	Duration    time.Duration
	AvgDuration time.Duration
	MinDuration time.Duration
	MaxDuration time.Duration
}

func runBenchmarkCase(t *testing.T, ctx context.Context, svc *Service, media *MediaFile, name string, width, height int, fit string, duration time.Duration) benchmarkResult {
	t.Logf("Running benchmark: %s (%dx%d, fit=%s) for %v", name, width, height, fit, duration)

	params := TransformParams{Width: width, Height: height, Fit: fit}

	start := time.Now()
	count := 0
	var minDuration, maxDuration time.Duration
	var totalDuration time.Duration

	for time.Since(start) < duration {
		iterStart := time.Now()
		_, err := svc.getOrCreateTransformedCacheKey(ctx, media, params)
		if err != nil {
			t.Logf("error: %v", err)
			continue
		}
		iterDuration := time.Since(iterStart)

		count++
		totalDuration += iterDuration
		if minDuration == 0 || iterDuration < minDuration {
			minDuration = iterDuration
		}
		if iterDuration > maxDuration {
			maxDuration = iterDuration
		}
	}

	avgDuration := time.Duration(0)
	if count > 0 {
		avgDuration = totalDuration / time.Duration(count)
	}

	rate := float64(count) / duration.Seconds()
	t.Logf("  Processed: %d images, Rate: %.2f img/s, Avg: %v, Min: %v, Max: %v",
		count, rate, avgDuration, minDuration, maxDuration)

	return benchmarkResult{
		Name:        name,
		Width:       width,
		Height:      height,
		Fit:         fit,
		Count:       count,
		Duration:    time.Since(start),
		AvgDuration: avgDuration,
		MinDuration: minDuration,
		MaxDuration: maxDuration,
	}
}

func generateExcelReport(results []benchmarkResult, t *testing.T) {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "Sheet1"
	headers := []string{"Test Name", "Width", "Height", "Fit", "Images Processed", "Total Duration (s)", "Avg Duration (ms)", "Min Duration (ms)", "Max Duration (ms)", "Images/sec"}
	row := 1
	for col, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(col+1, row)
		_ = f.SetCellValue(sheet, cell, header)
	}

	for _, r := range results {
		row++
		data := []interface{}{
			r.Name,
			r.Width,
			r.Height,
			r.Fit,
			r.Count,
			fmt.Sprintf("%.2f", r.Duration.Seconds()),
			fmt.Sprintf("%.3f", float64(r.AvgDuration.Microseconds())/1000.0),
			fmt.Sprintf("%.3f", float64(r.MinDuration.Microseconds())/1000.0),
			fmt.Sprintf("%.3f", float64(r.MaxDuration.Microseconds())/1000.0),
			fmt.Sprintf("%.2f", float64(r.Count)/r.Duration.Seconds()),
		}
		for col, val := range data {
			cell, _ := excelize.CoordinatesToCellName(col+1, row)
			_ = f.SetCellValue(sheet, cell, val)
		}
	}

	dir := filepath.Join("testdata", "output")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Logf("mkdir %s: %v", dir, err)
		return
	}
	path := filepath.Join(dir, "benchmark_results.xlsx")
	if err := f.SaveAs(path); err != nil {
		t.Logf("SaveAs %s: %v", path, err)
		return
	}
	t.Logf("Benchmark results saved to: %s", path)
}

func benchmarkTestPNG(tb testing.TB) []byte {
	tb.Helper()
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
		tb.Fatalf("failed to encode test PNG: %v", err)
	}
	return buf.Bytes()
}
