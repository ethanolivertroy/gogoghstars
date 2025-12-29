package styles

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/ethanolivertroy/gogoghstars/internal/storage"
)

// Enhanced color palette - more vibrant
var (
	Primary   = lipgloss.AdaptiveColor{Light: "#5A56E0", Dark: "#7D79F6"}
	Secondary = lipgloss.AdaptiveColor{Light: "#EE6FF8", Dark: "#FF6FFF"}
	Accent    = lipgloss.AdaptiveColor{Light: "#02BA84", Dark: "#04D99D"}
	Subtle    = lipgloss.AdaptiveColor{Light: "#9B9B9B", Dark: "#5C5C5C"}
	Error     = lipgloss.AdaptiveColor{Light: "#FF4672", Dark: "#FF4672"}
	Warning   = lipgloss.AdaptiveColor{Light: "#FF9500", Dark: "#FF9500"}
	Success   = lipgloss.AdaptiveColor{Light: "#02BA84", Dark: "#02BA84"}

	// Additional semantic colors
	InfoBlue    = lipgloss.Color("#00B7EB")
	SuccessGreen = lipgloss.Color("#02BA84")
	WarningAmber = lipgloss.Color("#FF9500")
	ErrorRed     = lipgloss.Color("#FF4672")

	// Gradient colors
	GradientStart = lipgloss.Color("#5A56E0")
	GradientMid   = lipgloss.Color("#7D79F6")
	GradientEnd   = lipgloss.Color("#EE6FF8")
)

// Language colors (matching GitHub's language colors)
var LanguageColors = map[string]string{
	"Go":         "#00ADD8",
	"Python":     "#3776AB",
	"JavaScript": "#F7DF1E",
	"TypeScript": "#3178C6",
	"Rust":       "#E86D39",
	"Ruby":       "#CC342D",
	"Java":       "#B07219",
	"C":          "#555555",
	"C++":        "#F34B7D",
	"C#":         "#178600",
	"PHP":        "#4F5D95",
	"Swift":      "#F05138",
	"Kotlin":     "#A97BFF",
	"Dart":       "#00B4AB",
	"Scala":      "#C22D40",
	"Shell":      "#89E051",
	"Vim script": "#199F4B",
	"HTML":       "#E34C26",
	"CSS":        "#563D7C",
	"SCSS":       "#C6538C",
	"Vue":        "#41B883",
	"Svelte":     "#FF3E00",
}

// Base styles
var (
	// AppStyle is the base app container style
	AppStyle = lipgloss.NewStyle().
			Padding(1, 2)

	// TitleStyle is for titles and headers
	TitleStyle = lipgloss.NewStyle().
			Foreground(Primary).
			Bold(true).
			MarginBottom(1)

	// SubtitleStyle is for subtitles
	SubtitleStyle = lipgloss.NewStyle().
			Foreground(Subtle).
			Italic(true)

	// SelectedStyle is for selected items
	SelectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("229")).
			Background(Primary).
			Padding(0, 1).
			Bold(true)

	// NormalStyle is for normal items
	NormalStyle = lipgloss.NewStyle().
			Padding(0, 1)

	// DimmedStyle is for less important text
	DimmedStyle = lipgloss.NewStyle().
			Foreground(Subtle)

	// ErrorStyle is for error messages
	ErrorStyle = lipgloss.NewStyle().
			Foreground(Error).
			Bold(true).
			Padding(0, 1)

	// SuccessStyle is for success messages
	SuccessStyle = lipgloss.NewStyle().
			Foreground(Success).
			Bold(true).
			Padding(0, 1)

	// WarningStyle is for warning messages
	WarningStyle = lipgloss.NewStyle().
			Foreground(Warning).
			Bold(true).
			Padding(0, 1)
)

// Component styles

