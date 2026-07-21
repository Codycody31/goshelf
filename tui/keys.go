package tui

import "github.com/charmbracelet/bubbles/key"

type keyMap struct {
	Quit      key.Binding
	Search    key.Binding
	Confirm   key.Binding
	Back      key.Binding
	Up        key.Binding
	Down      key.Binding
	NextTab   key.Binding
	PrevTab   key.Binding
	FocusNext key.Binding
	Open      key.Binding
	Refresh   key.Binding
	Help      key.Binding
	Top       key.Binding
	Bottom    key.Binding
}

var keys = keyMap{
	Quit:      key.NewBinding(key.WithKeys("q", "ctrl+c")),
	Search:    key.NewBinding(key.WithKeys("/")),
	Confirm:   key.NewBinding(key.WithKeys("enter")),
	Back:      key.NewBinding(key.WithKeys("esc")),
	Up:        key.NewBinding(key.WithKeys("up", "k")),
	Down:      key.NewBinding(key.WithKeys("down", "j")),
	NextTab:   key.NewBinding(key.WithKeys("l", "right", "]", "tab")),
	PrevTab:   key.NewBinding(key.WithKeys("h", "left", "[", "shift+tab")),
	FocusNext: key.NewBinding(key.WithKeys("tab")),
	Open:      key.NewBinding(key.WithKeys("o")),
	Refresh:   key.NewBinding(key.WithKeys("r")),
	Help:      key.NewBinding(key.WithKeys("?")),
	Top:       key.NewBinding(key.WithKeys("g", "home")),
	Bottom:    key.NewBinding(key.WithKeys("G", "end")),
}
