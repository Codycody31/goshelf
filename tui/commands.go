package tui

import (
	"context"
	"os/exec"
	"runtime"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/codycody31/goshelf/pkgsite"
)

const (
	searchLimit     = 50
	versionsLimit   = 100
	symbolsLimit    = 300
	importedByLimit = 100
	vulnsLimit      = 50

	requestTimeout  = 20 * time.Second
	previewDebounce = 180 * time.Millisecond
)

// Messages delivered by async commands. Each carries the package (or module)
// path it belongs to so stale responses can be discarded.
type (
	searchDoneMsg struct {
		query string
		page  pkgsite.SearchPage
		err   error
	}
	packageMsg struct {
		path string
		pkg  pkgsite.Package
		err  error
	}
	moduleMsg struct {
		pkgPath string
		mod     pkgsite.Module
		err     error
	}
	versionsMsg struct {
		pkgPath  string
		versions []pkgsite.ModuleVersion
		total    int
		err      error
	}
	symbolsMsg struct {
		pkgPath string
		symbols []pkgsite.Symbol
		total   int
		err     error
	}
	importedByMsg struct {
		pkgPath string
		paths   []string
		total   int
		err     error
	}
	vulnsMsg struct {
		pkgPath string
		vulns   []pkgsite.Vulnerability
		total   int
		err     error
	}
	previewTickMsg struct{ seq int }
	openedMsg      struct{ err error }
	clearErrMsg    struct{}
)

func withTimeout() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), requestTimeout)
}

func searchCmd(c *pkgsite.Client, query string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := withTimeout()
		defer cancel()
		page, err := c.Search(ctx, query, searchLimit)
		return searchDoneMsg{query: query, page: page, err: err}
	}
}

func packageCmd(c *pkgsite.Client, path string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := withTimeout()
		defer cancel()
		pkg, err := c.GetPackage(ctx, path)
		return packageMsg{path: path, pkg: pkg, err: err}
	}
}

func moduleCmd(c *pkgsite.Client, pkgPath, modulePath string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := withTimeout()
		defer cancel()
		mod, err := c.GetModule(ctx, modulePath)
		return moduleMsg{pkgPath: pkgPath, mod: mod, err: err}
	}
}

func versionsCmd(c *pkgsite.Client, pkgPath, modulePath string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := withTimeout()
		defer cancel()
		vs, total, err := c.Versions(ctx, modulePath, versionsLimit)
		return versionsMsg{pkgPath: pkgPath, versions: vs, total: total, err: err}
	}
}

func symbolsCmd(c *pkgsite.Client, pkgPath string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := withTimeout()
		defer cancel()
		syms, total, err := c.Symbols(ctx, pkgPath, symbolsLimit)
		return symbolsMsg{pkgPath: pkgPath, symbols: syms, total: total, err: err}
	}
}

func importedByCmd(c *pkgsite.Client, pkgPath string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := withTimeout()
		defer cancel()
		paths, total, err := c.ImportedBy(ctx, pkgPath, importedByLimit)
		return importedByMsg{pkgPath: pkgPath, paths: paths, total: total, err: err}
	}
}

func vulnsCmd(c *pkgsite.Client, pkgPath string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := withTimeout()
		defer cancel()
		vulns, total, err := c.Vulns(ctx, pkgPath, vulnsLimit)
		return vulnsMsg{pkgPath: pkgPath, vulns: vulns, total: total, err: err}
	}
}

func previewCmd(seq int) tea.Cmd {
	return tea.Tick(previewDebounce, func(time.Time) tea.Msg {
		return previewTickMsg{seq: seq}
	})
}

func clearErrCmd() tea.Cmd {
	return tea.Tick(4*time.Second, func(time.Time) tea.Msg { return clearErrMsg{} })
}

// openBrowserCmd opens the package page on pkg.go.dev.
func openBrowserCmd(pkgPath string) tea.Cmd {
	return func() tea.Msg {
		u := "https://pkg.go.dev/" + pkgPath
		var cmd *exec.Cmd
		switch runtime.GOOS {
		case "darwin":
			cmd = exec.Command("open", u)
		case "windows":
			cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
		default:
			cmd = exec.Command("xdg-open", u)
		}
		return openedMsg{err: cmd.Start()}
	}
}
