// Command goshelf opens an interactive pkg.go.dev browser.
package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/codycody31/goshelf/pkgsite"
	"github.com/codycody31/goshelf/tui"
)

func main() {
	m := tui.New(pkgsite.New())
	if len(os.Args) > 1 {
		m = m.WithQuery(strings.Join(os.Args[1:], " "))
	}

	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "goshelf:", err)
		os.Exit(1)
	}
}
