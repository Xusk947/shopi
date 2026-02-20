package flows

import (
	"context"

	"encore.app/ai/core"
)

// TaskRunner выполняет одну задачу (запрос) в контексте магазина и стримит ответ через onToken.
// imageParts — инлайн-части изображений (mime+base64) для мультимодального ввода; imageIDs — media ID для подстановки в create_product image_ids.
type TaskRunner interface {
	Run(ctx context.Context, query string, shopID string, onToken core.StreamCallback, imageParts []ImagePart, imageIDs []string, history []core.Message, pageContext *core.PageContext) error
}

// ThemeFlowRunner возвращает TaskRunner, который запускает ThemeFlow (design-theme промпт + инструменты темы).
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

// ProductFlowRunner возвращает TaskRunner для ProductFlow (product-shop промпт + инструменты каталога).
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

// ShopRAGFlowRunner возвращает TaskRunner для ShopRAGFlow (shop-rag промпт + RAG контекст).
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
