package prompts

// PaletteSuggestionPrompt is the base prompt for color palette suggestions.
const PaletteSuggestionPrompt = "Suggest exactly 5 color hex codes (e.g. #111111, #ffffff) for a storefront theme. "

// PaletteSuggestionStyle adds style description to palette prompt.
const PaletteSuggestionStyle = "Style: %s. "

// PaletteSuggestionCurrent adds current colors to palette prompt.
const PaletteSuggestionCurrent = "Current colors: %s. Suggest complementary or improved palette. "

// PaletteSuggestionFormat specifies the expected output format.
const PaletteSuggestionFormat = "Reply with only a JSON array of 5 strings, e.g. [\"#hex1\", \"#hex2\", \"#hex3\", \"#hex4\", \"#hex5\"]."
