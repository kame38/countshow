package main

import "math"

// Each scene has a central illustration and can use the surrounding sky or sea.
// The shared renderer adds the greeting and live clock after the scene.
var seasonalScenes = map[string]func(*canvas, int, float64){
	"lunarnewyear": (*canvas).lunarNewYear,
	"chopin":       (*canvas).chopin,
	"pi":           (*canvas).piDay,
	"404":          (*canvas).notFound,
	"earthday":     (*canvas).earthDay,
	"oceans":       (*canvas).oceans,
	"tanabata":     (*canvas).tanabata,
	"thanksgiving": (*canvas).thanksgiving,
	"halley":       (*canvas).halley,
}

// Wrap a nonnegative animation position to a column, row or frame index.
func wrap(pos float64, span int) int {
	return int(math.Mod(pos, float64(span)))
}

func (c *canvas) stars(t float64) {
	for i := 0; i < c.w/2; i++ {
		x, y := wrap(float64(i)*.618*float64(c.w), c.w), wrap(float64(i)*.414*float64(c.h), c.h)
		c.put(x, y, "...+*+"[wrap(t*2+float64(i), 6)], []int{94, 97, 93}[i%3])
	}
}

func (c *canvas) earthDay(top int, t float64) {
	c.stars(t)
	// Sample a scrolling map along circles of latitude.
	land := []string{
		"   ###  ##       #########     ",
		" #######     ##############   #",
		"  #####     ###  #####  ##     ",
		"     ##     #####   ##   #     ",
		"      ####    ###      #  ###  ",
		"       ##     ##         ###   ",
	}
	c.center(top, "     .----.     ", 96)
	for i, width := range []int{8, 12, 14, 14, 12, 8} {
		x, y := (c.w-width)/2, top+1+i
		c.put(x-1, y, "//||\\\\"[i], 96)
		c.put(x+width, y, "\\\\||//"[i], 96)
		for j := 0; j < width; j++ {
			angle := math.Asin(float64(2*j+1-width) / float64(width))
			longitude := t/8 + .5 + angle/(2*math.Pi)
			if land[i][wrap(longitude*float64(len(land[i])), len(land[i]))] == '#' {
				c.put(x+j, y, '#', 92)
			} else {
				c.put(x+j, y, '~', 94)
			}
		}
	}
	c.center(top+7, "     '----'     ", 96)
	a := t * 1.3
	c.line(c.w/2+int(14*math.Cos(a))-1, top+3+int(5*math.Sin(a)), "(o)", 97)
}

func (c *canvas) oceans(top int, t float64) {
	for i := 0; i < c.w/6; i++ {
		x := wrap(t*float64(5+i%4)+float64(i*31), c.w+5) - 5
		y := (i*7)%c.h + int(math.Round(math.Sin(t*2+float64(i))))
		if i%2 == 0 {
			c.line(x, y, "><o>", 93)
		} else {
			c.line(c.w-4-x, y, "<o><", 95)
		}
	}
	for i := 0; i < c.w/4; i++ {
		c.put(i*23%c.w, c.h-1-wrap(float64(i*13)+t*3, c.h), ".oO"[i%3], 96)
	}
	for i, row := range []string{
		`      .--------.       `,
		`    .'          \  \_/ `,
		`   /  o          \_/ / `,
		`  (___,             /  `,
		`   '---------------'   `,
	} {
		c.center(top+3+i, row, 96)
	}
	// Stagger two arcs of droplets from the blowhole.
	for i := 0; i < 6; i++ {
		age := math.Mod(t+float64(i)/8, 1.7)
		if age > 1 {
			continue
		}
		for _, dir := range []int{-1, 1} {
			c.put(c.w/2-2+dir*int(5*age), top+2-int(math.Round(12*age*(1-age))), '.', 97)
		}
	}
}

