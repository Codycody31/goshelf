// Package tui implements the terminal UI for browsing pkg.go.dev.
package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/codycody31/goshelf/pkgsite"
)

type focusArea int

const (
	focusSearch focusArea = iota
	focusResults
	focusDetail
)

type tabID int

const (
	tabOverview tabID = iota
	tabSymbols
	tabVersions
	tabImports
	tabImportedBy
	tabVulns
	tabCount
)

var tabNames = [tabCount]string{"Overview", "Symbols", "Versions", "Imports", "Imported By", "Vulns"}

type loadState int

const (
	stateIdle loadState = iota
	stateLoading
	stateLoaded
	stateFailed
)

// pkgData caches everything fetched for one package path.
type pkgData struct {
	modulePath string // known from the search result before the package loads

	pkg      *pkgsite.Package
	pkgState loadState
	pkgErr   string
	mod      *pkgsite.Module
	modAsked bool

	versions      []pkgsite.ModuleVersion
	versionsTotal int
	versionsState loadState
	versionsErr   string

	symbols      []pkgsite.Symbol
	symbolsTotal int
	symbolsState loadState
	symbolsErr   string

	importedBy      []string
	importedByTotal int
	importedByState loadState
	importedByErr   string

	vulns      []pkgsite.Vulnerability
	vulnsTotal int
	vulnsState loadState
	vulnsErr   string
}

// Model is the Bubble Tea model for the whole application.
type Model struct {
	client *pkgsite.Client

	width, height int
	ready         bool

	input textinput.Model
	spin  spinner.Model
	vp    viewport.Model

	focus focusArea
	tab   tabID

	query     string
	searching bool
	searched  bool // at least one search completed
	results   []pkgsite.SearchResult
	total     int
	sel       int
	offset    int

	current string
	data    map[string]*pkgData

	selSeq   int
	errMsg   string
	showHelp bool

	leftW, rightW, paneH, footerH int
}

// New constructs the initial model.
func New(client *pkgsite.Client) Model {
	ti := textinput.New()
	ti.Placeholder = "search packages…"
	ti.Prompt = sPrompt.Render("⌕ ")
	ti.CharLimit = 120
	ti.Focus()

	sp := spinner.New(spinner.WithSpinner(spinner.MiniDot), spinner.WithStyle(sSpinner))

	return Model{
		client:  client,
		input:   ti,
		spin:    sp,
		vp:      viewport.New(0, 0),
		focus:   focusSearch,
		tab:     tabOverview,
		data:    map[string]*pkgData{},
		footerH: 1,
	}
}

// WithQuery pre-fills the search box and runs the query on startup.
func (m Model) WithQuery(q string) Model {
	q = strings.TrimSpace(q)
	if q == "" {
		return m
	}
	m.input.SetValue(q)
	m.input.CursorEnd()
	m.query = q
	m.searching = true
	return m
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{textinput.Blink, m.spin.Tick}
	if m.searching {
		cmds = append(cmds, searchCmd(m.client, m.query))
	}
	return tea.Batch(cmds...)
}

func (m *Model) cur() *pkgData {
	if m.current == "" {
		return nil
	}
	return m.data[m.current]
}

func (m *Model) ensure(path string) *pkgData {
	d, ok := m.data[path]
	if !ok {
		d = &pkgData{}
		m.data[path] = d
	}
	return d
}

func (m *Model) busy() bool {
	if m.searching {
		return true
	}
	if d := m.cur(); d != nil {
		if d.pkgState == stateLoading || d.versionsState == stateLoading ||
			d.symbolsState == stateLoading || d.importedByState == stateLoading ||
			d.vulnsState == stateLoading {
			return true
		}
	}
	return false
}

