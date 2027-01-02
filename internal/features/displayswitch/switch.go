// Package displayswitch is the first DisplayHub feature: make this machine
// the active monitor input, locally and (optionally) through the LAN peer.
package displayswitch

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sort"
	"strconv"
	"sync"
	"time"

	"displayhub/internal/config"
	"displayhub/internal/ddc"
	"displayhub/internal/feature"
)

const inputSettleTime = 5 * time.Second

var errSwitchBusy = errors.New("显示器正在稳定，请稍后再切换")

// Switch implements feature.Feature.
type Switch struct {
	store  *config.Store
	ddc    ddc.Backend
	logf   func(string, ...any)
	client *http.Client

	switchMu   sync.Mutex
	nextSwitch time.Time
}

// New creates the feature.
func New(store *config.Store, backend ddc.Backend, logf func(string, ...any)) *Switch {
	if logf == nil {
		logf = func(string, ...any) {}
	}
	return &Switch{
		store:  store,
		ddc:    backend,
		logf:   logf,
		client: &http.Client{Timeout: 1500 * time.Millisecond},
	}
}

func (s *Switch) ID() string { return "display-switch" }

func (s *Switch) Start(context.Context) error { return nil }
func (s *Switch) Stop()                       {}

// InputLabel returns a friendly name for a VCP 0x60 value.
func InputLabel(v uint16) string {
	switch v {
	case 0x0F:
		return "DP-1"
	case 0x10:
		return "DP-2"
	case 0x11:
		return "HDMI-1"
	case 0x12:
		return "HDMI-2"
	default:
		return fmt.Sprintf("输入 0x%02X", v)
	}
}

// Candidates returns the selectable input values, sorted.
func (s *Switch) Candidates() []uint16 {
	c := s.ddc.Candidates()
	if len(c) == 0 {
		c = []uint16{0x0F, 0x11, 0x12}
	}
	sort.Slice(c, func(i, j int) bool { return c[i] < c[j] })
	return c
}

// ApplyInput writes the given input value to the local monitor (no config change).
func (s *Switch) ApplyInput(v uint16) error {
	if err := s.beginSwitch(); err != nil {
		s.logf("skip input %s: %v", config.FormatInput(v), err)
		return err
	}
	defer s.endSwitch()
	return s.writeLocal(v)
}

// Reject rapid requests without queuing them for later execution.
func (s *Switch) beginSwitch() error {
	if !s.switchMu.TryLock() {
		return errSwitchBusy
	}
	if time.Now().Before(s.nextSwitch) {
		s.switchMu.Unlock()
		return errSwitchBusy
	}
	return nil
}

func (s *Switch) endSwitch() {
	s.nextSwitch = time.Now().Add(inputSettleTime)
	s.switchMu.Unlock()
}

func (s *Switch) writeLocal(v uint16) error {
	if err := s.ddc.SetInput(v); err != nil {
		s.logf("set input %s locally: %v", config.FormatInput(v), err)
		return err
	}
	s.logf("set input %s locally: ok", config.FormatInput(v))
	return nil
}

// ToSelf writes self_input locally and uses the peer if the local write fails.
func (s *Switch) ToSelf() {
	if err := s.toSelf(); err != nil {
		s.logf("switch to self failed: %v", err)
	}
}

func (s *Switch) toSelf() error {
	cfg := s.store.Get()
	return s.switchTo(cfg, cfg.SelfInput)
}

func (s *Switch) toOther() {
	cfg := s.store.Get()
	if err := s.switchTo(cfg, cfg.OtherInput); err != nil {
		s.logf("switch to other failed: %v", err)
	}
}

func (s *Switch) switchTo(cfg config.Config, input string) error {
	v, err := config.ParseInput(input)
	if err != nil {
		return err
	}
	if err := s.beginSwitch(); err != nil {
		return err
	}
	defer s.endSwitch()

	localErr := s.writeLocal(v)
	if localErr == nil {
		return nil
	}
	if cfg.PeerHost == "" {
		return localErr
	}
	if err := s.notifyPeer(cfg, v); err != nil {
		return fmt.Errorf("local: %v; peer %s: %w", localErr, cfg.PeerHost, err)
	}
	s.logf("peer %s fallback: ok", cfg.PeerHost)
	return nil
}

