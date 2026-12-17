package kitty

import "strings"

type Scene struct {
	Sky    string
	Cat    string
	Ground string
}

type dot struct {
	x, y int
	ch   rune
}

func Compose(mood Mood, world World, tick int) Scene {
	cat := Costume(Frame(mood, tick), world)
	w := lineWidth(cat)
	if w < 18 {
		w = 18
		cat = padBlock(cat, w)
	}
	return Scene{
		Sky:    paint(w, 2, skyDots(mood, world, tick, w)),
		Cat:    cat,
		Ground: ground(mood, world, tick, w),
	}
}

func ComposeFalling(world World, tick int) Scene {
	cat := Costume(Frame(Done, tick), world)
	w := lineWidth(cat)
	if w < 22 {
		w = 22
		cat = padBlock(cat, w)
	}
	cat = cat + "\n" + centerArt("( ~~~~ )", w)
	skyH := 6
	return Scene{
		Sky:    paint(w, skyH, fallingClouds(tick, w, skyH)),
		Cat:    cat,
		Ground: fallingGround(tick, w),
	}
}

func skyDots(mood Mood, world World, tick, w int) []dot {
	switch world {
	case Garden:
		return gardenSky(mood, tick, w)
	case Beach:
		return beachSky(mood, tick, w)
	case Space:
		return spaceSky(mood, tick, w)
	case Forest:
		return forestSky(mood, tick, w)
	default:
		return meadowSky(mood, tick, w)
	}
}

func meadowSky(mood Mood, tick, w int) []dot {
	var dots []dot
	switch mood {
	case Napping:
		dots = append(dots, risingZ(tick, w)...)
	case Done:
		dots = append(dots, sparkle(tick, w)...)
		dots = append(dots, cloud(tick, w)...)
	case Winding:
		dots = append(dots, fireflies(tick, w, 2)...)
		dots = append(dots, risingZ(tick/2, w)...)
	case Settling:
		dots = append(dots, dust(tick, w)...)
	case Paused:
		dots = append(dots, fireflies(tick/2, w, 1)...)
	default:
		dots = append(dots, cloud(tick, w)...)
		dots = append(dots, fireflies(tick, w, 2)...)
		if mood == Idle && tick%18 < 7 {
			dots = append(dots, driftingLeaf(tick, w))
		}
	}
	return dots
}

func gardenSky(mood Mood, tick, w int) []dot {
	dots := []dot{
		{x: mod(tick+3, w), y: 0, ch: '*'},
		{x: mod(tick*2+8, w), y: 1, ch: '.'},
	}
	if mood != Napping && (tick+1)%5 != 0 {
		dots = append(dots, dot{x: mod(w/3+tick, w), y: tick % 2, ch: '*'})
	}
	if mood == Napping {
		dots = append(dots, risingZ(tick, w)...)
	}
	return dots
}

func beachSky(mood Mood, tick, w int) []dot {
	dots := []dot{
		{x: mod(tick/2, w), y: 0, ch: '\''},
		{x: mod(tick+5, w), y: 1, ch: '.'},
	}
	if mood == Napping {
		dots = append(dots, risingZ(tick, w)...)
	}
	if mood == Done {
		dots = append(dots, sparkle(tick, w)...)
	}
	return dots
}

func spaceSky(mood Mood, tick, w int) []dot {
	dots := []dot{
		{x: mod(tick*3, w), y: 0, ch: '*'},
		{x: mod(tick+7, w), y: 1, ch: '.'},
		{x: mod(w/2+tick*2, w), y: 0, ch: '+'},
		{x: mod(w/4+tick, w), y: 1, ch: '*'},
	}
	if (tick+2)%4 == 0 {
		dots = append(dots, dot{x: mod(3+tick*5, w), y: 0, ch: '.'})
	}
	if mood == Napping {
		dots = append(dots, risingZ(tick, w)...)
	}
	return dots
}

func forestSky(mood Mood, tick, w int) []dot {
	dots := []dot{
		{x: mod(tick/3, w), y: 0, ch: '\''},
		{x: mod(tick/3+w/2, w), y: 1, ch: '\''},
	}
	if mood == Idle && tick%20 < 6 {
		dots = append(dots, driftingLeaf(tick, w))
	}
	if mood == Napping {
		dots = append(dots, risingZ(tick, w)...)
	}
	return dots
}

