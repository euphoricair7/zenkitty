package kitty

import (
	"strings"
	"testing"
)

func TestSceneStableHeight(t *testing.T) {
	for _, world := range AllWorlds() {
		first := Compose(Idle, world, 0)
		hSky := strings.Count(first.Sky, "\n")
		hCat := strings.Count(first.Cat, "\n")
		hGround := strings.Count(first.Ground, "\n")
		for mood := Idle; mood <= Done; mood++ {
			for i := 0; i < 24; i++ {
				s := Compose(mood, world, i)
				if strings.Count(s.Sky, "\n") != hSky {
					t.Fatalf("%s sky height mood %d tick %d", world, mood, i)
				}
				if strings.Count(s.Cat, "\n") != hCat {
					t.Fatalf("%s cat height mood %d tick %d", world, mood, i)
				}
				if strings.Count(s.Ground, "\n") != hGround {
					t.Fatalf("%s ground height mood %d tick %d", world, mood, i)
				}
				if !strings.Contains(s.Cat, `/\_/\`) && !strings.Contains(s.Cat, `/‾_/\`) {
					t.Fatalf("%s missing ears mood %d tick %d\n%s", world, mood, i, s.Cat)
				}
			}
		}
	}
}

func TestFallingSceneHasCloudSeat(t *testing.T) {
	first := ComposeFalling(Meadow, 0)
	hSky := strings.Count(first.Sky, "\n")
	if hSky < 5 {
		t.Fatalf("sky too short: %d", hSky)
	}
	for _, world := range AllWorlds() {
		for i := 0; i < FallTicks; i++ {
			s := ComposeFalling(world, i)
			if strings.Count(s.Sky, "\n") != hSky {
				t.Fatalf("%s falling sky height tick %d", world, i)
			}
			if !strings.Contains(s.Cat, "~~~~") {
				t.Fatalf("%s missing cloud seat tick %d\n%s", world, i, s.Cat)
			}
			if !strings.Contains(s.Cat, `/\_/\`) && !strings.Contains(s.Cat, `/‾_/\`) {
				t.Fatalf("%s missing ears tick %d\n%s", world, i, s.Cat)
			}
		}
	}
}

func TestBeachHasSnorkel(t *testing.T) {
	s := Compose(Present, Beach, 0)
	if !strings.Contains(s.Cat, "~") {
		t.Fatalf("expected snorkel:\n%s", s.Cat)
	}
}

func TestSpaceHasHelmet(t *testing.T) {
	s := Compose(Present, Space, 0)
	if !strings.Contains(s.Cat, ".___.") {
		t.Fatalf("expected helmet:\n%s", s.Cat)
	}
}
