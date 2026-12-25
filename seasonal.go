package main

import "math"

// Each scene has a central illustration and can use the surrounding sky or sea.
// The shared renderer adds the greeting and live clock after the scene.
var seasonalScenes = map[string]func(*canvas, int, float64){
	"sakura":    (*canvas).sakura,
	"earthday":  (*canvas).earthDay,
	"koinobori": (*canvas).koinobori,
	"oceans":    (*canvas).oceans,
	"tanabata":  (*canvas).tanabata,
	"catday":    (*canvas).catDay,
	"pirate":    (*canvas).pirate,
	"origami":   (*canvas).origami,
}

// Wrap a nonnegative animation position to a column, row or frame index.
func wrap(pos float64, span int) int {
	return int(math.Mod(pos, float64(span)))
}

func (c *canvas) sakura(top int, t float64) {
	for i := 0; i < c.w/2; i++ {
		phase := t*1.7 + float64(i)
		x := wrap(float64(i)*.618*float64(c.w)+t*3+4*(1+math.Sin(phase)), c.w)
		y := wrap(float64(i)*.414*float64(c.h)+t*float64(2+i%3), c.h)
		c.put(x, y, ".',*"[wrap(phase*2.3, 4)], []int{95, 97, 91}[i%3])
	}
	for i, row := range []string{
		`       .-**-._       `,
		`   .-*( *  *  )*-.   `,
		`  (*  *  * . *  * )  `,
		` ( *  * \  | / * * ) `,
		`  '-**-..\ |/.-**-'  `,
		`         \ /         `,
		`         | |         `,
		`     ___/   \___     `,
	} {
		ink := 93
		if i < 5 {
			ink = 95
		}
		c.center(top+i, row, ink)
		for j, ch := range row {
			if ch == '*' {
				c.put((c.w-len(row))/2+j, top+i, '*', []int{95, 91, 97, 95}[wrap(t*2+float64(i+j), 4)])
			}
		}
	}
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

func (c *canvas) koinobori(top int, t float64) {
	for i := 0; i < c.w/8; i++ {
		c.line(wrap(float64(i*31)+t*float64(9+i%4), c.w+5)-5, (7*i+1)%c.h, "--~", 96)
	}
	pole := c.w/2 - 10
	c.put(pole, top, 'O', 93)
	for y := 1; y < 8; y++ {
		c.put(pole, top+y, '|', 97)
	}
	for i, body := range []string{"-<O|)))))", "-<O|))))", "-<O|))"} {
		x, y := pole+1, top+1+3*i
		ink := []int{94, 91, 92}[i]
		c.line(x, y, body, ink)
		// Bend the last few scales together so the fin stays connected.
		x += len(body)
		switch math.Round(math.Sin(4*t - float64(i))) {
		case 1:
			c.line(x, y, "\\", ink)
			c.line(x+1, y+1, ")))><", ink)
		case -1:
			c.line(x, y, "/", ink)
			c.line(x+1, y-1, ")))><", ink)
		default:
			c.line(x, y, "))))><", ink)
		}
	}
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

func (c *canvas) catDay(top int, t float64) {
	x := c.w / 2
	eyes := "o   o"
	if math.Mod(t, 3.2) < .24 {
		eyes = "-   -"
	}
	for i, row := range []string{
		`   /\___/\   `,
		`  ( o   o )  `,
		`  =\  ^  /=  `,
		`    )---(    `,
		`   /     \   `,
		`  (  | |  )  `,
		`   '--'--'   `,
	} {
		c.center(top+i, row, 97)
	}
	c.line((c.w-13)/2+4, top+1, eyes, 92)
	c.center(top+3, ")-o-(", 91)
	tail := []string{`  /)`, `  ||`, `  \)`}[wrap(t*3, 3)]
	c.line(x+4, top+4, tail, 97)
	c.line(x+4, top+5, " /' ", 97)
	c.line(x+4, top+6, "-'  ", 97)
	dx := int(math.Round(float64(max(1, c.w/2-5)) * math.Sin(t*1.8)))
	ball := []string{`(/)`, `(-)`, `(\)`, `(|)`}[wrap(t*7, 4)]
	c.line(x+dx-4, top+7, "~--"+ball, 95)
}

func (c *canvas) pirate(top int, t float64) {
	for i := 0; i < c.w/12; i++ {
		x := wrap(t*5+float64(i*23), c.w+4) - 4
		c.line(x, (i*7)%max(1, top+3), []string{"\\_/", "-v-", "/_\\"}[wrap(t*4+float64(i), 3)], 97)
	}
	for i := 0; i < c.w; i++ {
		crest := math.Sin(float64(i)*.45 - t*3)
		c.put(i, top+7+int(math.Round(crest)), '~', 96)
		if crest < .5 {
			c.put(i, top+8+int(math.Round(crest)), '.', 94)
		}
	}
	bob := int(math.Round(.65 * math.Sin(t*3)))
	for i, row := range []string{
		`         |~~X>       `,
		`       / | \         `,
		`      /  |  \        `,
		`     /___|___\       `,
		`  ___    |    ___    `,
		`  \__o___o___o__/    `,
		`    '---------'      `,
	} {
		ink := 97
		if i == 0 {
			ink = 91
		} else if i >= 4 {
			ink = 93
		}
		c.center(top+i+bob, row, ink)
	}
}

func (c *canvas) origami(top int, t float64) {
	for i := 0; i < c.w/8; i++ {
		x := wrap(t*float64(7+i%4)+float64(i*37), c.w+8) - 8
		y := int(math.Round(2*math.Sin(t+float64(i)))) + (i*5)%c.h
		c.line(x, y, "..  -|>", palette[i%len(palette)])
	}
	// The neck and tail stay in place while the wing folds at the base.
	wings := [3][4]string{
		{"   /\\   ", "  /  \\  ", " / /\\ \\ ", "/_/__\\_\\"},
		{"        ", "   /\\   ", " / / \\  ", "/_/___\\\\"},
		{"        ", "        ", "  ____  ", " /____\\ "},
	}
	x := (c.w - 24) / 2
	wing := int(math.Round(1 + math.Cos(t*3)))
	for i, row := range []string{
		`  ___                   `,
		` <__/\             __/| `,
		`    \ \___________/ /   `,
		`     \ \    /    / /    `,
		`      \ \  /   / /      `,
		`       \_\/___/ /       `,
	} {
		c.line(x, top+2+i, row, 97)
	}
	for i, line := range wings[wing] {
		c.line(x+8, top+i, line, 96)
	}
}
