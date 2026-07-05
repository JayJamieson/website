package tui

import "charm.land/lipgloss/v2"

// Site palette: the amber accent from the website, adaptive to the terminal
// background (detected via tea.BackgroundColorMsg).
const (
	amberDark  = "#d99a4e" // accent on a dark background
	amberLight = "#b06a1a" // accent on a light background
)

// Styles is the editor's lipgloss theme. It is rebuilt whenever the detected
// background changes so colours stay legible in both light and dark terminals.
type Styles struct {
	Title       lipgloss.Style
	Meta        lipgloss.Style
	Label       lipgloss.Style
	LabelActive lipgloss.Style
	Status      lipgloss.Style
	ErrText     lipgloss.Style
	Confirm     lipgloss.Style
	Help        lipgloss.Style
}

func newStyles(isDark bool) Styles {
	ld := lipgloss.LightDark(isDark)
	accent := ld(lipgloss.Color(amberLight), lipgloss.Color(amberDark))
	muted := ld(lipgloss.Color("245"), lipgloss.Color("244"))
	danger := ld(lipgloss.Color("#a03030"), lipgloss.Color("#e06c6c"))

	return Styles{
		Title:       lipgloss.NewStyle().Foreground(accent).Bold(true),
		Meta:        lipgloss.NewStyle().Foreground(muted),
		Label:       lipgloss.NewStyle().Foreground(muted),
		LabelActive: lipgloss.NewStyle().Foreground(accent).Bold(true),
		Status:      lipgloss.NewStyle().Foreground(accent),
		ErrText:     lipgloss.NewStyle().Foreground(danger).Bold(true),
		Confirm:     lipgloss.NewStyle().Foreground(danger).Bold(true),
		Help:        lipgloss.NewStyle().Foreground(muted),
	}
}
