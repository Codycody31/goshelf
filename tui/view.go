package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/codycody31/goshelf/pkgsite"
)

// View implements tea.Model.
func (m Model) View() string {
	if !m.ready {
		return "starting…"
	}
	header := m.renderHeader()
	left := m.renderLeftPane()
	right := m.renderRightPane()
	row := lipgloss.JoinHorizontal(lipgloss.Top, left, right)
	footer := m.renderFooter()
	return lipgloss.JoinVertical(lipgloss.Left, header, row, footer)
}

func (m Model) renderHeader() string {
	left := sAppTitle.Render("goshelf") + sAppTag.Render("explore pkg.go.dev")
	right := sDimText.Render("v1beta API ")
	if m.busy() {
		right = m.spin.View() + " " + right
	}
	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		return ansi.Truncate(left, m.width, "…")
	}
	return left + strings.Repeat(" ", gap) + right
}

func (m Model) renderFooter() string {
	if m.errMsg != "" {
		return sFootErr.Render("✗ " + ansi.Truncate(m.errMsg, m.width-4, "…"))
	}
	if m.showHelp {
		return m.renderHelp()
	}
	var parts []string
	p := func(k, label string) {
		parts = append(parts, sFootKey.Render(k)+" "+label)
	}
	switch m.focus {
	case focusSearch:
		p("enter", "search")
		p("tab", "results")
		p("ctrl+c", "quit")
	case focusResults:
		p("↑↓", "move")
		p("enter", "open")
		p("[ ]", "tabs")
		p("/", "search")
		p("o", "browser")
		p("?", "help")
		p("q", "quit")
	case focusDetail:
		p("j k", "scroll")
		p("h l", "tabs")
		p("1-6", "jump")
		p("esc", "back")
		p("o", "browser")
		p("?", "help")
		p("q", "quit")
	}
	return sFooter.Render(ansi.Truncate(strings.Join(parts, sDimText.Render("  ·  ")), m.width-2, "…"))
}

