package main

import (
	"fmt"
	"math"
	"strings"
	"time"
)

type cell struct {
	ch  byte
	ink int
}
type canvas struct {
	w, h int
	buf  []cell
}

func (c *canvas) reset(w, h int) {
	c.w, c.h = w, h
	if cap(c.buf) < w*h {
		c.buf = make([]cell, w*h)
	} else {
		c.buf = c.buf[:w*h]
		clear(c.buf)
	}
}
func (c *canvas) put(x, y int, ch byte, ink int) {
	if x >= 0 && y >= 0 && x < c.w && y < c.h {
		c.buf[y*c.w+x] = cell{ch, ink}
	}
}
func (c *canvas) line(x, y int, s string, ink int) {
	for i := range s {
		c.put(x+i, y, s[i], ink)
	}
}
func (c *canvas) center(y int, s string, ink int) { c.line((c.w-len(s))/2, y, s, ink) }
func (c *canvas) ansi(color bool) string {
	var b strings.Builder
	b.WriteString("\033[H")
	ink := -1
	for y := 0; y < c.h; y++ {
		if y > 0 {
			b.WriteString("\r\n")
		}
		row := c.buf[y*c.w : (y+1)*c.w]
		for len(row) > 0 && row[len(row)-1].ch == 0 {
			row = row[:len(row)-1]
		}
		for _, v := range row {
			if v.ch == 0 {
				b.WriteByte(' ')
				continue
			}
			if color && ink != v.ink {
				ink = v.ink
				fmt.Fprintf(&b, "\033[%dm", ink)
			}
			b.WriteByte(v.ch)
		}
		b.WriteString("\033[K")
	}
	return b.String()
}

// Reserve the bottom row for the live clock. The scene shares the buffer
// but uses a shorter viewport, so fireworks cannot cover the time.
func (c *canvas) frame(p plan, remaining time.Duration, elapsed float64, now time.Time) {
	scene := *c
	if c.h >= 3 && c.w >= 8 {
		stamp := now.Format("15:04:05")
		if c.w >= 19 {
			stamp = now.Format("2006-01-02 15:04:05")
		}
		if c.w >= 40 {
			stamp = now.Format("LOCAL   2006-01-02  15:04:05   UTC-07:00")
		}
		c.center(c.h-1, stamp, 96)
		scene.h--
		if c.h >= 16 {
			scene.h--
		}
	}
	if remaining > 0 {
		scene.count(p, remaining)
	} else {
		scene.show(p, elapsed)
	}
}

var digits = []string{
	"75557", "26227", "71747", "71717", "55711", "74717", "74757", "71111", "75757", "75717",
}

// Round up so the countdown never reaches zero before the celebration.
func secondsLeft(d time.Duration) int {
	return int((d-1)/time.Second) + 1
}

func remainingTime(sec int) string {
	return fmt.Sprintf("%02d:%02d:%02d", sec/3600%24, sec/60%60, sec%60)
}

func dayLabel(sec int) string {
	switch days := sec / 86400; days {
	case 0:
		return ""
	case 1:
		return "1 Day and"
	default:
		return fmt.Sprintf("%d Days and", days)
	}
}

func (p plan) countdown(sec int) string {
	line := remainingTime(sec) + " until " + strings.ToUpper(p.name)
	if days := dayLabel(sec); days != "" {
		return days + "\n" + line
	}
	return line
}

func (p plan) targetLine() string {
	return p.target.Format("TARGET  2006-01-02 15:04:05")
}

// Each character occupies a fixed number of columns so the clock stays
// centered as the digits change. Colons use a narrower cell.
var doubleWidth = strings.NewReplacer("#", "##", " ", "  ")

var clockDigits = [10][7]string{
	{" #### ", "##  ##", "##  ##", "##  ##", "##  ##", "##  ##", " #### "},
	{"  ##  ", " ###  ", "  ##  ", "  ##  ", "  ##  ", "  ##  ", "######"},
	{" #### ", "##  ##", "    ##", "   ## ", "  ##  ", " ##   ", "######"},
	{"##### ", "    ##", "    ##", " #### ", "    ##", "    ##", "##### "},
	{"   ## ", "  ### ", " ## ##", "##  ##", "######", "    ##", "    ##"},
	{"######", "##    ", "##    ", "##### ", "    ##", "##  ##", " #### "},
	{" #### ", "##    ", "##    ", "##### ", "##  ##", "##  ##", " #### "},
	{"######", "    ##", "   ## ", "  ##  ", " ##   ", " ##   ", " ##   "},
	{" #### ", "##  ##", "##  ##", " #### ", "##  ##", "##  ##", " #### "},
	{" #### ", "##  ##", "##  ##", " #####", "    ##", "    ##", " #### "},
}

