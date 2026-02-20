# Сохранение результатов тестов LLM

Система автоматически сохраняет результаты тестов LLM для анализа и отладки.

## Структура сохраненных данных

Каждый тест сохраняется в `testdata/llm_results/` как JSON файл со следующей структурой:

```json
{
  "test_name": "TestToolCall_JSONInputFormat_create_product",
  "timestamp": "2026-02-19T12:00:00Z",
  "prompt": "{\"title\": \"Test Product\"}",
  "expected": "Tool should return success",
  "actual": "Product 'Test Product' created successfully with ID=abc123",
  "passed": true,
  "error": "",
  "provider": "auto",
  "model": "auto",
  "duration": "100ms",
  "metadata": {
    "tool_name": "create_product",
    "shop_id": "test-shop",
    "duration_ms": 100
  }
}
```

## Использование в тестах

### Простой способ (рекомендуется)

```go
import (
    "encore.app/ai/internal/test"
)

func TestMyTool(t *testing.T) {
    ctx := context.Background()
    tool := GetAgentTools(ctx, "test-shop", nil)[0]
    
    prompt := `{"title": "Test"}`
    expected := "Tool should succeed"
    
    result, err := tool.Call(ctx, prompt)
    passed := err == nil
    
    // Автоматически сохраняет результат
    test.SaveToolResult(
        "TestMyTool",
        prompt,
        expected,
        result,
        err,
        passed,
        tool.Name(),
        map[string]any{"shop_id": "test-shop"},
    )
    
    assert.NoError(t, err)
}
```

### С измерением времени

```go
import (
    "encore.app/ai/internal/test"
)

func TestMyToolWithTiming(t *testing.T) {
    ctx := context.Background()
    tool := GetAgentTools(ctx, "test-shop", nil)[0]
    
    prompt := `{"title": "Test"}`
    expected := "Tool should succeed"
    
    start := time.Now()
    result, err := tool.Call(ctx, prompt)
    duration := time.Since(start)
    
    passed := err == nil
    
    // Сохраняет с детальной информацией
    _ = test.SaveResult(
        "TestMyToolWithTiming",
        prompt,
        expected,
        result,
        passed,
        err,
        "auto", // или конкретный "gemini", "openai"
        "auto", // или конкретный "gemini-2.5-flash"
        duration,
        map[string]any{
            "tool_name": tool.Name(),
            "shop_id": "test-shop",
        },
    )
    
    assert.NoError(t, err)
}
```

### Использование helper функции

```go
import (
    "encore.app/ai/internal/test"
)

func TestMyToolHelper(t *testing.T) {
    ctx := context.Background()
    tool := GetAgentTools(ctx, "test-shop", nil)[0]
    
    // Автоматически запускает тест и сохраняет результат
    result, err := test.RunToolTestAndSave(
        ctx,
        "TestMyToolHelper",
        tool,
        `{"title": "Test"}`,
        "Tool should succeed",
        map[string]any{"shop_id": "test-shop"},
    )
    
    assert.NoError(t, err)
    assert.NotEmpty(t, result)
}
```

## Просмотр результатов

### Список всех результатов

```bash
ls ai/testdata/llm_results/
```

### Просмотр конкретного результата

```bash
cat ai/testdata/llm_results/TestToolCall_JSONInputFormat_create_product_20260219_120000.json | jq
```

### Поиск неудачных тестов

```bash
# Найти все неудачные тесты
grep -l '"passed": false' ai/testdata/llm_results/*.json

# Показать только имена тестов и ошибки
for f in ai/testdata/llm_results/*.json; do
    if grep -q '"passed": false' "$f"; then
        echo "$f:"
        jq -r '.test_name + ": " + .error' "$f"
    fi
done
```

### Статистика по тестам

```bash
# Подсчет успешных/неудачных тестов
echo "Passed: $(grep -c '"passed": true' ai/testdata/llm_results/*.json)"
echo "Failed: $(grep -c '"passed": false' ai/testdata/llm_results/*.json)"
```

## Что сохраняется

- **test_name**: Имя теста
- **timestamp**: Когда тест был запущен
- **prompt**: Входной промпт/запрос
- **expected**: Что ожидалось (опционально)
- **actual**: Что фактически вернул LLM
- **passed**: Прошел ли тест (true/false)
- **error**: Сообщение об ошибке, если тест провалился
- **provider**: Провайдер LLM (auto/gemini/openai/kimi)
- **model**: Модель LLM (auto или конкретная)
- **duration**: Время выполнения
- **metadata**: Дополнительный контекст (tool_name, shop_id и т.д.)

## Преимущества

1. **Отладка**: Видно точно, что вернул LLM при провале теста
2. **Мониторинг**: Отслеживание поведения LLM во времени
3. **Сравнение**: Сравнение разных провайдеров/моделей
4. **Документация**: История взаимодействий с LLM
5. **Анализ**: Понимание паттернов успешных/неудачных запросов

## Примечания

- Результаты тестов автоматически игнорируются git (добавлены в .gitignore)
- Сохранение результатов не ломает тесты - если сохранение не удалось, тест продолжает работать
- Файлы именуются как `<test_name>_<timestamp>.json` для удобной сортировки
