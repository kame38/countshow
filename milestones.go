package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Return the greeting row so the standard banner and local clock stay intact.
func (c *canvas) milestoneYear(year int, t float64) int {
	colors := palette
	switch {
	case year%1000 == 0:
		c.galaxy(t)
		colors = []int{94, 95, 96, 97}
	case year%100 == 0:
		colors = []int{93, 93, 97}
		c.fireworkWaves(t, .36, colors)
		c.meteors(t)
	default:
		c.fireworkWaves(t, .28, colors)
	}

	// A narrow terminal still gets the special background and year greeting.
	number := strconv.Itoa(year)
	width := 7*len(number) - 1
	if c.w < width || c.h < 13 {
		return c.h / 2
	}
	top := (c.h - 13) / 2
	scale := 1
	if c.w >= 100 {
		scale = 2
	}
	left := (c.w - width*scale) / 2
	padding := strings.Repeat(" ", width*scale+2)
	for y := 0; y < 7; y++ {
		c.line(left-1, top+y, padding, 97)
		for i, r := range number {
			row := clockDigits[r-'0'][y]
			if scale == 2 {
				row = doubleWidth.Replace(row)
			}
			ink := colors[wrap(t*2+float64(i), len(colors))]
			if wrap(t*6, 12) == y {
				ink = 97
			}
			c.line(left+7*i*scale, top+y, row, ink)
		}
	}
	c.center(top+8, fmt.Sprintf(" WELCOME TO THE %ds ", year), 93)
	return top + 11
}

func (c *canvas) meteors(t float64) {
	for i := 0; i < c.w/9; i++ {
		age := math.Mod(t*(.65+.05*float64(i%4))+.618*float64(i), 1)
		y := int(float64(c.h+4) * age)
		x := (i*37+c.h*2)%c.w + c.h - 2*y
		for j, ch := range "*+.." {
			c.put(x+2*j, y-j, byte(ch), []int{97, 93, 93, 90}[j])
		}
	}
}

func (c *canvas) galaxy(t float64) {
	c.stars(t)
	// Rotate four spiral arms. Near the center, stars orbit more quickly.
	radius := math.Hypot(float64(c.w)/4, float64(c.h)/2)
	for arm := 0; arm < 4; arm++ {
		for i := 1; i <= c.w; i++ {
			u := float64(i) / float64(c.w)
			a := float64(arm)*math.Pi/2 + u*5 + t/(1+u)
			r := u * radius
			x := c.w/2 + int(2*r*math.Cos(a))
			y := c.h/2 + int(r*math.Sin(a))
			c.put(x, y, "...+*"[wrap(t*3+float64(i), 5)], []int{96, 95, 94, 97}[arm])
		}
	}
}

func (c *canvas) unixClock(top int, t float64) {
	// Streams of bits frame the exact decimal timestamp.
	for x := 1; x < c.w; x += 3 {
		y := wrap(t*float64(4+x%7)+float64(x)*.618*float64(c.h), c.h+5)
		for j, ink := range []int{97, 92, 92, 96, 90} {
			c.put(x, y-j, "01"[wrap(t*5+float64(x+j), 2)], ink)
		}
	}
	if c.h < 12 {
		return
	}
	n := strconv.Itoa(unixSeconds)
	if c.w >= 53 {
		for i := len(n) - 3; i > 0; i -= 3 {
			n = n[:i] + " " + n[i:]
		}
	}
	width := 4*len(n) - 1
	c.center(top, " $ date +%s ", 92)
	if c.w < width {
		c.center(top+4, n, 97)
		return
	}
	sx := max(1, min(2, c.w/(width+2)))
	padding := strings.Repeat(" ", width*sx+2)
	for y := 0; y < 5; y++ {
		c.center(top+2+y, padding, 97)
	}
	c.blockDigits(n, top+2, sx, 1, [5]int{97, 92, 92, 92, 96})
	c.center(top+8, fmt.Sprintf(" 0x%X ", unixSeconds), 96)
}
