package flows

import (
	"context"

	"encore.app/ai/core"
)

// TaskRunner runs a single task (query) within a shop context and streams the response via onToken.
// imageParts are inline image parts (mime+base64) for multimodal input; imageIDs are media IDs to pass into tools like create_product image_ids.
type TaskRunner interface {
	Run(ctx context.Context, query string, shopID string, onToken core.StreamCallback, imageParts []ImagePart, imageIDs []string, history []core.Message, pageContext *core.PageContext) error
}

// ThemeFlowRunner returns a TaskRunner that runs ThemeFlow (design-theme prompt + theme tools).
func ThemeFlowRunner(flow ThemeFlow) TaskRunner {
	return &themeRunner{flow: flow}
}

type themeRunner struct {
	flow ThemeFlow
}

func (r *themeRunner) Run(ctx context.Context, query string, shopID string, onToken core.StreamCallback, imageParts []ImagePart, imageIDs []string, history []core.Message, pageContext *core.PageContext) error {
	for v, err := range r.flow.Stream(ctx, ThemeFlowInput{Query: query, ShopID: shopID, History: history, PageContext: pageContext}) {
		if err != nil {
			return err
		}
		if v != nil && !v.Done && v.Stream != "" && onToken != nil {
			_ = onToken(ctx, []byte(v.Stream))
		}
	}
	return nil
}

// ProductFlowRunner returns a TaskRunner for ProductFlow (product-shop prompt + catalog tools).
func ProductFlowRunner(flow ProductFlow) TaskRunner {
	return &productRunner{flow: flow}
}

type productRunner struct {
	flow ProductFlow
}

func (r *productRunner) Run(ctx context.Context, query string, shopID string, onToken core.StreamCallback, imageParts []ImagePart, imageIDs []string, history []core.Message, pageContext *core.PageContext) error {
	for v, err := range r.flow.Stream(ctx, ProductFlowInput{Query: query, ShopID: shopID, ImageParts: imageParts, ImageIDs: imageIDs, History: history, PageContext: pageContext}) {
		if err != nil {
			return err
		}
		if v != nil && !v.Done && v.Stream != "" && onToken != nil {
			_ = onToken(ctx, []byte(v.Stream))
		}
	}
	return nil
}

// ShopRAGFlowRunner returns a TaskRunner for ShopRAGFlow (shop-rag prompt + RAG context).
func ShopRAGFlowRunner(flow ShopRAGFlow) TaskRunner {
	return &shopRAGRunner{flow: flow}
}

type shopRAGRunner struct {
	flow ShopRAGFlow
}

func (r *shopRAGRunner) Run(ctx context.Context, query string, shopID string, onToken core.StreamCallback, imageParts []ImagePart, imageIDs []string, history []core.Message, pageContext *core.PageContext) error {
	for v, err := range r.flow.Stream(ctx, ShopRAGFlowInput{Query: query, ShopID: shopID, ImageParts: imageParts, History: history, PageContext: pageContext}) {
		if err != nil {
			return err
		}
		if v != nil && !v.Done && v.Stream != "" && onToken != nil {
			_ = onToken(ctx, []byte(v.Stream))
		}
	}
	return nil
}