// loadFor returns the commands needed so that tab t of path has data.
func (m *Model) loadFor(path string, t tabID) []tea.Cmd {
	d := m.ensure(path)
	var cmds []tea.Cmd

	// Overview and Imports both come from the package endpoint.
	if d.pkgState == stateIdle || (d.pkgState == stateFailed && t == tabOverview) {
		d.pkgState = stateLoading
		d.pkgErr = ""
		cmds = append(cmds, packageCmd(m.client, path))
	}

	switch t {
	case tabVersions:
		if d.versionsState == stateIdle && d.modulePath != "" {
			d.versionsState = stateLoading
			cmds = append(cmds, versionsCmd(m.client, path, d.modulePath))
		}
	case tabSymbols:
		if d.symbolsState == stateIdle {
			d.symbolsState = stateLoading
			cmds = append(cmds, symbolsCmd(m.client, path))
		}
	case tabImportedBy:
		if d.importedByState == stateIdle {
			d.importedByState = stateLoading
			cmds = append(cmds, importedByCmd(m.client, path))
		}
	case tabVulns:
		if d.vulnsState == stateIdle {
			d.vulnsState = stateLoading
			cmds = append(cmds, vulnsCmd(m.client, path))
		}
	}
	return cmds
}

func (m *Model) selectResult(idx int) []tea.Cmd {
	if idx < 0 || idx >= len(m.results) {
		return nil
	}
	r := m.results[idx]
	m.current = r.PackagePath
	d := m.ensure(r.PackagePath)
	if d.modulePath == "" {
		d.modulePath = r.ModulePath
	}
	cmds := m.loadFor(r.PackagePath, tabOverview)
	if m.tab != tabOverview {
		cmds = append(cmds, m.loadFor(r.PackagePath, m.tab)...)
	}
	m.vp.GotoTop()
	m.refreshViewport()
	return cmds
}

func (m *Model) setTab(t tabID) []tea.Cmd {
	if t < 0 {
		t = tabCount - 1
	}
	if t >= tabCount {
		t = 0
	}
	m.tab = t
	var cmds []tea.Cmd
	if m.current != "" {
		cmds = m.loadFor(m.current, t)
	}
	m.vp.GotoTop()
	m.refreshViewport()
	return cmds
}

// moveSel moves the result selection by delta and schedules a debounced load.
func (m *Model) moveSel(delta int) tea.Cmd {
	if len(m.results) == 0 {
		return nil
	}
	m.sel = clamp(m.sel+delta, 0, len(m.results)-1)
	m.clampOffset()
	m.selSeq++
	return previewCmd(m.selSeq)
}

func (m *Model) clampOffset() {
	vis := m.visibleResults()
	if vis <= 0 {
		vis = 1
	}
	if m.sel < m.offset {
		m.offset = m.sel
	}
	if m.sel >= m.offset+vis {
		m.offset = m.sel - vis + 1
	}
}

func (m *Model) visibleResults() int {
	innerH := m.paneH - 2 // border
	rows := innerH - 3    // input, rule, count line
	return rows / 2       // two lines per entry
}

