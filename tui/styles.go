package tui

import "github.com/charmbracelet/lipgloss"

// The palette uses Go cyan with light and dark variants.
var (
	cPrimary = lipgloss.AdaptiveColor{Light: "#007D9C", Dark: "#00ADD8"} // Go cyan
	cAccent  = lipgloss.AdaptiveColor{Light: "#CE3262", Dark: "#FF6B9D"} // Go fuchsia
	cText    = lipgloss.AdaptiveColor{Light: "#1A1A1A", Dark: "#DDDDDD"}
	cDim     = lipgloss.AdaptiveColor{Light: "#8A8A8A", Dark: "#626262"}
	cFaint   = lipgloss.AdaptiveColor{Light: "#B2B2B2", Dark: "#3A3A3A"}
	cOK      = lipgloss.AdaptiveColor{Light: "#0A7F3F", Dark: "#3AD07A"}
	cWarn    = lipgloss.AdaptiveColor{Light: "#B58900", Dark: "#E5C07B"}
	cErr     = lipgloss.AdaptiveColor{Light: "#C4283C", Dark: "#F45B69"}
)

var (
	// Chrome.
	sAppTitle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#04222B"}).
			Background(cPrimary).Padding(0, 1)
	sAppTag  = lipgloss.NewStyle().Foreground(cDim).Padding(0, 1)
	sFooter  = lipgloss.NewStyle().Foreground(cDim).Padding(0, 1)
	sFootKey = lipgloss.NewStyle().Foreground(cPrimary)
	sFootErr = lipgloss.NewStyle().Foreground(cErr).Bold(true).Padding(0, 1)

	// Panes.
	sPane = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(cFaint).
		Padding(0, 1)
	sPaneFocus = sPane.BorderForeground(cPrimary)

	// Search / results.
	sPrompt     = lipgloss.NewStyle().Foreground(cPrimary).Bold(true)
	sCount      = lipgloss.NewStyle().Foreground(cDim)
	sRule       = lipgloss.NewStyle().Foreground(cFaint)
	sResPath    = lipgloss.NewStyle().Foreground(cText)
	sResPathSel = lipgloss.NewStyle().Foreground(cPrimary).Bold(true)
	sResVer     = lipgloss.NewStyle().Foreground(cDim)
	sResSyn     = lipgloss.NewStyle().Foreground(cDim)
	sResCursor  = lipgloss.NewStyle().Foreground(cAccent).Bold(true)

	// Tabs.
	sTabActive = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#04222B"}).
			Background(cPrimary).Padding(0, 1)
	sTabIdle = lipgloss.NewStyle().Foreground(cDim).Padding(0, 1)

	// Detail content.
	sH1        = lipgloss.NewStyle().Bold(true).Foreground(cPrimary)
	sKey       = lipgloss.NewStyle().Foreground(cDim).Width(16)
	sVal       = lipgloss.NewStyle().Foreground(cText)
	sDimText   = lipgloss.NewStyle().Foreground(cDim)
	sMono      = lipgloss.NewStyle().Foreground(cText)
	sEmpty     = lipgloss.NewStyle().Foreground(cDim).Italic(true)
	sStatusPkg = lipgloss.NewStyle().Foreground(cPrimary).Bold(true)
	sStatusVer = lipgloss.NewStyle().Foreground(cDim)

	// Badges.
	sBadgeOK   = badge(cOK)
	sBadgeWarn = badge(cWarn)
	sBadgeErr  = badge(cErr)
	sBadgeInfo = badge(cPrimary)

	// Symbol kind chips.
	sKindFunc   = chip("#268BD2")
	sKindType   = chip("#6C71C4")
	sKindConst  = chip("#B58900")
	sKindVar    = chip("#2AA198")
	sKindMethod = chip("#D33682")
	sKindOther  = chip("#7F7F7F")

	sVuln     = lipgloss.NewStyle().Foreground(cErr).Bold(true)
	sVulnFix  = lipgloss.NewStyle().Foreground(cOK)
	sSpinner  = lipgloss.NewStyle().Foreground(cAccent)
	sHelpHead = lipgloss.NewStyle().Bold(true).Foreground(cPrimary)
)

func badge(c lipgloss.AdaptiveColor) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(c).Bold(true)
}

func chip(hex string) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(hex)).Bold(true)
}
