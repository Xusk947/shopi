# LLM Test Results

This directory contains saved test results from LLM interactions.

## File Format

All test results from a single test execution are saved in one JSON file with timestamp in the filename:
`test_results_YYYYMMDD_HHMMSS.json`

The file structure:

```json
{
  "started": "2026-02-19T15:13:43Z",
  "completed": "2026-02-19T15:15:30Z",
  "results": [
    {
      "test_name": "TestToolCall_JSONInputFormat_create_product",
      "timestamp": "2026-02-19T15:13:45Z",
      "prompt": "{\"title\": \"Test Product\"}",
      "expected": "Tool should return success",
      "actual": "Product 'Test Product' created successfully with ID=...",
      "passed": true,
      "error": "",
      "provider": "gemini",
      "model": "gemini-2.5-flash",
      "duration": "100ms",
      "metadata": {
        "tool_name": "create_product",
        "shop_id": "test-shop"
      }
    },
    {
      "test_name": "TestAgentWithLLM_SimpleGreeting",
      "timestamp": "2026-02-19T15:14:10Z",
      ...
    }
  ]
}
```

## Fields

- **started**: When the test run started
- **completed**: When the test run completed
- **results**: Array of all test results from this run

Each result in the array contains:
- **test_name**: Name of the test case
- **timestamp**: When this specific test was run
- **prompt**: Input prompt/query sent to LLM
- **expected**: What we expected the LLM to return (optional)
- **actual**: What the LLM actually returned
- **passed**: Whether the test passed (true/false)
- **error**: Error message if test failed (optional)
- **provider**: LLM provider used (gemini, openai, kimi, or "auto")
- **model**: Specific model used (optional)
- **duration**: How long the test took
- **metadata**: Additional context (tool name, shop_id, etc.)

## Usage

Test results are automatically saved when using `test.SaveResult()` or `test.SaveToolResult()` from the `encore.app/ai/internal/test` package in tests.

To view results:
```bash
# List all test result files (sorted by time, newest first)
ls -t testdata/llm_results/test_results_*.json

# View the most recent test run
cat testdata/llm_results/test_results_20260219_151343.json | jq

# View all results from a specific test run
cat testdata/llm_results/test_results_20260219_151343.json | jq '.results[] | select(.test_name | contains("TestAgent"))'

# Count total results in a file
cat testdata/llm_results/test_results_20260219_151343.json | jq '.results | length'
```

## Purpose

These files help:
- Track LLM behavior over time
- Debug test failures
- Compare different LLM providers/models
- Build a dataset of LLM interactions
- Monitor LLM performance and consistency