func (c *canvas) largeClock(sec int, name string) bool {
	clock, days := remainingTime(sec), dayLabel(sec)
	header := 0
	if days != "" {
		header = 2
	}
	width := 7*len(clock) - 4*strings.Count(clock, ":") - 1
	final := sec <= 10
	if final {
		if c.w < 8 || c.h < 9 {
			return false
		}
	} else if c.w < width || c.h < 10+header {
		return false
	}
	scale := 1
	if c.w >= 2*width && c.h >= 17+header {
		scale = 2
	}
	top := (c.h-(7*scale+3+header))/2 + header
	// Keep the event caption in place when the clock switches to seconds.
	captionY := min(c.h-1, top+7*scale+2)
	c.eventCaption(captionY, name)
	if final {
		c.finalSeconds(sec, captionY)
		return true
	}
	if days != "" {
		c.center(top-2, days, 97)
	}
	x := (c.w - width*scale) / 2
	for _, r := range clock {
		if r == ':' {
			for _, y := range []int{2, 4} {
				c.line(x, top+y*scale, strings.Repeat("*", 2*scale), 93)
			}
			x += 3 * scale
			continue
		}
		for y, row := range clockDigits[r-'0'] {
			ink := [...]int{97, 97, 96, 96, 96, 36, 36}[y]
			if scale == 2 {
				row = doubleWidth.Replace(row)
			}
			for j := 0; j < scale; j++ {
				c.line(x, top+y*scale+j, row, ink)
			}
		}
		x += 7 * scale
	}
	return true
}

func (c *canvas) eventCaption(y int, name string) {
	label := "until " + strings.ToUpper(name)
	decorated := "* " + label + " *"
	switch {
	case len(decorated) <= c.w:
		c.center(y, decorated, 93)
	case len(label) <= c.w:
		c.center(y, label, 93)
	case len(name) <= c.w:
		c.center(y, strings.ToUpper(name), 93)
	}
}

func (c *canvas) count(p plan, d time.Duration) {
	sec := secondsLeft(d)
	view := *c
	if p.showTarget && c.w >= len(p.targetLine()) && c.h >= 3 {
		view.h -= 2
		c.center(view.h+1, p.targetLine(), 90)
	}
	if view.largeClock(sec, p.name) {
		return
	}
	clock := remainingTime(sec)
	label := clock + " until " + strings.ToUpper(p.name)
	if len(label) > view.w {
		label = clock
	}
	mid := view.h / 2
	if days := dayLabel(sec); days != "" {
		if view.h < 2 {
			label = fmt.Sprintf("%dd %s", sec/86400, clock)
		} else {
			if len(days) > view.w {
				days = fmt.Sprintf("%dd", sec/86400)
			}
			view.center(mid-1, days, 97)
		}
	}
	view.center(mid, label, 96)
}

func (c *canvas) finalSeconds(sec, captionY int) {
	clock := fmt.Sprint(sec)
	sx := min(6, c.w/(4*len(clock)))
	sy := 1
	if c.h >= 19 {
		sy = 2
	}
	c.blockDigits(clock, captionY-5*sy-2, sx, sy, [5]int{97, 96, 96, 36, 36})
}

func (c *canvas) blockDigits(number string, top, sx, sy int, inks [5]int) {
	block := strings.Repeat("#", sx)
	left := (c.w - (4*len(number)-1)*sx) / 2
	for i, r := range number {
		if r == ' ' {
			continue
		}
		for y, mask := range digits[r-'0'] {
			for x := 0; x < 3; x++ {
				if int(mask-'0')&(4>>x) == 0 {
					continue
				}
				for j := 0; j < sy; j++ {
					c.line(left+(4*i+x)*sx, top+y*sy+j, block, inks[y])
				}
			}
		}
	}
}

var palette = []int{96, 93, 95, 92, 91, 94}

func (c *canvas) fireworks(t float64) {
	c.fireworkWaves(t, .64, palette)
}