func (m *Model) recalcLayout() {
	if m.width <= 0 || m.height <= 0 {
		return
	}
	if m.showHelp {
		m.footerH = 8
	} else {
		m.footerH = 1
	}
	m.paneH = maxInt(m.height-1-m.footerH, 5)

	lw := m.width / 3
	lw = clamp(lw, 26, 44)
	if lw > m.width-30 { // very narrow terminals
		lw = maxInt(m.width/2, 20)
	}
	m.leftW = lw
	m.rightW = maxInt(m.width-lw, 20)

	m.input.Width = maxInt(m.leftW-4-4, 10)

	m.vp.Width = maxInt(m.rightW-4, 10)
	m.vp.Height = maxInt(m.paneH-2-3, 3)
	m.clampOffset()
	m.refreshViewport()
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.ready = true
		m.recalcLayout()
		return m, nil

	case tea.KeyMsg:
		// Rapid input (e.g. pasted keys) arrives as one batched multi-rune
		// message; outside the search input, replay it one key at a time so
		// bindings still match.
		if msg.Type == tea.KeyRunes && len(msg.Runes) > 1 && m.focus != focusSearch {
			cur := m
			var cmds []tea.Cmd
			for _, r := range msg.Runes {
				next, cmd := cur.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
				cur = next.(Model)
				cmds = append(cmds, cmd)
			}
			return cur, tea.Batch(cmds...)
		}
		return m.handleKey(msg)

	case tea.MouseMsg:
		var cmd tea.Cmd
		m.vp, cmd = m.vp.Update(msg)
		return m, cmd

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		if m.busy() {
			m.refreshViewport() // animate in-pane loading indicators
		}
		return m, cmd

	case previewTickMsg:
		if msg.seq == m.selSeq && m.focus == focusResults {
			return m, tea.Batch(m.selectResult(m.sel)...)
		}
		return m, nil

	case searchDoneMsg:
		if msg.query != m.query {
			return m, nil // stale
		}
		m.searching = false
		if msg.err != nil {
			return m, m.fail("search failed: " + msg.err.Error())
		}
		m.searched = true
		m.results = msg.page.Items
		m.total = msg.page.Total
		m.sel, m.offset = 0, 0
		if len(m.results) == 0 {
			m.current = ""
			m.refreshViewport()
			return m, nil
		}
		m.focus = focusResults
		m.input.Blur()
		return m, tea.Batch(m.selectResult(0)...)

	case packageMsg:
		d := m.ensure(msg.path)
		var cmds []tea.Cmd
		if msg.err != nil {
			d.pkgState = stateFailed
			d.pkgErr = msg.err.Error()
		} else {
			pkg := msg.pkg
			d.pkgState = stateLoaded
			d.pkg = &pkg
			if pkg.ModulePath != "" {
				d.modulePath = pkg.ModulePath
			}
			if !d.modAsked && d.modulePath != "" && !pkg.IsStandardLibrary {
				d.modAsked = true
				cmds = append(cmds, moduleCmd(m.client, msg.path, d.modulePath))
			}
		}
		if msg.path == m.current {
			m.refreshViewport()
		}
		return m, tea.Batch(cmds...)

	case moduleMsg:
		if msg.err == nil {
			mod := msg.mod
			m.ensure(msg.pkgPath).mod = &mod
			if msg.pkgPath == m.current {
				m.refreshViewport()
			}
		}
		return m, nil

	case versionsMsg:
		d := m.ensure(msg.pkgPath)
		if msg.err != nil {
			d.versionsState, d.versionsErr = stateFailed, msg.err.Error()
		} else {
			d.versionsState = stateLoaded
			d.versions, d.versionsTotal = msg.versions, msg.total
		}
		if msg.pkgPath == m.current {
			m.refreshViewport()
		}
		return m, nil

	case symbolsMsg:
		d := m.ensure(msg.pkgPath)
		if msg.err != nil {
			d.symbolsState, d.symbolsErr = stateFailed, msg.err.Error()
		} else {
			d.symbolsState = stateLoaded
			d.symbols, d.symbolsTotal = msg.symbols, msg.total
		}
		if msg.pkgPath == m.current {
			m.refreshViewport()
		}
		return m, nil

	case importedByMsg:
		d := m.ensure(msg.pkgPath)
		if msg.err != nil {
			d.importedByState, d.importedByErr = stateFailed, msg.err.Error()
		} else {
			d.importedByState = stateLoaded
			d.importedBy, d.importedByTotal = msg.paths, msg.total
		}
		if msg.pkgPath == m.current {
			m.refreshViewport()
		}
		return m, nil

	case vulnsMsg:
		d := m.ensure(msg.pkgPath)
		if msg.err != nil {
			d.vulnsState, d.vulnsErr = stateFailed, msg.err.Error()
		} else {
			d.vulnsState = stateLoaded
			d.vulns, d.vulnsTotal = msg.vulns, msg.total
		}
		if msg.pkgPath == m.current {
			m.refreshViewport()
		}
		return m, nil

	case openedMsg:
		if msg.err != nil {
			return m, m.fail("could not open browser: " + msg.err.Error())
		}
		return m, nil

	case clearErrMsg:
		m.errMsg = ""
		return m, nil
	}

	return m, nil
}

