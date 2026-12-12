package main

import (
	"bytes"
	"path/filepath"
	"testing"
	"time"

	"github.com/si-mods/MyVNC/viewer"
	"github.com/si-mods/MyVNC/viewer/keymap"
)

func TestMacKeyMappingSettings(t *testing.T) {
	for _, tc := range []struct{ lang, input, original, mac, windows string }{
		{"en", "Input", "Original", "Mac layout", "Windows style"},
		{"zh-Hans", "输入", "原始", "Mac 键位", "Windows 习惯模式"},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			a := newTestApp(t)
			inLocale(t, a, tc.lang)
			a.openSettings()
			a.tt.Frame()
			if err := a.tt.Click(tc.input); err != nil {
				t.Fatal(err)
			}
			a.tt.Frame()
			if a.cfg.MacKeyMapping != keymap.MacOriginal {
				t.Fatal("existing users must retain the original mapping")
			}
			for _, step := range []struct {
				label string
				mode  int
			}{{tc.mac, keymap.MacLayout}, {tc.windows, keymap.WindowsLayout}, {tc.original, keymap.MacOriginal}} {
				if err := a.tt.Click(step.label); err != nil {
					t.Fatal(err)
				}
				a.tt.Frame()
				saved, err := viewer.LoadConfig(filepath.Join(a.dir, "config.json"))
				if err != nil || saved.MacKeyMapping != step.mode || a.cfg.MacKeyMapping != step.mode {
					t.Fatalf("%q: saved %d, active %d, err %v", step.label, saved.MacKeyMapping, a.cfg.MacKeyMapping, err)
				}
			}
		})
	}
}

// Observe the wire bytes even when the modifier is released by leaving a tab.
type macKeyCapture chan []byte

func (c macKeyCapture) Write(p []byte) (int, error) {
	c <- bytes.Clone(p)
	return len(p), nil
}

func TestMacKeyMappingSessions(t *testing.T) {
	for _, hp := range []bool{false, true} {
		a := tabsApp(t)
		a.cfg.HighPerformance = hp
		a.cfg.MacKeyMapping = keymap.WindowsLayout
		input := make(macKeyCapture, 64)
		plain := watchServer(t)
		mac := &watched{server: ardServerWithInput(t, input)}
		macTab, plainTab := a.openTwo(mac, plain)
		if !macTab.sess.IsAppleARD() || plainTab.sess.IsAppleARD() {
			t.Fatal("wrong session identified as Apple")
		}
		var w winKeys
		a.activate(macTab)
		a.hookKey(w.ctrl(true))
		a.hookKey(w.alt(true))
		a.hookKey(w.pgDn(true))
		a.hookKey(w.pgDn(false))
		a.hookKey(w.alt(false))
		a.hookKey(w.ctrl(false))
		if a.active != plainTab {
			t.Fatal("local Ctrl+Alt+PageDown did not switch tabs")
		}
		a.hookKey(w.ctrl(true))
		a.hookKey(w.ctrl(false))
		ctrl := string(rune(keymap.XK_Control_L))
		a.until("unmapped Ctrl on VNC", func() bool { return plain.key("-" + ctrl) })
		if !plain.key("+"+ctrl) || plain.key("+"+string(rune(keymap.XK_Super_L))) {
			t.Fatal("ordinary VNC received remapped modifiers")
		}
		// Ctrl and Alt must arrive as Command and Option on both edges.
		deadline := time.After(5 * time.Second)
		var got []byte
		for _, want := range [][]byte{
			{4, 1, 0, 0, 0, 0, 0xff, 0xeb}, {4, 1, 0, 0, 0, 0, 0xff, 0xe7},
			{4, 0, 0, 0, 0, 0, 0xff, 0xeb}, {4, 0, 0, 0, 0, 0, 0xff, 0xe7},
		} {
			for !bytes.Contains(got, want) {
				select {
				case chunk := <-input:
					got = append(got, chunk...)
				case <-deadline:
					t.Fatalf("missing key event %x in %x", want, got)
				}
			}
		}
		a.closeTab(plainTab)
		a.closeTab(macTab)
	}
}