func (c *canvas) tanabata(top int, t float64) {
	c.stars(t)
	for i := 0; i < 3; i++ {
		x := wrap(t*16+float64(i*31), c.w+6) - 6
		c.line(x, wrap(t*3+float64(i*7), max(1, top+3)), "---*", 97)
	}
	// Two stars meet above the bridge once per cycle.
	d := int(math.Round(float64(min(14, max(0, c.w/2-4))) * (1 + math.Cos(t*1.3)) / 2))
	c.line(c.w/2-d-3, top+1, "<*>", 93)
	c.line(c.w/2+d+1, top+1, "<*>", 95)
	c.center(top+2, "    .-========-.    ", 94)
	c.center(top+3, "  .' / / / / /  '.  ", 94)
	// Paper wishes hang from both bamboo branches.
	for _, side := range []int{-1, 1} {
		x := c.w/2 + side*10
		for i := 0; i < 4; i++ {
			c.line(x-2, top+4+i, "\\ | /", 92)
			c.line(x-2, top+5+i, "  |  ", 92)
			x += side
		}
		for j := 0; j < 2; j++ {
			tx := c.w/2 + side*(6-j*4) + int(math.Round(math.Sin(3*t+float64(j))))
			ink := 93 + j + side
			for k := 0; k <= j; k++ {
				c.put(tx, top+4+k, '|', 97)
			}
			c.line(tx-1, top+5+j, "[=]", ink)
			c.line(tx-1, top+6+j, "[~]", ink)
		}
	}
}

func (c *canvas) lunarNewYear(top int, t float64) {
	c.fireworks(t)
	// Lanterns rise at different speeds, leaving the central lantern in view.
	for i := 0; i < c.w/8; i++ {
		x := wrap(.618*float64(i*c.w)+2*(1+math.Sin(t+float64(i))), c.w+4) - 4
		y := c.h - wrap(float64(i*11)+t*float64(2+i%3), c.h+3)
		c.line(x, y, "(=)", 91)
		c.put(x+1, y+1, '!', 93)
	}
	x := (c.w-17)/2 + int(math.Round(1.5*math.Sin(1.8*t)))
	for i, row := range []string{
		`        |        `,
		`     [=====]     `,
		`   .-=======-.   `,
		`  / (   |   ) \  `,
		` (  (   *   )  ) `,
		`  \ (   |   ) /  `,
		`   '-[=====]-'   `,
		`       |||       `,
	} {
		ink := 91
		if i < 2 || i > 5 {
			ink = 93
		}
		c.line(x, top+i, row, ink)
	}
	c.put(x+8, top+4, "*+o+"[wrap(t*4, 4)], 93)
}

func (c *canvas) chopin(top int, t float64) {
	// Decorative notes drift independently of the keyboard.
	for i := 0; i < c.w/5; i++ {
		x := wrap(.618*float64(c.w*i)+2*(1+math.Sin(t+float64(i))), c.w+3) - 3
		y := c.h - wrap(t*float64(2+i%3)+float64(11*i), c.h+3)
		ink := []int{95, 96, 93}[i%3]
		c.line(x, y-1, " |~", ink)
		c.line(x, y, "o|", ink)
	}
	for i, row := range []string{
		`    .----------.         `,
		`    |           '----.   `,
		`    |     CHOPIN      \  `,
		`  .-'-----------------'. `,
		`  | |#|#| |#|#|#| |#|#|| `,
		`  |_|_|_|_|_|_|_|_|_|_|| `,
		`    ||     |_|      ||   `,
		`    ||              ||   `,
	} {
		ink := 97
		if i == 2 {
			ink = 93
		}
		c.center(top+i, row, ink)
	}
	// Sweep a soft highlight across the polished case.
	c.put((c.w-25)/2+5+wrap(t*5, 16), top+3, '*', 93)
}

const piDigits = "3.1415926535897932384626433832795028841971693993751058209749445923078164062862089986280348253421170679"

