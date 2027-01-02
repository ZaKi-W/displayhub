// Package app wires the config, DDC backend, features, tray menu, global
// hotkey and HTTP server together.
package app

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"

	"fyne.io/systray"
	"golang.design/x/hotkey"

	"displayhub/internal/autostart"
	"displayhub/internal/config"
	"displayhub/internal/ddc"
	"displayhub/internal/feature"
	"displayhub/internal/features/displayswitch"
	"displayhub/internal/hotkeyx"
	"displayhub/internal/server"
)

type checkable struct {
	item    *systray.MenuItem
	checked func() bool
}

// App is the running application state.
type App struct {
	store    *config.Store
	sw       *displayswitch.Switch
	features []feature.Feature
	srv      *server.Server

	hkMu   sync.Mutex
	hk     *hotkey.Hotkey
	hkStop chan struct{}

	menuMu sync.Mutex
	checks map[string]checkable
}

// Run is the process entry point; it blocks until the tray quits.
func Run() {
	setupLogging()
	store, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	cfg := store.Get()
	log.Printf("%s starting (pid %d, config %s)", config.AppName, os.Getpid(), store.Path())

	backend, err := ddc.Open(ddc.Options{MonitorIndex: cfg.MonitorIndex, CmdTemplate: cfg.MacDDCCmd})
	if err != nil {
		log.Printf("ddc init failed: %v", err)
		backend = &ddc.Disabled{Err: fmt.Errorf("ddc unavailable: %w", err)}
	}

	sw := displayswitch.New(store, backend, log.Printf)
	log.Printf("ddc ready, candidate inputs: %v", sw.Candidates())
	a := &App{
		store:    store,
		sw:       sw,
		features: []feature.Feature{sw},
		checks:   map[string]checkable{},
	}

	// HTTP server: local API + LAN peer endpoint.
	var routes []server.Route
	for _, f := range a.features {
		for _, rt := range f.Routes() {
			routes = append(routes, server.Route{Method: rt.Method, Path: rt.Path, Handler: rt.Handler})
		}
	}
	if srv, err := server.Start(cfg.Listen, func() string { return store.Get().Token }, routes, log.Printf); err != nil {
		log.Printf("http server listen %s failed: %v", cfg.Listen, err)
	} else {
		a.srv = srv
		log.Printf("http server listening on %s", srv.Addr())
	}

	// Keep the registry in sync with the config flag.
	if cfg.Autostart && !autostart.Enabled() {
		if err := autostart.Set(true); err != nil {
			log.Printf("autostart enable: %v", err)
		}
	}

	ctx := context.Background()
	for _, f := range a.features {
		if err := f.Start(ctx); err != nil {
			log.Printf("feature %s start: %v", f.ID(), err)
		}
	}

	systray.Run(a.onReady, a.onExit)
}

