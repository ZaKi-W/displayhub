// Package feature defines the plug-in surface every DisplayHub feature
// implements. The core (tray, hotkeys, HTTP server) only knows this interface.
package feature

import (
	"context"
	"net/http"
)

// MenuItem is a declarative tray/menu-bar entry.
type MenuItem struct {
	// Key is a unique identifier, e.g. "switch.self". Required for clickable items.
	Key string
	// Title is the visible label.
	Title string
	// Tooltip is optional hover text.
	Tooltip string
	// Separator renders a divider line; every other field is ignored.
	Separator bool
	// Checked turns the item into a checkbox/radio entry; nil means plain item.
	Checked func() bool
	// Children renders a submenu instead of Clicked.
	Children []MenuItem
	// OnClick runs when the item is activated.
	OnClick func()
}

// Route is an HTTP endpoint contributed by a feature.
type Route struct {
	Method  string
	Path    string
	Handler http.HandlerFunc
}

// Feature is one capability of the tool (input switching today; brightness,
// clipboard sync, etc. later).
type Feature interface {
	ID() string
	Menu() []MenuItem
	Routes() []Route
	// Start launches background work; it must not block.
	Start(ctx context.Context) error
	// Stop releases resources.
	Stop()
}