var (
	// TagStyle is for tag badges
	TagStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("229")).
			Background(Secondary).
			Padding(0, 1).
			MarginRight(1)

	// LanguageStyle is for language badges
	LanguageStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("229")).
			Background(Accent).
			Padding(0, 1).
			MarginRight(1)

	// ReviewStatusToReviewStyle is for to-review status
	ReviewStatusToReviewStyle = lipgloss.NewStyle().
					Foreground(Warning).
					Bold(true)

	// ReviewStatusReviewedStyle is for reviewed status
	ReviewStatusReviewedStyle = lipgloss.NewStyle().
					Foreground(Success).
					Bold(true)

	// ReviewStatusNoneStyle is for no review status
	ReviewStatusNoneStyle = lipgloss.NewStyle().
				Foreground(Subtle)

	// BorderStyle is for borders
	BorderStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(Subtle).
			Padding(1, 2)

	// InputStyle is for text inputs
	InputStyle = lipgloss.NewStyle().
			Foreground(Primary).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(Primary).
			Padding(0, 1)

	// FocusedInputStyle is for focused text inputs
	FocusedInputStyle = lipgloss.NewStyle().
				Foreground(Primary).
				BorderStyle(lipgloss.ThickBorder()).
				BorderForeground(Primary).
				Padding(0, 1)

	// HelpStyle is for help text
	HelpStyle = lipgloss.NewStyle().
			Foreground(Subtle).
			Italic(true)

	// StatusBarStyle is for the status bar
	StatusBarStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("229")).
			Background(Subtle).
			Padding(0, 1)

	// ArchivedStyle is for archived repos
	ArchivedStyle = lipgloss.NewStyle().
			Foreground(Warning).
			Italic(true)

	// Card styles for repo display
	RepoCardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Subtle).
			Padding(1, 2).
			MarginBottom(1)

	RepoCardSelectedStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(Primary).
				Background(lipgloss.Color("#1A1A2E")).
				Padding(1, 2).
				MarginBottom(1)
)

// Helper functions

// RenderTag renders a tag badge
func RenderTag(tag string) string {
	return TagStyle.Render(tag)
}

// RenderLanguage renders a language badge (legacy - use RenderLanguageWithColor)
func RenderLanguage(lang string) string {
	if lang == "" {
		return ""
	}
	return LanguageStyle.Render(lang)
}

// RenderLanguageWithColor renders a language badge with language-specific color
func RenderLanguageWithColor(lang string) string {
	if lang == "" {
		return ""
	}

	color, ok := LanguageColors[lang]
	if !ok {
		color = "#04D99D" // Default accent color
	}

	style := lipgloss.NewStyle().
		Background(lipgloss.Color(color)).
		Foreground(lipgloss.Color("#FFFFFF")).
		Padding(0, 1).
		MarginRight(1)

	return style.Render(lang)
}

// RenderReviewStatus renders review status with appropriate styling
func RenderReviewStatus(icon string, status string) string {
	switch status {
	case "to-review":
		return ReviewStatusToReviewStyle.Render(icon)
	case "reviewed":
		return ReviewStatusReviewedStyle.Render(icon)
	default:
		return ReviewStatusNoneStyle.Render(icon)
	}
}

// RenderReviewStatusIcon renders review status with icons
func RenderReviewStatusIcon(status storage.ReviewStatus) string {
	switch status {
	case storage.ReviewStatusToReview:
		return WarningStyle.Render("⚠")
	case storage.ReviewStatusReviewed:
		return SuccessStyle.Render("✓")
	default:
		return lipgloss.NewStyle().Foreground(Subtle).Render("○")
	}
}

// RenderStarCount formats and renders star count with icon
func RenderStarCount(count int) string {
	formatted := FormatCount(count)
	style := lipgloss.NewStyle().
		Foreground(WarningAmber).
		Bold(true)
	return style.Render("⭐ " + formatted)
}

// FormatCount formats numbers for display (1.2k, 15.3k, etc.)
func FormatCount(n int) string {
	if n < 1000 {
		return fmt.Sprintf("%d", n)
	} else if n < 10000 {
		return fmt.Sprintf("%.1fk", float64(n)/1000.0)
	}
	return fmt.Sprintf("%.0fk", float64(n)/1000.0)
}

// TruncateString truncates a string to a maximum length
func TruncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

// WrapText wraps text to a maximum width
func WrapText(text string, width int) []string {
	if width <= 0 {
		return []string{text}
	}

	words := lipgloss.NewStyle().Width(width).Render(text)
	return []string{words}
}
