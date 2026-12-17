package tui

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/euphoricair7/zenkitty/internal/kitty"
)

type worldPalette struct {
	bg     lipgloss.AdaptiveColor
	kitty  lipgloss.AdaptiveColor
	time   lipgloss.AdaptiveColor
	copy   lipgloss.AdaptiveColor
	muted  lipgloss.AdaptiveColor
	dim    lipgloss.AdaptiveColor
	sel    lipgloss.AdaptiveColor
	spark  lipgloss.AdaptiveColor
	ground lipgloss.AdaptiveColor
}

var palettes = map[kitty.World]worldPalette{
	kitty.Meadow: {
		bg:     lipgloss.AdaptiveColor{Light: "#F4E8D0", Dark: "#1A1410"},
		kitty:  lipgloss.AdaptiveColor{Light: "#B01070", Dark: "#FF5EC8"},
		time:   lipgloss.AdaptiveColor{Light: "#2F6F62", Dark: "#5CFFE7"},
		copy:   lipgloss.AdaptiveColor{Light: "#8B5E5A", Dark: "#E8B4D4"},
		muted:  lipgloss.AdaptiveColor{Light: "#A89888", Dark: "#6B5E55"},
		dim:    lipgloss.AdaptiveColor{Light: "#C4B8A8", Dark: "#4A403A"},
		sel:    lipgloss.AdaptiveColor{Light: "#8A1060", Dark: "#FF9DE0"},
		spark:  lipgloss.AdaptiveColor{Light: "#8A7340", Dark: "#E6D39A"},
		ground: lipgloss.AdaptiveColor{Light: "#4F6F52", Dark: "#7E9A78"},
	},
	kitty.Garden: {
		bg:     lipgloss.AdaptiveColor{Light: "#F3E6D8", Dark: "#161210"},
		kitty:  lipgloss.AdaptiveColor{Light: "#B01070", Dark: "#FF5EC8"},
		time:   lipgloss.AdaptiveColor{Light: "#3D6B3A", Dark: "#9BE39A"},
		copy:   lipgloss.AdaptiveColor{Light: "#8B4E62", Dark: "#FFB7C5"},
		muted:  lipgloss.AdaptiveColor{Light: "#A89888", Dark: "#6B5E55"},
		dim:    lipgloss.AdaptiveColor{Light: "#C4B8A8", Dark: "#4A403A"},
		sel:    lipgloss.AdaptiveColor{Light: "#8A1060", Dark: "#FF9DE0"},
		spark:  lipgloss.AdaptiveColor{Light: "#B05070", Dark: "#FF9EC8"},
		ground: lipgloss.AdaptiveColor{Light: "#4A7A48", Dark: "#6FBF73"},
	},
	kitty.Beach: {
		bg:     lipgloss.AdaptiveColor{Light: "#E8F0EA", Dark: "#10161A"},
		kitty:  lipgloss.AdaptiveColor{Light: "#B01070", Dark: "#FF5EC8"},
		time:   lipgloss.AdaptiveColor{Light: "#2A6A72", Dark: "#7EE0E8"},
		copy:   lipgloss.AdaptiveColor{Light: "#5A7080", Dark: "#B8D4DC"},
		muted:  lipgloss.AdaptiveColor{Light: "#8A9AA0", Dark: "#5A6A70"},
		dim:    lipgloss.AdaptiveColor{Light: "#B0C0C4", Dark: "#3A484C"},
		sel:    lipgloss.AdaptiveColor{Light: "#1A6A78", Dark: "#9FF0F5"},
		spark:  lipgloss.AdaptiveColor{Light: "#2A7A82", Dark: "#7EE0E8"},
		ground: lipgloss.AdaptiveColor{Light: "#2F7A80", Dark: "#3D9EA0"},
	},
	kitty.Space: {
		bg:     lipgloss.AdaptiveColor{Light: "#E8E0F0", Dark: "#0C0814"},
		kitty:  lipgloss.AdaptiveColor{Light: "#8A1080", Dark: "#FF4FD8"},
		time:   lipgloss.AdaptiveColor{Light: "#2A6A78", Dark: "#5CFFE7"},
		copy:   lipgloss.AdaptiveColor{Light: "#6A4A80", Dark: "#D4B8FF"},
		muted:  lipgloss.AdaptiveColor{Light: "#8A7A98", Dark: "#5A4A70"},
		dim:    lipgloss.AdaptiveColor{Light: "#B0A4C0", Dark: "#3A3050"},
		sel:    lipgloss.AdaptiveColor{Light: "#6A2088", Dark: "#C77DFF"},
		spark:  lipgloss.AdaptiveColor{Light: "#6A40A0", Dark: "#C77DFF"},
		ground: lipgloss.AdaptiveColor{Light: "#5A4A70", Dark: "#4A2A6A"},
	},
	kitty.Forest: {
		bg:     lipgloss.AdaptiveColor{Light: "#E8E4D4", Dark: "#121410"},
		kitty:  lipgloss.AdaptiveColor{Light: "#8A1858", Dark: "#F24CA0"},
		time:   lipgloss.AdaptiveColor{Light: "#3D5C3A", Dark: "#8FBF88"},
		copy:   lipgloss.AdaptiveColor{Light: "#6A5A48", Dark: "#C9B8A8"},
		muted:  lipgloss.AdaptiveColor{Light: "#8A8070", Dark: "#5A6054"},
		dim:    lipgloss.AdaptiveColor{Light: "#B8B0A0", Dark: "#3A4038"},
		sel:    lipgloss.AdaptiveColor{Light: "#4A6A48", Dark: "#B8D4A8"},
		spark:  lipgloss.AdaptiveColor{Light: "#6A7A58", Dark: "#8FBF88"},
		ground: lipgloss.AdaptiveColor{Light: "#3D5C3A", Dark: "#3D5C3A"},
	},
}

func (m *Model) pal() worldPalette {
	p, ok := palettes[m.world]
	if !ok {
		return palettes[kitty.Meadow]
	}
	return p
}

func (p worldPalette) screenStyle() lipgloss.Style {
	return lipgloss.NewStyle().Background(p.bg)
}

func (p worldPalette) kittyStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(p.kitty).Background(p.bg)
}

func (p worldPalette) timeStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(p.time).Background(p.bg).Faint(true)
}

func (p worldPalette) copyStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(p.copy).Background(p.bg).Italic(true)
}

func (p worldPalette) mutedStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(p.muted).Background(p.bg)
}

func (p worldPalette) dimStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(p.dim).Background(p.bg)
}

func (p worldPalette) selectStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(p.sel).Background(p.bg)
}

func (p worldPalette) sparkStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(p.spark).Background(p.bg)
}

func (p worldPalette) grassStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(p.ground).Background(p.bg).Faint(true)
}

func (p worldPalette) footerStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(p.dim).Background(p.bg)
}