func (m Model) renderHelp() string {
	row := func(a, b, c, d string) string {
		return "  " + sFootKey.Render(padRight(a, 9)) + padRight(b, 22) +
			sFootKey.Render(padRight(c, 9)) + d
	}
	lines := []string{
		" " + sHelpHead.Render("Keys"),
		row("/", "focus search", "enter", "search / open package"),
		row("↑↓ j k", "move / scroll", "tab", "next focus area"),
		row("h l [ ]", "switch tab", "1-6", "jump to tab"),
		row("g G", "top / bottom", "esc", "back"),
		row("o", "open on pkg.go.dev", "r", "refresh current tab"),
		row("q", "quit", "?", "close help"),
		"",
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderLeftPane() string {
	innerW := m.leftW - 4
	innerH := m.paneH - 2

	lines := []string{m.input.View(), sRule.Render(strings.Repeat("─", maxInt(innerW, 1)))}

	listRows := innerH - 3
	switch {
	case m.searching:
		lines = append(lines, "", sEmpty.Render("  searching…"))
	case !m.searched:
		lines = append(lines,
			"",
			sDimText.Render("  Type a query, press ")+sFootKey.Render("enter")+sDimText.Render("."),
			"",
			sDimText.Render("  try: yaml · router · cmp"),
		)
	case len(m.results) == 0:
		lines = append(lines, "", sEmpty.Render("  no results for “"+ansi.Truncate(m.query, maxInt(innerW-18, 4), "…")+"”"))
	default:
		vis := m.visibleResults()
		end := minInt(m.offset+vis, len(m.results))
		for i := m.offset; i < end; i++ {
			l1, l2 := m.renderResult(i, innerW)
			lines = append(lines, l1, l2)
		}
	}

	// Pad so the count line sits at the bottom.
	for len(lines) < listRows+2 {
		lines = append(lines, "")
	}
	lines = lines[:listRows+2]

	count := ""
	if m.searched && len(m.results) > 0 {
		count = sCount.Render(fmt.Sprintf("%d of %s results", len(m.results), commas(m.total)))
	}
	lines = append(lines, count)

	style := sPane
	if m.focus == focusSearch || m.focus == focusResults {
		style = sPaneFocus
	}
	return style.Width(m.leftW - 2).Height(innerH).Render(strings.Join(lines, "\n"))
}

func (m Model) renderResult(i, w int) (string, string) {
	r := m.results[i]
	selected := i == m.sel

	cursor := "  "
	pathStyle := sResPath
	if selected {
		cursor = sResCursor.Render("▌ ")
		pathStyle = sResPathSel
	}

	ver := r.Version
	if lipgloss.Width(ver) > w/3 {
		ver = ansi.Truncate(ver, maxInt(w/3, 4), "…")
	}
	avail := w - 2 - lipgloss.Width(ver) - 1
	path := ansi.Truncate(r.PackagePath, maxInt(avail, 4), "…")
	gap := w - 2 - lipgloss.Width(path) - lipgloss.Width(ver)
	line1 := cursor + pathStyle.Render(path) + strings.Repeat(" ", maxInt(gap, 1)) + sResVer.Render(ver)

	syn := r.Synopsis
	if syn == "" {
		syn = "(no synopsis)"
	}
	line2 := "  " + sResSyn.Render(ansi.Truncate(syn, maxInt(w-2, 4), "…"))
	return line1, line2
}

func (m Model) renderRightPane() string {
	innerW := m.rightW - 4
	innerH := m.paneH - 2

	tabs := m.renderTabs(innerW)
	status := m.renderStatus(innerW)

	body := m.vp.View()

	content := tabs + "\n\n" + body + "\n" + status

	style := sPane
	if m.focus == focusDetail {
		style = sPaneFocus
	}
	return style.Width(m.rightW - 2).Height(innerH).Render(content)
}

func (m Model) renderTabs(w int) string {
	d := m.cur()
	var parts []string
	for i := tabID(0); i < tabCount; i++ {
		label := tabNames[i]
		if i == tabVulns && d != nil && d.vulnsState == stateLoaded && len(d.vulns) > 0 {
			label = fmt.Sprintf("%s %d", label, len(d.vulns))
		}
		if i == m.tab {
			parts = append(parts, sTabActive.Render(label))
		} else {
			style := sTabIdle
			if i == tabVulns && d != nil && d.vulnsState == stateLoaded && len(d.vulns) > 0 {
				style = sTabIdle.Foreground(cErr)
			}
			parts = append(parts, style.Render(label))
		}
	}
	return ansi.Truncate(strings.Join(parts, ""), w, "…")
}

func (m Model) renderStatus(w int) string {
	if m.current == "" {
		return sDimText.Render("─ no package selected")
	}
	d := m.cur()
	s := sStatusPkg.Render(ansi.Truncate(m.current, maxInt(w-24, 8), "…"))
	if d != nil && d.pkg != nil {
		s += " " + sStatusVer.Render(d.pkg.Version)
		if d.pkg.IsLatest {
			s += " " + sBadgeOK.Render("latest")
		}
		if d.pkg.IsStandardLibrary {
			s += " " + sBadgeInfo.Render("std")
		}
		if d.vulnsState == stateLoaded && len(d.vulns) > 0 {
			s += " " + sBadgeErr.Render(fmt.Sprintf("⚠ %d", len(d.vulns)))
		}
	}
	return ansi.Truncate(s, w, "…")
}

func (m *Model) refreshViewport() {
	if !m.ready {
		return
	}
	m.vp.SetContent(m.renderTabContent())
}

func (m Model) renderTabContent() string {
	w := m.vp.Width
	h := m.vp.Height

	if m.current == "" {
		return m.renderWelcome(w, h)
	}
	d := m.cur()

	switch m.tab {
	case tabOverview:
		return m.renderOverview(d, w, h)
	case tabSymbols:
		return m.renderSymbols(d, w)
	case tabVersions:
		return m.renderVersions(d, w)
	case tabImports:
		return m.renderImports(d, w)
	case tabImportedBy:
		return m.renderImportedBy(d, w)
	case tabVulns:
		return m.renderVulns(d, w)
	}
	return ""
}

func (m Model) renderWelcome(w, h int) string {
	art := strings.Join([]string{
		sRule.Render("╭──────────────────────────╮"),
		sRule.Render("│") + sH1.Render("        pkg.go.dev        ") + sRule.Render("│"),
		sRule.Render("│") + sDimText.Render("    terminal  explorer    ") + sRule.Render("│"),
		sRule.Render("╰──────────────────────────╯"),
		"",
		sDimText.Render("search on the left · results appear here"),
	}, "\n")
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, art)
}

func (m Model) loadingView(w, h int, what string) string {
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center,
		m.spin.View()+" "+sDimText.Render("loading "+what+"…"))
}