func ground(mood Mood, world World, tick, w int) string {
	switch world {
	case Garden:
		return paint(w, 1, flowerDots(mood, tick, w)) + "\n" + bloom(tick, w)
	case Beach:
		return paint(w, 1, bubbleDots(mood, tick, w)) + "\n" + waves(tick, w)
	case Space:
		return paint(w, 1, sootDots(mood, tick, w)) + "\n" + starField(tick, w)
	case Forest:
		return paint(w, 1, mistDots(mood, tick, w)) + "\n" + bamboo(tick, w)
	default:
		soot := paint(w, 1, sootDots(mood, tick, w))
		return soot + "\n" + sway(tick, w)
	}
}

func flowerDots(mood Mood, tick, w int) []dot {
	if mood == Done {
		return nil
	}
	return []dot{
		{x: mod(2+tick, w), y: 0, ch: '*'},
		{x: mod(w/2+tick/2, w), y: 0, ch: '.'},
		{x: mod(w-3-tick, w), y: 0, ch: '*'},
	}
}

func bubbleDots(mood Mood, tick, w int) []dot {
	if mood == Done {
		return nil
	}
	return []dot{
		{x: mod(1+tick, w), y: 0, ch: 'o'},
		{x: mod(w-5-tick/2, w), y: 0, ch: '.'},
	}
}

func mistDots(mood Mood, tick, w int) []dot {
	if mood == Done {
		return nil
	}
	return []dot{
		{x: mod(tick/2, w), y: 0, ch: '\''},
		{x: mod(tick/2+w/3, w), y: 0, ch: '.'},
	}
}

func bloom(tick, w int) string {
	waves := []string{
		"* ,  *   , *  ,",
		" , *   * ,  * ,",
		"*  , * ,   *  ,",
		" ,  * , *  , *",
	}
	return tile(waves[tick%len(waves)], w)
}

func waves(tick, w int) string {
	src := []string{
		"~  ~~   ~  ~~  ~",
		" ~~  ~ ~~   ~ ~",
		"~ ~~  ~  ~~   ~",
		"  ~ ~~  ~  ~~ ~",
	}
	return tile(src[tick%len(src)], w)
}

func starField(tick, w int) string {
	src := []string{
		".  *    .  *   .",
		"  .   *    .  * ",
		"*    .  *     . ",
		" .  *     .  *  ",
	}
	return tile(src[tick%len(src)], w)
}

func bamboo(tick, w int) string {
	src := []string{
		"|  |/  |  |\\ |",
		"|/ |  |\\ |  |",
		"|  |\\ |  |/ |",
		"|\\ |  |/ |  |",
	}
	return tile(src[tick%len(src)], w)
}

func fallingClouds(tick, w, h int) []dot {
	var dots []dot
	shift := tick % (h + 3)
	for row := 0; row < h; row++ {
		y := (row + shift) % h
		x := mod(row*5+tick, w)
		dots = append(dots, dot{x: x, y: y, ch: '.'})
		dots = append(dots, dot{x: mod(x+1, w), y: y, ch: '\''})
		dots = append(dots, dot{x: mod(x+2, w), y: y, ch: '\''})
		dots = append(dots, dot{x: mod(x+3, w), y: y, ch: '.'})
		if row%2 == 0 {
			dots = append(dots, dot{x: mod(x+w/2, w), y: y, ch: '.'})
			dots = append(dots, dot{x: mod(x+w/2+1, w), y: y, ch: '\''})
		}
	}
	return dots
}

func fallingGround(tick, w int) string {
	if tick < FallTicks-3 {
		return strings.Repeat(" ", w) + "\n" + strings.Repeat(" ", w)
	}
	return strings.Repeat(" ", w) + "\n" + tile("~  ~~   ~  ~~  ~", w)
}

func cloud(tick, w int) []dot {
	x := mod(tick/3, w)
	return []dot{
		{x: x, y: 0, ch: '\''},
		{x: mod(x+w/2, w), y: 1, ch: '\''},
	}
}

