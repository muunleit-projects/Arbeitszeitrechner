package main

import (
	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"
)

// styles bündelt alle Stile der Oberfläche. Sie hängen davon ab, ob das
// Terminal einen hellen oder dunklen Hintergrund hat.
type styles struct {
	title, subtitle, prompt, errorBox, help, key, dim lipgloss.Style
	tableBorder, tableHeader, tableCell, erreicht     lipgloss.Style
	input                                             textinput.Styles
}

func newStyles(isDark bool) styles {
	ld := lipgloss.LightDark(isDark)

	var (
		akzent   = ld(lipgloss.Color("#6D28D9"), lipgloss.Color("#8B5CF6"))
		rahmen   = ld(lipgloss.Color("#4F46E5"), lipgloss.Color("#6366F1"))
		text     = ld(lipgloss.Color("#0F172A"), lipgloss.Color("#F8FAFC"))
		gedimmt  = ld(lipgloss.Color("#64748B"), lipgloss.Color("#94A3B8"))
		fehler   = ld(lipgloss.Color("#DC2626"), lipgloss.Color("#F87171"))
		erfolg   = ld(lipgloss.Color("#047857"), lipgloss.Color("#34D399"))
		titelBg  = lipgloss.Color("#7C3AED")
		titelTxt = lipgloss.Color("#F8FAFC")
	)

	s := styles{
		title:       lipgloss.NewStyle().Bold(true).Foreground(titelTxt).Background(titelBg).Padding(0, 2).MarginBottom(1),
		subtitle:    lipgloss.NewStyle().Foreground(akzent).Italic(true),
		prompt:      lipgloss.NewStyle().Foreground(text).Bold(true),
		errorBox:    lipgloss.NewStyle().Foreground(fehler).Bold(true).Padding(0, 1).Border(lipgloss.RoundedBorder()).BorderForeground(fehler),
		help:        lipgloss.NewStyle().Foreground(gedimmt).Italic(true),
		key:         lipgloss.NewStyle().Foreground(erfolg).Bold(true),
		dim:         lipgloss.NewStyle().Foreground(gedimmt),
		tableBorder: lipgloss.NewStyle().Foreground(rahmen),
		tableHeader: lipgloss.NewStyle().Foreground(akzent).Bold(true).Padding(0, 1),
		tableCell:   lipgloss.NewStyle().Foreground(text).Padding(0, 1),
		erreicht:    lipgloss.NewStyle().Foreground(erfolg).Bold(true).Padding(0, 1),
	}

	s.input = textinput.DefaultStyles(isDark)
	s.input.Focused.Prompt = lipgloss.NewStyle().Foreground(akzent).Bold(true)
	s.input.Focused.Text = lipgloss.NewStyle().Foreground(text)
	s.input.Focused.Placeholder = lipgloss.NewStyle().Foreground(gedimmt)

	return s
}
