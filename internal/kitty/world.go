package kitty

import (
	"strings"
	"unicode/utf8"
)

type World int

const (
	Meadow World = iota
	Garden
	Beach
	Space
	Forest
)

const FallTicks = 10

func AllWorlds() []World {
	return []World{Meadow, Garden, Beach, Space, Forest}
}

func (w World) String() string {
	switch w {
	case Garden:
		return "garden"
	case Beach:
		return "beach"
	case Space:
		return "space"
	case Forest:
		return "forest"
	default:
		return "meadow"
	}
}

func (w World) Label() string {
	switch w {
	case Garden:
		return "garden     (something blooming)"
	case Beach:
		return "beach      (salt and a snorkel)"
	case Space:
		return "space      (quiet, a visor)"
	case Forest:
		return "forest     (the trees listen)"
	default:
		return "meadow     (the usual)"
	}
}

func Costume(cat string, world World) string {
	switch world {
	case Beach:
		return stampFace(cat, "~")
	case Space:
		return helmet(cat)
	default:
		return cat
	}
}

func stampFace(cat, extra string) string {
	lines := strings.Split(cat, "\n")
	w := lineWidth(cat)
	for i, ln := range lines {
		if !strings.Contains(ln, "ω") {
			continue
		}
		trim := strings.TrimRight(ln, " ")
		next := trim + extra
		pad := w - utf8.RuneCountInString(next)
		if pad < 0 {
			pad = 0
			w = utf8.RuneCountInString(next)
		}
		lines[i] = next + strings.Repeat(" ", pad)
		for j, other := range lines {
			if j == i {
				continue
			}
			n := utf8.RuneCountInString(strings.TrimRight(other, " "))
			if n < w {
				lines[j] = strings.TrimRight(other, " ") + strings.Repeat(" ", w-n)
			}
		}
		break
	}
	return strings.Join(lines, "\n")
}

func helmet(cat string) string {
	w := lineWidth(cat)
	if w < 1 {
		w = 1
	}
	cap := centerArt(".___.", w)
	return cap + "\n" + padBlock(cat, w)
}

func centerArt(s string, w int) string {
	n := utf8.RuneCountInString(s)
	if n >= w {
		return s
	}
	left := (w - n) / 2
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", w-n-left)
}
