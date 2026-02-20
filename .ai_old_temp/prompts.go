package ai

import "encore.app/ai/internal/prompts"

// User-facing messages (Russian)
const (
	// DefaultImagePrompt is shown when user sends images without text message.
	DefaultImagePrompt = "Что на этих изображениях? Опиши и при необходимости предложи, как их использовать в магазине."

	// ErrorAuthRequired is shown when user tries to use tools without authentication.
	ErrorAuthRequired = "Войдите в аккаунт, чтобы создавать товары через чат."

	// ErrorUserNotFound is shown when user cannot be determined.
	ErrorUserNotFound = "Не удалось определить пользователя. Попробуйте выйти и войти снова."
)

// Agent error messages
const (
	// AgentParserError is shown when agent fails to parse tool calls.
	AgentParserError = "ERROR: Invalid tool call format. You MUST use:\n" +
		"Action: <tool_name>\n" +
		"Action Input: <valid JSON>\n\n" +
		"DO NOT use Python syntax like create_product(name='...') or print() statements.\n" +
		"Example:\n" +
		"Action: create_product\n" +
		"Action Input: {\"title\":\"Product Name\",\"description\":\"Description\",\"price\":99.99}"
)

// AgentFormatInstructions reinforce the exact tool-call format so Gemini (and other LLMs) do not output Python/code.
const AgentFormatInstructions = `Use the following format:

Question: the input question you must answer
Thought: you should always think about what to do
Action: the action to take, should be one of [ {{.tool_names}} ]
Action Input: a single line of valid JSON only (e.g. {"title":"Product","description":"...","price":99.99} for create_product). No code, no print(), no other text.
Observation: the result of the action
... (this Thought/Action/Action Input/Observation can repeat N times)
Thought: I now know the final answer
Final Answer: the final answer to the original input question

You MUST use exactly "Action:" and "Action Input:" as above. Action Input must be raw JSON only.`

// Re-export prompts from internal/prompts for convenience
var (
	SystemPromptBase            = prompts.SystemPromptBase
	SystemPromptRAGIntro        = prompts.SystemPromptRAGIntro
	ToolCallingInstructions      = prompts.ToolCallingInstructions
	SystemPromptFooter          = prompts.SystemPromptFooter
	TextFormattingInstruction    = prompts.TextFormattingInstruction
	PageContextProductHeader     = prompts.PageContextProductHeader
	PaletteSuggestionPrompt     = prompts.PaletteSuggestionPrompt
	PaletteSuggestionStyle       = prompts.PaletteSuggestionStyle
	PaletteSuggestionCurrent    = prompts.PaletteSuggestionCurrent
	PaletteSuggestionFormat     = prompts.PaletteSuggestionFormat
	MediaIDsInstruction         = prompts.MediaIDsInstruction
)