func errView(err string) string {
	return sVuln.Render("✗ "+err) + "\n\n" + sDimText.Render("press ") + sFootKey.Render("r") + sDimText.Render(" to retry")
}

func (m Model) renderOverview(d *pkgData, w, h int) string {
	if d == nil || d.pkgState == stateLoading || d.pkgState == stateIdle {
		return m.loadingView(w, h, "package")
	}
	if d.pkgState == stateFailed {
		return errView(d.pkgErr)
	}
	p := d.pkg

	name := p.Name
	if name == "" {
		name = p.Path
	}
	var b strings.Builder
	b.WriteString(sH1.Render(name) + "\n")
	if p.Synopsis != "" {
		b.WriteString(sDimText.Width(w).Render(p.Synopsis) + "\n")
	}
	b.WriteString("\n")

	kv := func(k, v string) {
		if v == "" {
			return
		}
		b.WriteString(sKey.Render(k) + sVal.Render(ansi.Truncate(v, maxInt(w-16, 8), "…")) + "\n")
	}

	kv("package", p.Path)
	kv("module", p.ModulePath)

	ver := p.Version
	b.WriteString(sKey.Render("version") + sVal.Render(ver))
	if p.IsLatest {
		b.WriteString("  " + sBadgeOK.Render("latest"))
	}
	b.WriteString("\n")

	if p.GOOS != "" || p.GOARCH != "" {
		kv("platform", p.GOOS+"/"+p.GOARCH)
	}
	kv("stdlib", yesNo(p.IsStandardLibrary))
	kv("redistributable", yesNo(p.IsRedistributable))

	if len(p.Licenses) > 0 {
		var types []string
		for _, l := range p.Licenses {
			types = append(types, l.Types...)
		}
		kv("license", strings.Join(dedupe(types), ", "))
	}
	if d.mod != nil && d.mod.RepoURL != "" {
		kv("repository", d.mod.RepoURL)
	}
	kv("imports", fmt.Sprintf("%d packages", len(p.Imports)))

	b.WriteString("\n" + sDimText.Render("more: ") +
		sFootKey.Render("2") + sDimText.Render(" symbols  ") +
		sFootKey.Render("3") + sDimText.Render(" versions  ") +
		sFootKey.Render("4") + sDimText.Render(" imports  ") +
		sFootKey.Render("5") + sDimText.Render(" imported by  ") +
		sFootKey.Render("6") + sDimText.Render(" vulns"))
	return b.String()
}

func kindChip(kind string) string {
	k := strings.ToLower(kind)
	switch {
	case strings.HasPrefix(k, "func"):
		return sKindFunc.Render("func  ")
	case strings.HasPrefix(k, "type"):
		return sKindType.Render("type  ")
	case strings.HasPrefix(k, "const"):
		return sKindConst.Render("const ")
	case strings.HasPrefix(k, "var"):
		return sKindVar.Render("var   ")
	case strings.HasPrefix(k, "method"):
		return sKindMethod.Render("method")
	case strings.HasPrefix(k, "field"):
		return sKindOther.Render("field ")
	default:
		return sKindOther.Render(padRight(strings.ToLower(kind), 6))
	}
}

