package copy

import (
	"math/rand/v2"

	"github.com/euphoricair7/zenkitty/internal/kitty"
)

type Picker struct {
	last map[kitty.Mood]string
}

func New() *Picker {
	return &Picker{last: map[kitty.Mood]string{}}
}

func (p *Picker) Line(mood kitty.Mood, world kitty.World) string {
	pool := pools[mood]
	if mood == kitty.Idle || mood == kitty.Present {
		if extra := worldMurmurs[world]; len(extra) > 0 && rand.IntN(3) == 0 {
			pool = append(append([]string{}, pool...), extra...)
		}
	}
	if mood == kitty.Settling {
		if extra := worldSettling[world]; len(extra) > 0 {
			pool = extra
		}
	}
	if len(pool) == 0 {
		return ""
	}
	choice := pool[rand.IntN(len(pool))]
	if len(pool) > 1 {
		for i := 0; i < 4 && choice == p.last[mood]; i++ {
			choice = pool[rand.IntN(len(pool))]
		}
	}
	p.last[mood] = choice
	return choice
}

func Falling() string {
	return falling[rand.IntN(len(falling))]
}

func Leave() string {
	return leave[rand.IntN(len(leave))]
}

var pools = map[kitty.Mood][]string{
	kitty.Idle: {
		"whenever you're ready",
		"no rush",
		"i'll be here",
	},
	kitty.Settling: {
		"ok. let's sit",
		"getting comfy",
		"here we go",
	},
	kitty.Present: {
		"",
		"",
		"",
		"",
		"",
		"",
		"mm",
		"still here",
	},
	kitty.Paused: {
		"taking a breath",
		"i'll keep the spot warm",
		"whenever you're back",
	},
	kitty.Napping: {
		"still here",
		"i'll nap too",
		"spot's warm",
	},
	kitty.Winding: {
		"almost there",
		"mm. winding down",
		"a little more",
	},
	kitty.Done: {
		"that was a good sit",
		"nice stretch",
		"that was a nice one",
	},
}

var worldMurmurs = map[kitty.World][]string{
	kitty.Meadow: {"the wind is soft today"},
	kitty.Garden: {"something is blooming", "a bee went by"},
	kitty.Beach:  {"salt in the air", "the water is patient"},
	kitty.Space:  {"quiet up here", "so many little lights"},
	kitty.Forest: {"the trees are listening", "mist in the needles"},
}

var worldSettling = map[kitty.World][]string{
	kitty.Meadow: {"ok. let's sit"},
	kitty.Garden: {"ok. among the flowers"},
	kitty.Beach:  {"ok. just the tide"},
	kitty.Space:  {"ok. visor down"},
	kitty.Forest: {"ok. the grove is still"},
}

var falling = []string{
	"the sky is wide",
	"down we go",
	"easy now",
}

var leave = []string{
	"see you",
	"spot'll be here",
	"until next time",
}