func (c *canvas) piDay(top int, t float64) {
	for i := 0; i < c.w/4; i++ {
		y := wrap(float64(i*13)+t*float64(3+i%4), c.h+2)
		for k := 0; k < 3; k++ {
			c.put(i*4+1, y-k, piDigits[2+wrap(float64(i*7+k)+t*2, len(piDigits)-2)], []int{96, 94, 90}[k])
		}
	}
	for i, row := range []string{
		`   ################   `,
		`  #################   `,
		`      ###    ###      `,
		`      ###    ###      `,
		`     ###     ###      `,
		`    ###       ####    `,
	} {
		c.center(top+i, row, 93)
	}
	// Scroll a window along the digits without wrapping the decimal point.
	width := min(c.w, 36)
	if width >= 4 {
		offset := wrap(t*5, len(piDigits)-width+1)
		c.center(top+7, piDigits[offset:offset+width], 97)
	}
}

func (c *canvas) notFound(top int, t float64) {
	for i := 0; i < c.w/6; i++ {
		x := wrap(float64(i*23)+t*float64(7+i%4), c.w+5) - 5
		c.line(x, (i*11)%c.h, "</>", 90)
	}
	for i, row := range []string{
		`  ##  ##   ####   ##  ##  `,
		`  ##  ##  ##  ##  ##  ##  `,
		`  ######  ##  ##  ######  `,
		`      ##  ##  ##      ##  `,
		`      ##   ####       ##  `,
	} {
		x, ink := (c.w-len(row))/2, 91
		if math.Mod(t+float64(i)*.05, 2.4) < .14 {
			x += 2
			ink = 96
		}
		c.line(x, top+i, row, ink)
	}
	const request = "> GET /tomorrow"
	n := min(len(request), wrap(t*9, 32)+2)
	c.line((c.w-len(request))/2, top+6, request[:n], 97)
	if wrap(t*3, 2) == 0 {
		c.put((c.w-len(request))/2+n, top+6, '_', 92)
	}
}

func (c *canvas) thanksgiving(top int, t float64) {
	for i := 0; i < c.w/4; i++ {
		phase := t*2 + float64(i)
		x := wrap(float64(i)*.618*float64(c.w)+3*(1+math.Sin(phase)), c.w)
		y := wrap(float64(i*11)+t*float64(2+i%3), c.h)
		c.put(x, y, "\\*/+"[wrap(phase, 4)], []int{91, 93, 92}[i%3])
	}
	for i, row := range []string{
		`      _   _   _      `,
		`   _(  )_( )_(  )_   `,
		`  (  \  .---.  /  )  `,
		` (  -- ( o o ) --  ) `,
		`  ( __  \ v /  __ )  `,
		`   (__ /     \ __)   `,
		`      (_______)      `,
		`       _/   \_       `,
	} {
		ink := 93
		if i < 6 {
			ink = []int{91, 93}[wrap(t*2+float64(i), 2)]
		}
		c.center(top+i, row, ink)
	}
	eyes := "( o o )"
	if math.Mod(t, 2.5) < .2 {
		eyes = "( - - )"
	}
	c.center(top+3, eyes, 97)
	c.center(top+4, "v", 91)
}

func (c *canvas) halley(top int, t float64) {
	c.stars(t)
	// A slow pass across the sky with a narrow ion tail and a curved dust tail.
	width := float64(c.w)
	phase := math.Mod(t/12, 1)
	x := int(width * (.16 + .8*phase))
	y := top + 2 + int(math.Round(13*(phase-.5)*(phase-.5)))
	for j := c.w / 2; j > 1; j-- {
		d := float64(j) / width
		col := 90
		if d < .26 {
			col = 94
		}
		if d < .12 {
			col = 96
		}
		px := x - j
		c.put(px, y-int(6*d), ".-~-"[wrap(t*8+float64(j), 4)], col)
		c.put(px, y+int(16*d*d), "..+:"[wrap(t*9+float64(j), 4)], col)
		if j%3 == wrap(t*9, 3) {
			c.put(px, y+1+int(20*d*d), '.', 93)
		}
	}
	c.line(x-2, y, "-(@)", 97)
	c.put(x, y-1, '+', 96)
	c.put(x, y+1, '+', 96)
}