func (s *Switch) notifyPeer(cfg config.Config, v uint16) error {
	port := cfg.PeerPort
	if port == 0 {
		_, p, err := net.SplitHostPort(cfg.Listen)
		if err != nil {
			return fmt.Errorf("parse listen addr %q: %w", cfg.Listen, err)
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			return fmt.Errorf("parse listen port %q: %w", p, err)
		}
		port = n
	}
	url := fmt.Sprintf("http://%s:%d/api/peer/select", cfg.PeerHost, port)
	body, _ := json.Marshal(map[string]string{"value": config.FormatInput(v)})
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if cfg.Token != "" {
		req.Header.Set("X-Token", cfg.Token)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("peer responded %s", resp.Status)
	}
	return nil
}

// Menu returns the feature's tray entries.
func (s *Switch) Menu() []feature.MenuItem {
	cfg := s.store.Get()

	items := []feature.MenuItem{
		{
			Key:     "switch.self",
			Title:   fmt.Sprintf("让我上屏（%s）", cfg.Hotkey),
			Tooltip: "把显示器切到这台机器",
			OnClick: s.ToSelf,
		},
		{Key: "switch.other", Title: "切到另一台", OnClick: s.toOther},
		{Separator: true},
	}

	var tryChildren []feature.MenuItem
	for _, c := range s.Candidates() {
		v := c
		tryChildren = append(tryChildren, feature.MenuItem{
			Key:     "switch.try." + config.FormatInput(v),
			Title:   fmt.Sprintf("%s（%s）", InputLabel(v), config.FormatInput(v)),
			OnClick: func() { _ = s.ApplyInput(v) },
		})
	}
	items = append(items, feature.MenuItem{
		Key:      "switch.try",
		Title:    "试切输入源",
		Tooltip:  "只发一次切换指令，不改配置",
		Children: tryChildren,
	})

	var setChildren []feature.MenuItem
	for _, c := range s.Candidates() {
		v := c
		val := config.FormatInput(v)
		setChildren = append(setChildren, feature.MenuItem{
			Key:     "switch.set." + val,
			Title:   fmt.Sprintf("本机 = %s（%s）", InputLabel(v), val),
			Checked: func() bool { return s.store.Get().SelfInput == val },
			OnClick: func() {
				if err := s.store.Update(func(cfg *config.Config) { cfg.SelfInput = val }); err != nil {
					s.logf("save self_input: %v", err)
				}
			},
		})
	}
	items = append(items, feature.MenuItem{
		Key:      "switch.set",
		Title:    "本机输入源",
		Tooltip:  "标记这台机器接在显示器的哪个输入口",
		Children: setChildren,
	})
	return items
}

// Routes returns the feature's HTTP endpoints.
func (s *Switch) Routes() []feature.Route {
	return []feature.Route{
		{Method: http.MethodPost, Path: "/api/switch", Handler: s.handleSwitch},
		{Method: http.MethodPost, Path: "/api/peer/select", Handler: s.handlePeerSelect},
		{Method: http.MethodGet, Path: "/api/status", Handler: s.handleStatus},
	}
}

func (s *Switch) handleSwitch(w http.ResponseWriter, r *http.Request) {
	if err := s.toSelf(); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, errSwitchBusy) {
			status = http.StatusTooManyRequests
		}
		writeJSON(w, status, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Switch) handlePeerSelect(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Value string `json:"value"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid json"})
		return
	}
	v, err := config.ParseInput(body.Value)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if err := s.ApplyInput(v); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, errSwitchBusy) {
			status = http.StatusTooManyRequests
		}
		writeJSON(w, status, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Switch) handleStatus(w http.ResponseWriter, r *http.Request) {
	cfg := s.store.Get()
	cands := s.Candidates()
	list := make([]string, 0, len(cands))
	for _, c := range cands {
		list = append(list, config.FormatInput(c))
	}
	peer := ""
	if cfg.PeerHost != "" {
		peer = fmt.Sprintf("%s:%d", cfg.PeerHost, cfg.PeerPort)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"name":       cfg.Name,
		"self_input": cfg.SelfInput,
		"candidates": list,
		"hotkey":     cfg.Hotkey,
		"peer":       peer,
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
