package products

import (
	"context"
	"sort" // Added for median calculation
	"sync"
	"testing"

	"fmt"
	"time"

	"encore.dev/beta/auth"
	"encore.dev/et"
	"github.com/stretchr/testify/require"
)

func TestProductsCRUD(t *testing.T) {
	userID := auth.UID("018d46e0-0000-7000-8000-000000000000")
	shopID := "018d46e0-0000-7000-8000-000000000001"
	ctx := context.Background()
	service := &Service{db: productsDB}

	var productID string
	var optionID string
	var optionValueIDs []string
	var variantID string

	t.Run("Create product draft", func(t *testing.T) {
		et.OverrideAuthInfo(userID, nil)
		desc := "Amazing Nike running shoes"
		resp, err := service.CreateProduct(ctx, &CreateProductParams{
			ShopID:      shopID,
			Title:       "Nike Air Max",
			Description: &desc,
			Tags:        []string{"shoes", "running", "nike"},
		})
		require.NoError(t, err)
		require.NotNil(t, resp.Product)
		require.Equal(t, "Nike Air Max", resp.Product.Title)
		require.Equal(t, "nike-air-max", resp.Product.Slug)
		require.Equal(t, StatusDraft, resp.Product.Status)
		productID = resp.Product.ID
	})

	t.Run("Create product option (Size)", func(t *testing.T) {
		et.OverrideAuthInfo(userID, nil)
		resp, err := service.CreateOption(ctx, productID, &CreateOptionParams{
			ProductID: productID,
			Name:      "Size",
			Position:  0,
			Values: []CreateOptionValueParams{
				{Value: "S"},
				{Value: "M"},
				{Value: "L"},
				{Value: "XL"},
			},
		})
		require.NoError(t, err)
		require.NotNil(t, resp.Option)
		require.Equal(t, "Size", resp.Option.Name)
		require.Len(t, resp.Option.Values, 4)
		optionID = resp.Option.ID
		for _, v := range resp.Option.Values {
			optionValueIDs = append(optionValueIDs, v.ID)
		}
	})

	t.Run("Create product variant", func(t *testing.T) {
		et.OverrideAuthInfo(userID, nil)
		price := 129.99
		sku := "NIKE-AM-S"
		resp, err := service.CreateVariant(ctx, productID, &CreateVariantParams{
			ProductID:         productID,
			Title:             "Nike Air Max - Size S",
			SKU:               &sku,
			Price:             &price,
			InventoryQuantity: 50,
			RequiresShipping:  true,
			IsTaxable:         true,
			Position:          0,
			OptionValueIDs:    []string{optionValueIDs[0]}, // Size S
		})
		require.NoError(t, err)
		require.NotNil(t, resp.Variant)
		require.Equal(t, "Nike Air Max - Size S", resp.Variant.Title)
		require.Equal(t, 129.99, *resp.Variant.Price)
		require.Len(t, resp.Variant.OptionValues, 1)
		variantID = resp.Variant.ID
	})

	t.Run("Get product with options and variants", func(t *testing.T) {
		et.OverrideAuthInfo(userID, nil)
		product, err := service.GetProduct(ctx, productID)
		require.NoError(t, err)
		require.NotNil(t, product)
		require.Len(t, product.Options, 1)
		require.Len(t, product.Variants, 1)
	})

	t.Run("Update product to active", func(t *testing.T) {
		et.OverrideAuthInfo(userID, nil)
		status := StatusActive
		product, err := service.UpdateProduct(ctx, productID, &UpdateProductParams{
			Status: &status,
		})
		require.NoError(t, err)
		require.Equal(t, StatusActive, product.Status)
		require.NotNil(t, product.PublishedAt)
	})

	t.Run("List products", func(t *testing.T) {
		et.OverrideAuthInfo(userID, nil)
		resp, err := service.ListProducts(ctx, &ListProductsParams{
			ShopID: shopID,
			Limit:  10,
		})
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(resp.Products), 1)
	})

	t.Run("Update variant", func(t *testing.T) {
		et.OverrideAuthInfo(userID, nil)
		newPrice := 99.99
		variant, err := service.UpdateVariant(ctx, variantID, &UpdateVariantParams{
			Price: &newPrice,
		})
		require.NoError(t, err)
		require.Equal(t, 99.99, *variant.Price)
	})

	t.Run("Delete variant", func(t *testing.T) {
		et.OverrideAuthInfo(userID, nil)
		err := service.DeleteVariant(ctx, variantID)
		require.NoError(t, err)
	})

	t.Run("Delete option", func(t *testing.T) {
		et.OverrideAuthInfo(userID, nil)
		err := service.DeleteOption(ctx, optionID)
		require.NoError(t, err)
	})

	t.Run("Delete product", func(t *testing.T) {
		et.OverrideAuthInfo(userID, nil)
		err := service.DeleteProduct(ctx, productID)
		require.NoError(t, err)
	})
}

