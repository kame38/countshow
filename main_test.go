package main

import (
	"context"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

func TestDates(t *testing.T) {
	zone := time.FixedZone("JST", 9*3600)
	now := time.Date(2026, 12, 31, 23, 59, 59, 0, zone)
	for args, want := range map[string]string{
		"--newyear": "2027-01-01", "--christmas": "2027-12-25", "--halloween": "2027-10-31",
		"--valentine": "2027-02-14", "--birthday 02-29": "2028-02-29", "--birthday 12-31": "2027-12-31",
		"--at 2026-12-31T15:00:00Z": "2027-01-01",
	} {
		p, err := parse(strings.Fields(args), now, io.Discard)
		if err != nil || p.target.Format("2006-01-02 15:04 -0700") != want+" 00:00 +0900" {
			t.Errorf("%s: %v %v", args, p.target, err)
		}
	}
	p, err := parse([]string{"-s", "--demo"}, now, io.Discard)
	if err != nil || !p.silent || p.target.Sub(now) != 5*time.Second || p.greeting != "HAPPY NEW YEAR 2027" {
		t.Fatal(p, err)
	}
}

func TestErrors(t *testing.T) {
	for _, args := range []string{"--newyear --christmas", "--birthday 02-30", "--in -1s", "--at=", "--at 2000-01-01T00:00:00Z", "--demo --in 5s", "--length 0 --demo", "--bad", "--demo=false"} {
		if _, err := parse(strings.Fields(args), time.Now(), io.Discard); err == nil {
			t.Error(args)
		}
	}
}

func TestFrames(t *testing.T) {
	for _, args := range []string{"--newyear", "--valentine", "--halloween", "--birthday 06-01", "--christmas", "--demo"} {
		p, err := parse(strings.Fields(args), time.Now(), io.Discard)
		if err != nil {
			t.Fatal(err)
		}
		var c canvas
		for _, w := range []int{1, 15, 38, 80, 240} {
			c.reset(w, w/3+1)
			c.count(p, 25*time.Hour)
			c.reset(w, w/3+1)
			c.count(p, time.Millisecond)
			for _, v := range []float64{0, .45, 2.7, 11.95} {
				c.reset(w, w/3+1)
				c.show(p, v)
				if w >= 38 && !strings.Contains(c.ansi(false), p.greeting) {
					t.Errorf("missing %s", p.greeting)
				}
			}
		}
	}
}

func TestSilentCancel(t *testing.T) {
	p, err := parse([]string{"--newyear", "-s"}, time.Now(), io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.CreateTemp(t.TempDir(), "log")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	run(ctx, p, f)
	if n, err := f.Seek(0, io.SeekEnd); err != nil || n != 0 {
		t.Fatal(n, err)
	}
}

func TestEventAnimations(t *testing.T) {
	for args, motifs := range map[string][]string{
		"--newyear":        {"^", "|"},
		"--christmas":      {"| |", "/o + o", "*"},
		"--halloween":      {"V-V-V", "^v^"},
		"--valentine":      {"*************", "<3"},
		"--birthday 07-15": {"|o~o~o~o~o|", "(_)"},
	} {
		p, err := parse(strings.Fields(args), time.Now(), io.Discard)
		if err != nil {
			t.Fatal(err)
		}
		var c canvas
		c.reset(79, 23)
		c.show(p, .2)
		frame := c.ansi(false)
		for _, motif := range motifs {
			if !strings.Contains(frame, motif) {
				t.Errorf("%s missing %q", args, motif)
			}
		}
		c.reset(79, 23)
		c.show(p, 1.6)
		if frame == c.ansi(false) {
			t.Errorf("%s does not move", args)
		}
	}
}

func TestLiveClock(t *testing.T) {
	now := time.Date(2026, 12, 31, 23, 59, 59, 0, time.FixedZone("JST", 9*3600))
	for _, args := range []string{"--newyear", "--christmas", "--birthday 07-15", "--valentine", "--halloween"} {
		p, err := parse(strings.Fields(args), now, io.Discard)
		if err != nil {
			t.Fatal(err)
		}
		var c canvas
		for i, stamp := range []string{"2026-12-31  23:59:59", "2027-01-01  00:00:00", "2027-01-01  00:00:01"} {
			c.reset(79, 23)
			c.frame(p, time.Duration(max(1-i, 0))*time.Second, float64(i), now.Add(time.Duration(i)*time.Second))
			frame := c.ansi(false)
			if !strings.Contains(frame, "LOCAL   "+stamp+"   UTC+09:00") {
				t.Errorf("%s missing clock %s", args, stamp)
			}
			if i > 0 && !strings.Contains(frame, p.greeting) {
				t.Errorf("%s missing greeting", args)
			}
		}
	}
}
