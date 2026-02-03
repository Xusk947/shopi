package themes

import (
	"encore.app/themes/models"
)

var DefaultColors = models.ColorScheme{
	Primary:     "hsl(222.2 47.4% 11.2%)",
	Secondary:   "hsl(210 40% 96.1%)",
	Accent:      "hsl(210 40% 96.1%)",
	Background:  "hsl(0 0% 100%)",
	Foreground:  "hsl(222.2 84% 4.9%)",
	Muted:       "hsl(210 40% 96.1%)",
	MutedFg:     "hsl(215.4 16.3% 46.9%)",
	Card:        "hsl(0 0% 100%)",
	CardFg:      "hsl(222.2 84% 4.9%)",
	Popover:     "hsl(0 0% 100%)",
	PopoverFg:   "hsl(222.2 84% 4.9%)",
	Border:      "hsl(214.3 31.8% 91.4%)",
	Input:       "hsl(214.3 31.8% 91.4%)",
	Ring:        "hsl(222.2 84% 4.9%)",
	Destructive: "hsl(0 84.2% 60.2%)",
	Success:     "hsl(142.1 76.2% 36.3%)",
	Warning:     "hsl(38 92% 50%)",
	Info:        "hsl(199 89% 48%)",
	Custom:      make(map[string]string),
}

var DefaultTypography = models.Typography{
	FontFamily:     "Inter, system-ui, sans-serif",
	FontFamilyMono: "JetBrains Mono, monospace",
	FontSizeBase:   "16px",
	FontSizes: map[string]string{
		"xs":   "0.75rem",
		"sm":   "0.875rem",
		"base": "1rem",
		"lg":   "1.125rem",
		"xl":   "1.25rem",
		"2xl":  "1.5rem",
		"3xl":  "1.875rem",
		"4xl":  "2.25rem",
	},
	FontWeights: map[string]string{
		"light":     "300",
		"normal":    "400",
		"medium":    "500",
		"semibold":  "600",
		"bold":      "700",
		"extrabold": "800",
	},
	LineHeights: map[string]string{
		"tight":   "1.25",
		"normal":  "1.5",
		"relaxed": "1.75",
		"loose":   "2",
	},
}

var DefaultSpacing = models.Spacing{
	Base: "4px",
	Scale: map[string]string{
		"0":  "0",
		"1":  "0.25rem",
		"2":  "0.5rem",
		"3":  "0.75rem",
		"4":  "1rem",
		"5":  "1.25rem",
		"6":  "1.5rem",
		"8":  "2rem",
		"10": "2.5rem",
		"12": "3rem",
		"16": "4rem",
	},
}

var DefaultBorders = models.Borders{
	Radius: map[string]string{
		"none": "0",
		"sm":   "0.125rem",
		"md":   "0.375rem",
		"lg":   "0.5rem",
		"xl":   "0.75rem",
		"2xl":  "1rem",
		"full": "9999px",
	},
	Width: map[string]string{
		"0": "0",
		"1": "1px",
		"2": "2px",
		"4": "4px",
		"8": "8px",
	},
}

var DefaultShadows = models.Shadows{
	Small:  "0 1px 2px 0 rgb(0 0 0 / 0.05)",
	Medium: "0 4px 6px -1px rgb(0 0 0 / 0.1)",
	Large:  "0 10px 15px -3px rgb(0 0 0 / 0.1)",
	XLarge: "0 20px 25px -5px rgb(0 0 0 / 0.1)",
	Inner:  "inset 0 2px 4px 0 rgb(0 0 0 / 0.05)",
}