// TestLargeScaleProductCreation tests creating a large number of products with options and variants.
// It measures the performance and outputs evaluation metrics to the console.
// To run: encore test ./products -run TestLargeScaleProductCreationOptimized
func TestLargeScaleProductCreationOptimized(t *testing.T) {
	const numProducts = 25000 // Small sample size for median calculation
	const numOptionsPerProduct = 2
	const numValuesPerOption = 3
	const numWorkers = 20 // Fewer workers for small sample to ensure tasks per worker
	const targetMillionProducts = 1_000_000

	userID := auth.UID("018d46e0-0000-7000-8000-000000000003") // Use a distinct user ID
	shopID := "018d46e0-0000-7000-8000-000000000003"           // Use a distinct shop ID for this test

	ctx := context.Background()
	service := &Service{db: productsDB}

	et.OverrideAuthInfo(userID, nil)

	// --- Cleanup function ---
	defer func() {
		t.Log("Starting cleanup of products created during TestLargeScaleProductCreationOptimized...")
		listResp, err := service.ListProducts(ctx, &ListProductsParams{ShopID: shopID})
		if err != nil {
			t.Logf("Error listing products for cleanup: %v", err)
			return
		}
		var wgCleanup sync.WaitGroup
		cleanupProductChan := make(chan string, numWorkers) // Channel to send product IDs for deletion

		// Start cleanup workers
		for w := 0; w < numWorkers; w++ {
			wgCleanup.Add(1)
			go func() {
				defer wgCleanup.Done()
				for productToDeleteID := range cleanupProductChan {
					err := service.DeleteProduct(ctx, productToDeleteID)
					if err != nil {
						t.Logf("Error deleting product %s during cleanup: %v", productToDeleteID, err)
					}
				}
			}()
		}

		// Send product IDs to cleanup workers
		for _, p := range listResp.Products {
			cleanupProductChan <- p.ID
		}
		close(cleanupProductChan) // Close channel to signal workers no more products
		wgCleanup.Wait()          // Wait for all cleanup workers to finish

		t.Log("Cleanup complete for TestLargeScaleProductCreationOptimized.")
	}()
	// --- End Cleanup ---

	t.Logf("Starting sample product creation for median calculation for shop %s...", shopID)
	t.Logf("Config: %d sample products, each with %d options, and %d values per option. Concurrency: %d workers.",
		numProducts, numOptionsPerProduct, numValuesPerOption, numWorkers)

	var productDurations []time.Duration // To store duration for each product's full creation flow
	var productDurationsMu sync.Mutex    // Mutex for productDurations

	// Use mutex for shared counters in concurrent environment
	var mu sync.Mutex
	totalProducts := 0
	totalOptions := 0
	totalVariants := 0

	// startTime for the entire sample run (not per-product)
	// Individual product creation times are collected in productDurations

	productIndexChan := make(chan int, numProducts) // Buffer all product indices
	for i := 0; i < numProducts; i++ {
		productIndexChan <- i
	}
	close(productIndexChan) // No more indices will be sent

	var wgCreation sync.WaitGroup
	for w := 0; w < numWorkers; w++ {
		wgCreation.Add(1)
		go func(workerID int) {
			defer wgCreation.Done()
			for i := range productIndexChan { // Each worker picks an index from the channel
				// Use a sub-context if individual operations might timeout
				productCtx := context.Background()

				// 1. Create Product
				productTitle := fmt.Sprintf("Benchmark Product %d (Worker %d)", i, workerID)
				createProductResp, err := service.CreateProduct(productCtx, &CreateProductParams{
					ShopID: shopID,
					Title:  productTitle,
				})
				if err != nil {
					t.Errorf("Worker %d: failed to create product %d: %v", workerID, i, err)
					continue // Skip to next product if creation fails
				}
				productID := createProductResp.Product.ID

				// Record start time for this product's creation, including options and variants
				productStartTime := time.Now()

				mu.Lock()
				totalProducts++
				mu.Unlock()

				var createdOptionValuesIDs []string

				for j := 0; j < numOptionsPerProduct; j++ {
					// 2. Create Product Option
					optionName := fmt.Sprintf("Option%d", j)
					var createOptionValues []CreateOptionValueParams
					for k := 0; k < numValuesPerOption; k++ {
						value := fmt.Sprintf("Value%d-%d", j, k)
						createOptionValues = append(createOptionValues, CreateOptionValueParams{Value: value})
					}

					createOptionResp, err := service.CreateOption(productCtx, productID, &CreateOptionParams{
						ProductID: productID,
						Name:      optionName,
						Position:  j,
						Values:    createOptionValues,
					})
					if err != nil {
						t.Errorf("Worker %d: failed to create option %q for product %s: %v", workerID, optionName, productID, err)
						continue
					}
					mu.Lock()
					totalOptions++
					mu.Unlock()

					for _, ov := range createOptionResp.Option.Values {
						createdOptionValuesIDs = append(createdOptionValuesIDs, ov.ID)
					}
				}

				// 3. Create Product Variants
				if len(createdOptionValuesIDs) == 0 && numOptionsPerProduct == 0 {
					price := 10.0 + float64(i)
					_, err = service.CreateVariant(productCtx, productID, &CreateVariantParams{
						ProductID: productID,
						Title:     "Default Variant",
						Price:     &price,
					})
					if err != nil {
						t.Errorf("Worker %d: failed to create default variant for product %s: %v", workerID, productID, err)
						continue
					}
					mu.Lock()
					totalVariants++
					mu.Unlock()
				} else {
					for k, ovID := range createdOptionValuesIDs {
						variantTitle := fmt.Sprintf("%s - Variant %d", productTitle, k)
						price := 10.0 + float64(i*1000+k) // Unique price per variant
						_, err = service.CreateVariant(productCtx, productID, &CreateVariantParams{
							ProductID:      productID,
							Title:          variantTitle,
							Price:          &price,
							OptionValueIDs: []string{ovID},
						})
						if err != nil {
							t.Errorf("Worker %d: failed to create variant %d for product %s: %v", workerID, k, productID, err)
							continue
						}
						mu.Lock()
						totalVariants++
						mu.Unlock()
					}

					// Record end time for this product's creation and store it
					productDuration := time.Since(productStartTime)
					productDurationsMu.Lock()
					productDurations = append(productDurations, productDuration)
					productDurationsMu.Unlock()
				}
			}
		}(w)
	}
	wgCreation.Wait()

	// Calculate median duration per product
	productDurationsMu.Lock() // Ensure all durations are collected before sorting
	sort.Slice(productDurations, func(i, j int) bool {
		return productDurations[i] < productDurations[j]
	})
	productDurationsMu.Unlock()

	medianDurationPerProduct := time.Duration(0)
	if len(productDurations) > 0 {
		mid := len(productDurations) / 2
		if len(productDurations)%2 == 0 {
			medianDurationPerProduct = (productDurations[mid-1] + productDurations[mid]) / 2
		} else {
			medianDurationPerProduct = productDurations[mid]
		}
	}

	// Extrapolate for 1 million products
	estimatedTimeForMillionProducts := medianDurationPerProduct * targetMillionProducts

	t.Logf("\n--- Product Creation Performance Extrapolation ---")
	t.Logf("  Test configuration for sample:")
	t.Logf("    - Sample products created: %d", totalProducts)
	t.Logf("    - Options per product: %d", numOptionsPerProduct)
	t.Logf("    - Values per option: %d", numValuesPerOption)
	t.Logf("    - Concurrent workers: %d", numWorkers)
	t.Logf("  Sample statistics:")
	t.Logf("    - Individual product creation times (sorted): %v", productDurations)
	t.Logf("    - Median time to create one product (incl. options/variants): %v", medianDurationPerProduct)
	t.Logf("  Extrapolation for %d products:", targetMillionProducts)
	t.Logf("    - Estimated total time: %v", estimatedTimeForMillionProducts)
	t.Logf("--------------------------------------------------")

	// Basic assertions to ensure the expected number of entities were attempted
	expectedVariants := 0
	if numOptionsPerProduct > 0 {
		expectedVariants = numProducts * numOptionsPerProduct * numValuesPerOption
	} else {
		expectedVariants = numProducts
	}

	require.Equal(t, numProducts, totalProducts, "expected number of products mismatch")
	require.Equal(t, numProducts*numOptionsPerProduct, totalOptions, "expected number of options mismatch")
	require.Equal(t, expectedVariants, totalVariants, "expected number of variants mismatch")
}