func (c *canvas) fireworkWaves(t, interval float64, colors []int) {
	// Launch in overlapping waves. Each trail samples the same ballistic path.
	for k := int(t / interval); k >= 0; k-- {
		age := t - float64(k)*interval
		if age > 2.4 {
			break
		}
		x := float64(c.w) * (.17 + .66*math.Mod(.5+float64(k)*.618, 1))
		y := float64(c.h) * (.18 + .38*math.Mod(float64(k)*.43, 1))
		ink := colors[k%len(colors)]
		if age < .45 {
			h := int(y + (float64(c.h)-y)*math.Pow(1-age/.45, 2))
			c.put(int(x), h, '^', 97)
			c.put(int(x), h+1, '|', ink)
			c.put(int(x), h+2, ':', 90)
			continue
		}
		age -= .45
		for i := 0; i < 42; i++ {
			a := float64(i)*2.4 + float64(k)
			speed := float64(min(c.h, c.w/2)) * (.19 + .055*float64(i%5))
			for j := 2; j >= 0; j-- {
				u := age - .045*float64(j)
				if u < 0 || u > 1.25+.16*float64(i%5) {
					continue
				}
				r := speed * (1 - math.Exp(-2*u))
				px := int(x + 2*math.Cos(a)*r)
				py := int(y + math.Sin(a)*r + float64(c.h)*.14*u*u)
				ch, col := byte('.'), 90
				if j == 0 {
					ch = "*+o."[min(3, int(u*2.3))]
					col = ink
					if i%6 == 0 {
						col = 97
					}
				}
				c.put(px, py, ch, col)
			}
		}
	}
}

type theme struct {
	art    []string
	flakes string
	ink    int
	up     bool
}

var themes = map[string]theme{
	"christmas": {[]string{"      *      ", "     /o\\     ", "    /_*_\\    ", "   /o + o\\   ", "  /__o_*__\\  ", " / *  o  + \\ ", "/___________\\", "     | |     "}, "*+.", 92, false},
	"valentine": {[]string{"  ***   ***  ", " ***** ***** ", "*************", " *********** ", "   *******   ", "     ***     ", "      *      "}, "<3", 91, true},
	"halloween": {[]string{"       _/     ", "   .-~~~~~-.  ", "  /  ^   ^  \\ ", " (     A     )", "  \\  V-V-V  / ", "   '-.___.-'  "}, "", 93, true},
	"birthday":  {[]string{"   *  *  *   ", "   |  |  |   ", " .-~~~~~~~-. ", " |o~o~o~o~o| ", " |=========| ", " |_________| "}, "(_)", 95, true},
}

func (c *canvas) show(p plan, t float64) {
	mid := c.h / 2
	y := mid
	if style, ok := themes[p.name]; ok {
		count := c.w / 3
		if p.name == "halloween" || p.name == "birthday" {
			count = max(1, c.w/7)
		}
		for i := 0; i < count; i++ {
			h := int(math.Mod(float64(i*37)+t*float64(3+i%5), float64(c.h+3)))
			if style.up {
				h = c.h - h
			}
			x := (i*47+i*i*2)%c.w + int(3*math.Sin(t+float64(i)))
			col := palette[i%len(palette)]
			s := style.flakes
			switch p.name {
			case "christmas":
				s = s[i%3 : i%3+1]
				col = 97
			case "birthday":
				c.line(x, h-1, ".-.", col)
				c.put(x+1, h+1, 'v', col)
				c.put(x+1, h+2, '|', col)
			case "valentine":
				col = 91 + i%2*4
			case "halloween":
				// Stagger the bats' wingbeats and alternate their flight direction.
				phase := int(t*6) + i
				s = []string{"\\^v^/", "-^v^-", "/^v^\\"}[phase%3]
				x = int(math.Mod(float64(i*31)+t*float64(6+i%4), float64(c.w+5))) - 5
				if i%2 == 0 {
					x = c.w - 5 - x
				}
				h = (i*7)%c.h + int(1.6*math.Sin(2*t+float64(i)))
				col = 94 + i%2
			}
			c.line(x, h, s, col)
		}
		if c.h >= len(style.art)+5 {
			start := (c.h - len(style.art) - 3) / 2
			y = start + len(style.art) + 1
			for i, s := range style.art {
				ink := style.ink
				if p.name == "valentine" && math.Mod(t, 1.2) < .2 {
					ink = 95
				}
				c.center(start+i, s, ink)
				for j, ch := range s {
					if ch == '*' && p.name != "valentine" {
						c.put((c.w-len(s))/2+j, start+i, '*', palette[(int(t*4)+j)%6])
					}
				}
			}
		}
	} else if p.name == "newyear" && p.target.Year()%10 == 0 {
		y = c.milestoneYear(p.target.Year(), t)
	} else if draw, ok := seasonalScenes[p.name]; ok {
		// Leave eight rows for the illustration and one above the greeting.
		top := (c.h - 12) / 2
		if c.h >= 12 {
			y = top + 10
		}
		draw(c, top, t)
	} else {
		c.fireworks(t)
	}
	msg := p.greeting
	if len(msg)+6 <= c.w && c.h > 4 {
		edge := "+" + strings.Repeat("-", len(msg)+4) + "+"
		c.center(y-1, edge, 93)
		c.center(y+1, edge, 93)
		msg = "|  " + msg + "  |"
	}
	c.center(y, msg, 97)
}
