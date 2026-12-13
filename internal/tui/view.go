package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/euphoricair7/zenkitty/internal/kitty"
	"github.com/euphoricair7/zenkitty/internal/timer"
)

func (m *Model) View() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}

	p := m.pal()
	scene := m.scene()
	cat := join(
		p.sparkStyle().Render(scene.Sky),
		p.kittyStyle().Render(scene.Cat),
		p.grassStyle().Render(scene.Ground),
	)
	body := m.body(cat)
	footer := p.footerStyle().Render(m.footer())

	contentH := m.height - 1
	if contentH < 1 {
		contentH = m.height
	}

	placed := lipgloss.Place(
		m.width,
		contentH,
		lipgloss.Center,
		lipgloss.Center,
		body,
		lipgloss.WithWhitespaceBackground(p.bg),
	)
	foot := lipgloss.PlaceHorizontal(m.width, lipgloss.Center, footer, lipgloss.WithWhitespaceBackground(p.bg))

	out := lipgloss.JoinVertical(lipgloss.Left, placed, foot)
	return p.screenStyle().Width(m.width).Height(m.height).Render(out)
}

func (m *Model) scene() kitty.Scene {
	if m.falling {
		return kitty.ComposeFalling(m.world, m.fallTick)
	}
	return kitty.Compose(m.mood, m.world, m.frame)
}

func (m *Model) body(cat string) string {
	switch m.screen {
	case screenDuration:
		return join(cat, m.durationView())
	case screenWorld:
		return join(cat, m.worldView())
	case screenConfirm:
		return join(cat, m.confirmView())
	case screenHelp:
		return join(cat, m.helpView())
	default:
		return join(cat, m.sitView())
	}
}

func join(parts ...string) string {
	return lipgloss.JoinVertical(lipgloss.Center, parts...)
}

func (m *Model) sitView() string {
	p := m.pal()
	clock := p.timeStyle().Render(m.clock())
	line := m.line
	if strings.TrimSpace(line) == "" {
		line = " "
	}
	words := p.copyStyle().Render(line)

	bits := []string{""}
	if m.session.Phase() != timer.Idle || m.session.HasDuration() {
		bits = append(bits, clock, "")
	}
	bits = append(bits, words)

	if m.session.Phase() == timer.Done && !m.falling {
		bits = append(bits, "", m.doneChoices())
	} else if !m.falling {
		if trail := m.trail(); trail != "" {
			bits = append(bits, "", p.dimStyle().Render(trail))
		}
	}

	return lipgloss.JoinVertical(lipgloss.Center, bits...)
}

func (m *Model) clock() string {
	s := m.session
	if s.Phase() == timer.Idle {
		if s.HasDuration() {
			return timer.Format(s.Duration())
		}
		return " "
	}
	if rem, ok := s.Remaining(); ok && s.Phase() != timer.Done {
		return timer.Format(rem)
	}
	return timer.Format(s.Elapsed())
}

func (m *Model) trail() string {
	rem, ok := m.session.Remaining()
	if !ok || m.session.Phase() == timer.Idle {
		return ""
	}
	total := m.session.Duration()
	if total <= 0 {
		return ""
	}
	const n = 7
	filled := int(float64(n) * (1 - float64(rem)/float64(total)))
	if filled < 0 {
		filled = 0
	}
	if filled > n-1 {
		filled = n - 1
	}
	dots := make([]string, n)
	for i := range dots {
		if i == filled {
			dots[i] = "•"
		} else {
			dots[i] = "·"
		}
	}
	return strings.Join(dots, " ")
}

func (m *Model) doneChoices() string {
	p := m.pal()
	stay := "stay a little longer?"
	done := "all done"
	if m.listCursor == 0 {
		stay = p.selectStyle().Render("› " + stay)
		done = p.mutedStyle().Render(done)
	} else {
		stay = p.mutedStyle().Render(stay)
		done = p.selectStyle().Render("› " + done)
	}
	return stay + p.mutedStyle().Render("   ·   ") + done
}

func (m *Model) durationView() string {
	p := m.pal()
	title := p.copyStyle().Render("how long do you want to sit?")
	if m.session.Sitting() {
		title = p.copyStyle().Render("change the until?")
	}

	opts := []string{
		"a little while     (~15)",
		"a good stretch     (~25)",
		"a deep dive        (~50)",
		"until we're done   (open)",
	}
	var rows []string
	for i, opt := range opts {
		if durationChoice(i) == m.durCursor && m.durInput == "" {
			rows = append(rows, p.selectStyle().Render("› "+opt))
		} else {
			rows = append(rows, p.mutedStyle().Render("  "+opt))
		}
	}

	typed := "or type minutes"
	if m.durInput != "" {
		typed = fmt.Sprintf("%s min", m.durInput)
		typed = p.selectStyle().Render(typed)
	} else {
		typed = p.dimStyle().Render(typed)
	}

	return lipgloss.JoinVertical(lipgloss.Center, append([]string{
		"",
		title,
		"",
	}, append(rows, "", typed)...)...)
}

func (m *Model) worldView() string {
	p := m.pal()
	title := p.copyStyle().Render("where should we sit?")
	var rows []string
	for _, w := range kitty.AllWorlds() {
		if w == m.worldCursor {
			rows = append(rows, p.selectStyle().Render("› "+w.Label()))
		} else {
			rows = append(rows, p.mutedStyle().Render("  "+w.Label()))
		}
	}
	return lipgloss.JoinVertical(lipgloss.Center, append([]string{"", title, ""}, rows...)...)
}

func (m *Model) confirmView() string {
	p := m.pal()
	title := p.copyStyle().Render("leave this one?")
	stay := "stay a little more"
	over := "start over"
	if m.listCursor == 0 {
		stay = p.selectStyle().Render("› " + stay)
		over = p.mutedStyle().Render("  " + over)
	} else {
		stay = p.mutedStyle().Render("  " + stay)
		over = p.selectStyle().Render("› " + over)
	}
	return lipgloss.JoinVertical(lipgloss.Center, "", title, "", stay, over)
}

func (m *Model) helpView() string {
	p := m.pal()
	rows := []string{
		"space   pause, or come back",
		"enter   start sitting",
		"n       new sit",
		"d       how long",
		"e       a place to sit",
		"+ -     a little more, a little less",
		"?       this note",
		"q       bye",
	}
	out := make([]string, 0, len(rows)+1)
	out = append(out, "", p.copyStyle().Render("a little note"))
	for _, r := range rows {
		out = append(out, p.mutedStyle().Render(r))
	}
	return lipgloss.JoinVertical(lipgloss.Left, out...)
}

func (m *Model) footer() string {
	switch m.screen {
	case screenDuration:
		return "enter sit  ·  esc back"
	case screenWorld:
		return "enter stay  ·  esc back"
	case screenConfirm:
		return "enter  ·  esc stay"
	case screenHelp:
		return "esc back"
	}
	if m.falling {
		return "the sky  ·  q bye"
	}
	if m.session.Phase() == timer.Done {
		return "enter stay  ·  n all done  ·  q bye"
	}
	if m.session.Sitting() {
		return "space pause  ·  n new  ·  e place  ·  q home"
	}
	return "enter sit  ·  d duration  ·  e place  ·  q bye"
}
