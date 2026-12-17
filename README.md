# zenkitty

A terminal timer where a kitty wants you to focus.

zenkitty is a cat that sits with you. not a gadget. sit as long as you like, pause whenever, leave early, or stay past the bell. no streaks. no shame. no alarm.

the kitty is neon on a dark canvas. pick a place to sit. if you set a time, she falls through a wide sky when it lands, then asks if you want to stay.

## sit

```bash
go run ./cmd/zenkitty
```

or install it:

```bash
go install github.com/euphoricair7/zenkitty/cmd/zenkitty@latest
```

needs a truecolor terminal if you can. still readable without one.

## keys

- `enter` / `s` / `space` — start sitting
- `space` — pause, or come back
- `d` — how long (or leave it open)
- `e` — a place to sit
- `+` / `-` — a little more, a little less
- `n` — new sit
- `?` — a little note
- `q` — bye

if you pick a time, it is a soft until. the kitty gets sleepy near the end, then falls through the clouds and offers to stay a little longer. overtime is still a sit.

## places

- meadow (the usual)
- garden (something blooming)
- beach (salt and a snorkel)
- space (quiet, a visor)
- forest (the trees listen)

default is the meadow. change whenever with `e`.

## how long

- a little while (~15)
- a good stretch (~25)
- a deep dive (~50)
- until we're done (open)
- or type minutes

default is open. the clock counts up, and nobody rings.