func (m Model) renderSymbols(d *pkgData, w int) string {
	if d == nil || d.symbolsState == stateLoading || d.symbolsState == stateIdle {
		return m.loadingView(w, m.vp.Height, "symbols")
	}
	if d.symbolsState == stateFailed {
		return errView(d.symbolsErr)
	}
	if len(d.symbols) == 0 {
		return sEmpty.Render("no exported symbols")
	}

	var consts, vars, funcs, types []pkgsite.Symbol
	methods := map[string][]pkgsite.Symbol{}
	fields := map[string][]pkgsite.Symbol{}
	var other []pkgsite.Symbol

	for _, s := range d.symbols {
		k := strings.ToLower(s.Kind)
		switch {
		case strings.HasPrefix(k, "const"):
			consts = append(consts, s)
		case strings.HasPrefix(k, "var"):
			vars = append(vars, s)
		case strings.HasPrefix(k, "func"):
			funcs = append(funcs, s)
		case strings.HasPrefix(k, "type"):
			types = append(types, s)
		case strings.HasPrefix(k, "method") && s.Parent != "":
			methods[s.Parent] = append(methods[s.Parent], s)
		case strings.HasPrefix(k, "field") && s.Parent != "":
			fields[s.Parent] = append(fields[s.Parent], s)
		default:
			other = append(other, s)
		}
	}

	var b strings.Builder
	total := d.symbolsTotal
	if total == 0 {
		total = len(d.symbols)
	}
	b.WriteString(sCount.Render(fmt.Sprintf("%s symbols", commas(total))))
	if len(d.symbols) < total {
		b.WriteString(sDimText.Render(fmt.Sprintf("  (showing first %d)", len(d.symbols))))
	}
	b.WriteString("\n")

	line := func(indent string, s pkgsite.Symbol) {
		text := s.Synopsis
		if text == "" {
			text = s.Name
		}
		b.WriteString(indent + kindChip(s.Kind) + " " +
			sMono.Render(ansi.Truncate(text, maxInt(w-len(indent)-8, 8), "…")) + "\n")
	}
	section := func(title string, syms []pkgsite.Symbol) {
		if len(syms) == 0 {
			return
		}
		b.WriteString("\n" + sDimText.Render(strings.ToUpper(title)) + "\n")
		for _, s := range syms {
			line("", s)
		}
	}

	section("constants", consts)
	section("variables", vars)
	section("functions", funcs)

	if len(types) > 0 {
		b.WriteString("\n" + sDimText.Render("TYPES") + "\n")
		for _, t := range types {
			line("", t)
			for _, f := range fields[t.Name] {
				line("  ", f)
			}
			for _, mm := range methods[t.Name] {
				line("  ", mm)
			}
		}
	}
	// Methods whose parent type is not in the list (e.g. truncated).
	var orphans []pkgsite.Symbol
	seen := map[string]bool{}
	for _, t := range types {
		seen[t.Name] = true
	}
	for parent, ms := range methods {
		if !seen[parent] {
			orphans = append(orphans, ms...)
		}
	}
	sort.Slice(orphans, func(i, j int) bool { return orphans[i].Name < orphans[j].Name })
	section("methods", orphans)
	section("other", other)

	return b.String()
}

func (m Model) renderVersions(d *pkgData, w int) string {
	if d == nil || d.versionsState == stateLoading || d.versionsState == stateIdle {
		return m.loadingView(w, m.vp.Height, "versions")
	}
	if d.versionsState == stateFailed {
		return errView(d.versionsErr)
	}
	if len(d.versions) == 0 {
		return sEmpty.Render("no tagged versions")
	}

	current := ""
	if d.pkg != nil {
		current = d.pkg.Version
	}

	maxVer := 0
	for _, v := range d.versions {
		if l := lipgloss.Width(v.Version); l > maxVer {
			maxVer = l
		}
	}
	maxVer = minInt(maxVer, maxInt(w/2, 10))

	var b strings.Builder
	total := d.versionsTotal
	if total == 0 {
		total = len(d.versions)
	}
	b.WriteString(sCount.Render(fmt.Sprintf("%s versions", commas(total))) + "\n\n")

	for _, v := range d.versions {
		ver := padRight(ansi.Truncate(v.Version, maxVer, "…"), maxVer)
		style := sVal
		if v.Version == current {
			style = sResPathSel
		}
		b.WriteString(style.Render(ver))
		if !v.CommitTime.IsZero() {
			b.WriteString("  " + sDimText.Render(v.CommitTime.Format("2006-01-02")))
		}
		if v.Version == v.LatestVersion {
			b.WriteString("  " + sBadgeOK.Render("latest"))
		}
		if v.Version == current {
			b.WriteString("  " + sBadgeInfo.Render("current"))
		}
		if v.Retracted {
			b.WriteString("  " + sBadgeErr.Render("retracted"))
			if v.RetractionReason != "" {
				b.WriteString(" " + sDimText.Render(ansi.Truncate(v.RetractionReason, maxInt(w-maxVer-26, 6), "…")))
			}
		}
		if v.Deprecated {
			b.WriteString("  " + sBadgeWarn.Render("deprecated"))
		}
		b.WriteString("\n")
	}
	return b.String()
}

