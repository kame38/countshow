package main

import (
	"fmt"
	"io"
	"strings"
	"testing"
	"time"
)

func TestUnixMilestone(t *testing.T) {
	instant := time.Date(2033, time.May, 18, 3, 33, 20, 0, time.UTC)
	for _, offset := range []int{-8, 0, 9} {
		zone := time.FixedZone("local", offset*3600)
		local := instant.In(zone)
		tomorrow := time.Date(local.Year(), local.Month(), local.Day()+1, 0, 0, 0, 0, zone)
		for _, now := range []time.Time{local.Add(-time.Second), local, tomorrow.Add(-time.Second)} {
			p, err := parse([]string{"--unix", "--show-target", "-s"}, now, io.Discard)
			if err != nil || !p.target.Equal(instant) || p.target.Location() != zone ||
				!p.silent || !p.showTarget || p.targetLine() != "TARGET  "+local.Format(time.DateTime) {
				t.Errorf("at %v: got %v, %v, want %v", now, p.target, err, local)
			}
		}
		if _, err := parse([]string{"--unix"}, tomorrow, io.Discard); err == nil {
			t.Errorf("accepted expired Unix milestone at %v", tomorrow)
		}
	}
}

func TestNewYearMilestones(t *testing.T) {
	zone := time.FixedZone("JST", 9*3600)
	for _, year := range []int{2029, 2030, 2040, 2100, 3000} {
		target := time.Date(year, 1, 1, 0, 0, 0, 0, zone)
		now := target.Add(-time.Second)
		p, err := parse([]string{"--newyear"}, now, io.Discard)
		if err != nil || !p.target.Equal(target) || p.greeting != fmt.Sprintf("HAPPY NEW YEAR %d", year) {
			t.Fatalf("wrong year at %v: %v, %v", now, p, err)
		}
		var c canvas
		c.reset(79, 23)
		c.frame(p, time.Second, 0, now)
		if frame := c.ansi(false); !strings.Contains(frame, "* until NEWYEAR *") || strings.Contains(frame, "WELCOME") {
			t.Errorf("countdown changed for %d", year)
		}
		for _, size := range [][2]int{{38, 13}, {38, 14}, {62, 19}, {79, 23}, {159, 36}} {
			c.reset(size[0], size[1])
			c.frame(p, 0, 1.6, target)
			frame := c.ansi(false)
			if !strings.Contains(frame, p.greeting) || !strings.Contains(frame, "00:00:00") {
				t.Fatalf("missing greeting or clock in %d at %v", year, size)
			}
			large := year%10 == 0 && size[1] >= 14
			if strings.Contains(frame, fmt.Sprintf("WELCOME TO THE %ds", year)) != large || strings.Contains(frame, "####") != large {
				t.Errorf("unexpected year display in %d at %v", year, size)
			}
			c.reset(size[0], size[1])
			c.frame(p, 0, 2.5, target)
			if frame == c.ansi(false) {
				t.Errorf("static background in %d at %v", year, size)
			}
		}
		// Golden fireworks use only white, gold and fading trails. The galaxy
		// takes precedence over both fireworks styles on a multiple of 1,000.
		c.reset(79, 23)
		c.show(p, 1.6)
		colors := c.ansi(true)
		if year == 2100 && (strings.Contains(colors, "\033[96m") || strings.Contains(colors, "\033[95m")) {
			t.Error("expected gold and white fireworks")
		}
		if year == 3000 && (!strings.Contains(colors, "\033[95m") || strings.Contains(c.ansi(false), "^")) {
			t.Error("expected a galaxy without launching rockets")
		}
	}
}