func fireflies(tick, w, n int) []dot {
	chars := []rune{'.', '*', '.', '.'}
	var dots []dot
	for i := 0; i < n; i++ {
		if (tick+i*3)%4 == 0 {
			continue
		}
		x := mod(tick+i*9, w)
		y := (tick/3 + i) % 2
		dots = append(dots, dot{x: x, y: y, ch: chars[(tick+i)%len(chars)]})
	}
	return dots
}

func driftingLeaf(tick, w int) dot {
	x := mod(tick, w)
	y := (tick / 3) % 2
	return dot{x: x, y: y, ch: '*'}
}

func risingZ(tick, w int) []dot {
	x := w/2 + 4
	if x >= w {
		x = w - 3
	}
	phase := tick % 6
	var dots []dot
	switch phase {
	case 0, 1:
		dots = append(dots, dot{x: x, y: 1, ch: 'z'})
	case 2, 3:
		dots = append(dots, dot{x: x + 1, y: 0, ch: 'z'})
		dots = append(dots, dot{x: x, y: 1, ch: 'z'})
	default:
		dots = append(dots, dot{x: x + 2, y: 0, ch: 'Z'})
		dots = append(dots, dot{x: x, y: 1, ch: '.'})
	}
	return dots
}

func sparkle(tick, w int) []dot {
	return []dot{
		{x: mod(tick*2, w), y: 0, ch: '*'},
		{x: mod(tick*2+w/2, w), y: 1, ch: '·'},
		{x: mod(3+tick, w), y: 0, ch: '.'},
		{x: mod(w/3+tick/2, w), y: 1, ch: '*'},
	}
}

func dust(tick, w int) []dot {
	return []dot{
		{x: mod(2+tick, w), y: 1, ch: '.'},
		{x: mod(5+tick*2, w), y: 0, ch: '·'},
		{x: mod(w-4-tick, w), y: 1, ch: '.'},
	}
}

func sootDots(mood Mood, tick, w int) []dot {
	if mood == Done {
		return nil
	}
	path := []int{0, 1, 2, 2, 1, 0, 0, 1}
	bounce := path[tick%len(path)]
	left := 1 + bounce
	right := w - 4 - bounce
	if right < 0 {
		right = 0
	}
	ch := '.'
	if tick%8 < 2 {
		ch = '*'
	}
	return []dot{
		{x: left, y: 0, ch: ch},
		{x: right, y: 0, ch: '.'},
	}
}

func sway(tick, w int) string {
	waves := []string{
		"~  ~~   ~  ~~  ~",
		" ~~  ~  ~~   ~ ~",
		"~ ~~   ~~  ~  ~",
		"  ~  ~~  ~ ~~  ~",
	}
	return tile(waves[tick%len(waves)], w)
}

func tile(src string, w int) string {
	var b strings.Builder
	for utf8Len(b.String()) < w {
		b.WriteString(src)
		b.WriteByte(' ')
	}
	s := b.String()
	rs := []rune(s)
	if len(rs) < w {
		return s + strings.Repeat(" ", w-len(rs))
	}
	return string(rs[:w])
}

func paint(w, h int, dots []dot) string {
	cells := make([][]rune, h)
	for y := range cells {
		cells[y] = []rune(strings.Repeat(" ", w))
	}
	for _, d := range dots {
		if d.y >= 0 && d.y < h && d.x >= 0 && d.x < w {
			cells[d.y][d.x] = d.ch
		}
	}
	lines := make([]string, h)
	for y := range cells {
		lines[y] = string(cells[y])
	}
	return strings.Join(lines, "\n")
}

func padBlock(s string, w int) string {
	lines := strings.Split(s, "\n")
	for i, ln := range lines {
		n := utf8Len(ln)
		if n < w {
			lines[i] = ln + strings.Repeat(" ", w-n)
		}
	}
	return strings.Join(lines, "\n")
}

func utf8Len(s string) int {
	return len([]rune(s))
}

func mod(n, m int) int {
	if m <= 0 {
		return 0
	}
	n %= m
	if n < 0 {
		n += m
	}
	return n
}
