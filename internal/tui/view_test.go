package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/euphoricair7/zenkitty/internal/kitty"
	"github.com/euphoricair7/zenkitty/internal/timer"
)

func TestViewShowsKitty(t *testing.T) {
	m := New()
	m.width = 80
	m.height = 24
	got := m.View()
	if !strings.Contains(got, `/\_/\`) {
		t.Fatalf("missing kitty:\n%s", got)
	}
	if !strings.Contains(got, "enter sit") {
		t.Fatalf("missing footer:\n%s", got)
	}
}

func TestDurationAndDoneViews(t *testing.T) {
	m := New()
	m.width = 80
	m.height = 24

	m.screen = screenDuration
	got := m.View()
	if !strings.Contains(got, "how long do you want to sit?") {
		t.Fatalf("duration:\n%s", got)
	}

	now := time.Unix(0, 0).UTC()
	m.screen = screenSit
	m.session.SetTotal(time.Second)
	m.session.Start(now)
	m.session.Tick(now.Add(time.Second))
	if m.session.Phase() != timer.Done {
		t.Fatalf("phase %v", m.session.Phase())
	}
	m.refreshCopy(true)
	if !m.falling {
		t.Fatal("expected falling")
	}
	got = m.View()
	if strings.Contains(got, "stay a little longer?") {
		t.Fatal("choices during fall")
	}
	if !strings.Contains(got, "~~~~") {
		t.Fatalf("missing fall cloud:\n%s", got)
	}

	for i := 0; i < kitty.FallTicks; i++ {
		mod, _ := m.Update(animTickMsg(now))
		m = mod.(*Model)
	}
	if m.falling {
		t.Fatal("still falling")
	}
	got = m.View()
	if !strings.Contains(got, "stay a little longer?") {
		t.Fatalf("done:\n%s", got)
	}
}

func TestSittingViewShowsClock(t *testing.T) {
	m := New()
	m.width = 80
	m.height = 24
	now := time.Unix(0, 0).UTC()
	m.session.Start(now)
	m.session.Tick(now.Add(90 * time.Second))
	m.refreshCopy(true)
	got := m.View()
	if !strings.Contains(got, "1:30") {
		t.Fatalf("missing clock:\n%s", got)
	}
}

func TestWorldPicker(t *testing.T) {
	m := New()
	m.width = 80
	m.height = 24
	mod, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'e'}})
	m = mod.(*Model)
	if m.screen != screenWorld {
		t.Fatalf("screen %v", m.screen)
	}
	got := m.View()
	if !strings.Contains(got, "where should we sit?") {
		t.Fatalf("world picker:\n%s", got)
	}
	for i := 0; i < 3; i++ {
		mod, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
		m = mod.(*Model)
	}
	mod, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = mod.(*Model)
	if m.world != kitty.Space {
		t.Fatalf("world %v", m.world)
	}
	got = m.View()
	if !strings.Contains(got, ".___.") {
		t.Fatalf("expected space helmet:\n%s", got)
	}
}