func (m Model) renderImports(d *pkgData, w int) string {
	if d == nil || d.pkgState == stateLoading || d.pkgState == stateIdle {
		return m.loadingView(w, m.vp.Height, "imports")
	}
	if d.pkgState == stateFailed {
		return errView(d.pkgErr)
	}
	imports := d.pkg.Imports
	if len(imports) == 0 {
		return sEmpty.Render("no imports")
	}
	var b strings.Builder
	b.WriteString(sCount.Render(fmt.Sprintf("%d imports", len(imports))) + "\n\n")
	std, rest := splitStd(imports)
	for _, p := range rest {
		b.WriteString(sVal.Render(ansi.Truncate(p, w, "…")) + "\n")
	}
	if len(rest) > 0 && len(std) > 0 {
		b.WriteString("\n" + sDimText.Render("STANDARD LIBRARY") + "\n")
	}
	for _, p := range std {
		b.WriteString(sDimText.Render(ansi.Truncate(p, w, "…")) + "\n")
	}
	return b.String()
}

func (m Model) renderImportedBy(d *pkgData, w int) string {
	if d == nil || d.importedByState == stateLoading || d.importedByState == stateIdle {
		return m.loadingView(w, m.vp.Height, "importers")
	}
	if d.importedByState == stateFailed {
		return errView(d.importedByErr)
	}
	if len(d.importedBy) == 0 {
		return sEmpty.Render("no known importers outside its own module")
	}
	var b strings.Builder
	b.WriteString(sCount.Render(fmt.Sprintf("imported by %s packages", commas(d.importedByTotal))))
	if len(d.importedBy) < d.importedByTotal {
		b.WriteString(sDimText.Render(fmt.Sprintf("  (showing first %d)", len(d.importedBy))))
	}
	b.WriteString("\n\n")
	for _, p := range d.importedBy {
		b.WriteString(sVal.Render(ansi.Truncate(p, w, "…")) + "\n")
	}
	return b.String()
}

func (m Model) renderVulns(d *pkgData, w int) string {
	if d == nil || d.vulnsState == stateLoading || d.vulnsState == stateIdle {
		return m.loadingView(w, m.vp.Height, "vulnerabilities")
	}
	if d.vulnsState == stateFailed {
		return errView(d.vulnsErr)
	}
	if len(d.vulns) == 0 {
		return sVulnFix.Render("✓ no known vulnerabilities") + "\n\n" +
			sDimText.Render("source: the Go vulnerability database (vuln.go.dev)")
	}
	var b strings.Builder
	noun := "vulnerabilities"
	if len(d.vulns) == 1 {
		noun = "vulnerability"
	}
	b.WriteString(sBadgeErr.Render(fmt.Sprintf("⚠ %d known %s", len(d.vulns), noun)) + "\n")
	for _, v := range d.vulns {
		b.WriteString("\n" + sVuln.Render(v.ID) + "\n")
		if v.Summary != "" {
			b.WriteString(lipgloss.NewStyle().Foreground(cText).Width(w).Render(v.Summary) + "\n")
		}
		if v.FixedVersion != "" {
			b.WriteString(sVulnFix.Render("  fixed in "+v.FixedVersion) + "\n")
		} else {
			b.WriteString(sDimText.Render("  no fixed version yet") + "\n")
		}
	}
	return b.String()
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func padRight(s string, w int) string {
	if d := w - lipgloss.Width(s); d > 0 {
		return s + strings.Repeat(" ", d)
	}
	return s
}

func commas(n int) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var out []byte
	for i, c := range []byte(s) {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, c)
	}
	return string(out)
}

func dedupe(ss []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range ss {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// splitStd separates standard-library imports (no dot in the first path
// element) from third-party ones.
func splitStd(imports []string) (std, rest []string) {
	for _, p := range imports {
		first := p
		if i := strings.IndexByte(p, '/'); i >= 0 {
			first = p[:i]
		}
		if strings.Contains(first, ".") {
			rest = append(rest, p)
		} else {
			std = append(std, p)
		}
	}
	return std, rest
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
