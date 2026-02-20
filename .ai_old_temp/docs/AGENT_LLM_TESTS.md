# Тесты агента с реальным LLM

Эти тесты вызывают реального AI агента с LLM и сохраняют результаты взаимодействия.

## Тесты

### `TestAgentWithLLM_RealResponse`
Вызывает `runAgentOnce` напрямую с реальным LLM и сохраняет ответы.

**Что тестирует:**
- Простые вопросы (приветствие)
- Вопросы о создании магазина
- Вопросы о товарах

**Что сохраняется:**
- Реальный промпт пользователя
- **Реальный ответ от LLM** (не мок!)
- Provider и модель, которые использовались
- Время выполнения
- Прошел ли тест

### `TestAgentEndpoint_RealResponse`
Вызывает API endpoint `/ai/agent` и сохраняет результаты.

**Что тестирует:**
- Работа через HTTP API
- Полный стек (API → Agent → LLM)

## Запуск тестов

```bash
# Все тесты с реальным LLM
encore test ./ai -v -run TestAgentWithLLM
encore test ./ai -v -run TestAgentEndpoint

# Конкретный тест
encore test ./ai -v -run TestAgentWithLLM_RealResponse/SimpleGreeting
```

## Результаты

Результаты сохраняются в `ai/testdata/llm_results/` с префиксом `TestAgentWithLLM_` или `TestAgentEndpoint_`.

**Пример сохраненного результата:**

```json
{
  "test_name": "TestAgentWithLLM_SimpleGreeting",
  "timestamp": "2026-02-19T15:00:00Z",
  "prompt": "Привет! Как дела?",
  "expected": "привет",
  "actual": "Привет! Я помощник для управления магазином. Чем могу помочь?",
  "passed": true,
  "provider": "gemini",
  "model": "gemini-2.5-flash",
  "duration": "1.2s",
  "metadata": {
    "shop_id": "",
    "description": "Simple greeting test",
    "test_type": "agent_llm"
  }
}
```

## Важно

- Эти тесты требуют настроенные API ключи (GoogleAPIKey, OpenAIAPIKey и т.д.)
- Если ключи не настроены, тесты пропускаются (`t.Skip`)
- Тесты делают реальные запросы к LLM API (могут стоить денег)
- Результаты сохраняются для анализа поведения LLM

## Анализ результатов

```bash
# Просмотреть все ответы LLM
cat ai/testdata/llm_results/TestAgentWithLLM_*.json | jq -r '.actual'

# Найти неудачные тесты
grep -l '"passed": false' ai/testdata/llm_results/TestAgentWithLLM_*.json

# Статистика по времени выполнения
cat ai/testdata/llm_results/TestAgentWithLLM_*.json | jq -r '.duration'
```