func setupLogging() {
	dir, err := config.Dir()
	if err != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(dir, "displayhub.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	// A GUI-subsystem build (-H=windowsgui) has no usable stderr, so only tee
	// to it when the handle really exists (console run, debug build, redirect).
	if _, err := os.Stderr.Stat(); err == nil {
		log.SetOutput(io.MultiWriter(os.Stderr, f))
	} else {
		log.SetOutput(f)
	}
	log.SetFlags(log.LstdFlags)
}

func (a *App) onReady() {
	setTrayIcon()
	systray.SetTooltip(config.AppName + " · 右键打开菜单")
	// Keep the menu on right click only. Without a handler, systray also opens it on left click.
	systray.SetOnTapped(func() {})
	a.buildMenu()
	a.applyHotkey()
}

func (a *App) onExit() {
	a.hkMu.Lock()
	if a.hk != nil {
		close(a.hkStop)
		_ = a.hk.Unregister()
		a.hk = nil
	}
	a.hkMu.Unlock()
	for _, f := range a.features {
		f.Stop()
	}
	if a.srv != nil {
		a.srv.Stop()
	}
	log.Printf("bye")
}

func (a *App) buildMenu() {
	var items []feature.MenuItem
	for _, f := range a.features {
		items = append(items, f.Menu()...)
	}
	items = append(items,
		feature.MenuItem{Separator: true},
		feature.MenuItem{
			Key:     "core.autostart",
			Title:   "开机自启",
			Checked: autostart.Enabled,
			OnClick: a.toggleAutostart,
		},
		feature.MenuItem{
			Key:     "core.openconfig",
			Title:   "打开配置文件",
			OnClick: a.openConfig,
		},
		feature.MenuItem{
			Key:     "core.reload",
			Title:   "重新加载配置",
			OnClick: a.reloadConfig,
		},
		feature.MenuItem{Separator: true},
		feature.MenuItem{
			Key:     "core.quit",
			Title:   "退出",
			OnClick: systray.Quit,
		},
	)
	a.addMenuItems(nil, items)
	a.refreshChecks()
}

func (a *App) addMenuItems(parent *systray.MenuItem, items []feature.MenuItem) {
	for i := range items {
		item := items[i]
		if item.Separator {
			if parent == nil {
				systray.AddSeparator()
			} else {
				parent.AddSeparator()
			}
			continue
		}

		var mi *systray.MenuItem
		if parent == nil {
			switch {
			case item.Checked != nil:
				mi = systray.AddMenuItemCheckbox(item.Title, item.Tooltip, item.Checked())
			default:
				mi = systray.AddMenuItem(item.Title, item.Tooltip)
			}
		} else {
			switch {
			case item.Checked != nil:
				mi = parent.AddSubMenuItemCheckbox(item.Title, item.Tooltip, item.Checked())
			default:
				mi = parent.AddSubMenuItem(item.Title, item.Tooltip)
			}
		}
		if mi == nil {
			continue
		}
		if item.Checked != nil {
			a.checks[item.Key] = checkable{item: mi, checked: item.Checked}
		}
		if len(item.Children) > 0 {
			a.addMenuItems(mi, item.Children)
			continue
		}
		if item.OnClick != nil {
			onClick := item.OnClick
			go func(m *systray.MenuItem) {
				for range m.ClickedCh {
					onClick()
					a.refreshChecks()
				}
			}(mi)
		}
	}
}

func (a *App) refreshChecks() {
	a.menuMu.Lock()
	defer a.menuMu.Unlock()
	for _, c := range a.checks {
		if c.checked() {
			c.item.Check()
		} else {
			c.item.Uncheck()
		}
	}
}

func (a *App) toggleAutostart() {
	on := !autostart.Enabled()
	if err := autostart.Set(on); err != nil {
		log.Printf("autostart set %v: %v", on, err)
		return
	}
	if err := a.store.Update(func(c *config.Config) { c.Autostart = on }); err != nil {
		log.Printf("save config: %v", err)
	}
	log.Printf("autostart = %v", on)
}

func (a *App) openConfig() {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", a.store.Path())
	case "darwin":
		cmd = exec.Command("open", "-t", a.store.Path())
	default:
		return
	}
	if err := cmd.Start(); err != nil {
		log.Printf("open config: %v", err)
	}
}

func (a *App) reloadConfig() {
	if _, err := a.store.Reload(); err != nil {
		log.Printf("reload config: %v", err)
		return
	}
	log.Printf("config reloaded")
	a.applyHotkey()
}

func (a *App) applyHotkey() {
	a.hkMu.Lock()
	defer a.hkMu.Unlock()
	if a.hk != nil {
		close(a.hkStop)
		_ = a.hk.Unregister()
		a.hk = nil
		a.hkStop = nil
	}
	combo := a.store.Get().Hotkey
	mods, key, err := hotkeyx.Parse(combo)
	if err != nil {
		log.Printf("hotkey %q: %v", combo, err)
		return
	}
	hk := hotkey.New(mods, key)
	if err := hk.Register(); err != nil {
		log.Printf("hotkey %q register failed: %v", combo, err)
		return
	}
	stop := make(chan struct{})
	a.hk, a.hkStop = hk, stop
	go func() {
		for {
			select {
			case <-hk.Keydown():
				go a.sw.ToSelf()
			case <-stop:
				return
			}
		}
	}()
	log.Printf("hotkey registered: %s", combo)
}