func (m *Model) fail(s string) tea.Cmd {
	m.errMsg = s
	return clearErrCmd()
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Always allow ctrl+c.
	if msg.String() == "ctrl+c" {
		return m, tea.Quit
	}

	if m.focus == focusSearch {
		switch {
		case key.Matches(msg, keys.Confirm):
			q := strings.TrimSpace(m.input.Value())
			if q == "" {
				return m, nil
			}
			m.query = q
			m.searching = true
			return m, tea.Batch(searchCmd(m.client, q), m.spin.Tick)
		case key.Matches(msg, keys.Back), key.Matches(msg, keys.FocusNext):
			if len(m.results) > 0 {
				m.focus = focusResults
				m.input.Blur()
			}
			return m, nil
		case msg.String() == "down":
			if len(m.results) > 0 {
				m.focus = focusResults
				m.input.Blur()
			}
			return m, nil
		default:
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, cmd
		}
	}

	switch {
	case key.Matches(msg, keys.Quit):
		return m, tea.Quit
	case key.Matches(msg, keys.Search):
		m.focus = focusSearch
		m.input.Focus()
		m.input.CursorEnd()
		return m, textinput.Blink
	case key.Matches(msg, keys.Help):
		m.showHelp = !m.showHelp
		m.recalcLayout()
		return m, nil
	case key.Matches(msg, keys.Open):
		if m.current != "" {
			return m, openBrowserCmd(m.current)
		}
		return m, nil
	case key.Matches(msg, keys.Refresh):
		return m, m.refreshTab()
	}

	if s := msg.String(); len(s) == 1 && s[0] >= '1' && s[0] <= '6' {
		return m, tea.Batch(m.setTab(tabID(s[0] - '1'))...)
	}

	switch m.focus {
	case focusResults:
		switch {
		case key.Matches(msg, keys.Up):
			return m, m.moveSel(-1)
		case key.Matches(msg, keys.Down):
			return m, m.moveSel(1)
		case key.Matches(msg, keys.Top):
			return m, m.moveSel(-len(m.results))
		case key.Matches(msg, keys.Bottom):
			return m, m.moveSel(len(m.results))
		case msg.String() == "[":
			return m, tea.Batch(m.setTab(m.tab - 1)...)
		case msg.String() == "]":
			return m, tea.Batch(m.setTab(m.tab + 1)...)
		case key.Matches(msg, keys.Confirm), msg.String() == "l", msg.String() == "right",
			key.Matches(msg, keys.FocusNext):
			cmds := m.selectResult(m.sel)
			m.focus = focusDetail
			return m, tea.Batch(cmds...)
		case key.Matches(msg, keys.Back):
			m.focus = focusSearch
			m.input.Focus()
			return m, textinput.Blink
		}

	case focusDetail:
		switch {
		case key.Matches(msg, keys.PrevTab):
			return m, tea.Batch(m.setTab(m.tab - 1)...)
		case key.Matches(msg, keys.NextTab):
			return m, tea.Batch(m.setTab(m.tab + 1)...)
		case key.Matches(msg, keys.Back):
			m.focus = focusResults
			return m, nil
		case key.Matches(msg, keys.Top):
			m.vp.GotoTop()
			return m, nil
		case key.Matches(msg, keys.Bottom):
			m.vp.GotoBottom()
			return m, nil
		default:
			var cmd tea.Cmd
			m.vp, cmd = m.vp.Update(msg)
			return m, cmd
		}
	}
	return m, nil
}

// refreshTab clears the cache for the active tab and refetches it.
func (m *Model) refreshTab() tea.Cmd {
	d := m.cur()
	if d == nil {
		return nil
	}
	switch m.tab {
	case tabOverview, tabImports:
		d.pkgState = stateIdle
	case tabVersions:
		d.versionsState = stateIdle
	case tabSymbols:
		d.symbolsState = stateIdle
	case tabImportedBy:
		d.importedByState = stateIdle
	case tabVulns:
		d.vulnsState = stateIdle
	}
	return tea.Batch(m.loadFor(m.current, m.tab)...)
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
