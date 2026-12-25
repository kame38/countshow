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
		"--sakura": "2027-03-27", "--earthday": "2027-04-22", "--koinobori": "2027-05-05",
		"--oceans": "2027-06-08", "--tanabata": "2027-07-07", "--catday": "2027-08-08",
		"--pirate": "2027-09-19", "--origami": "2027-11-11",
		"--valentine": "2027-02-14", "--birthday --at 02/29": "2028-02-29", "--birthday --at 12/31": "2026-12-31",
		"--at 2026-12-31T15:00:00Z": "2027-01-01",
	} {
		p, err := parse(strings.Fields(args), now, io.Discard)
		if err != nil || p.target.Format("2006-01-02 15:04 -0700") != want+" 00:00 +0900" {
			t.Errorf("%s: %v %v", args, p.target, err)
		}
	}
	p, err := parse([]string{"--newyear", "-s"}, now, io.Discard)
	if err != nil || !p.silent || p.target.Sub(now) != time.Second || p.greeting != "HAPPY NEW YEAR 2027" {
		t.Fatal(p, err)
	}
}

func TestErrors(t *testing.T) {
	for _, args := range []string{"--newyear --christmas", "--birthday --at 02/30", "--in 5s", "--at=", "--at 2000-01-01T00:00:00Z", "--newyear --in 0", "help in", "--length 0 --newyear", "--bad", "--demo"} {
		if _, err := parse(strings.Fields(args), time.Now(), io.Discard); err == nil {
			t.Error(args)
		}
	}
}

func eventCommands(extra ...string) []string {
	for _, e := range events {
		extra = append(extra, "--"+e.name)
	}
	return extra
}

func TestMonthlyEvents(t *testing.T) {
	zone := time.FixedZone("JST", 9*3600)
	covered := map[time.Month]bool{}
	for _, e := range events {
		covered[e.month] = true
		midnight := time.Date(2027, e.month, e.day, 0, 0, 0, 0, zone)
		for _, elapsed := range []time.Duration{-time.Second, 0, 24*time.Hour - time.Second, 24 * time.Hour} {
			now := midnight.Add(elapsed)
			want := midnight
			if elapsed >= 24*time.Hour {
				want = midnight.AddDate(1, 0, 0)
			}
			p, err := parse([]string{"--" + e.name, "-s"}, now, io.Discard)
			if err != nil || !p.silent || p.name != e.name || !p.target.Equal(want) {
				t.Errorf("%s at %v: got %v, %v, want %v", e.name, now, p.target, err, want)
			}
		}
	}
	for m := time.January; m <= time.December; m++ {
		if !covered[m] {
			t.Errorf("no event in %s", m)
		}
	}
}

func TestFrames(t *testing.T) {
	for _, args := range eventCommands("--birthday --at 06/01", "--at 2026-01-01T00:00:00Z") {
		p, err := parse(strings.Fields(args), time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), io.Discard)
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
		"--newyear":             {"^", "|"},
		"--sakura":              {"-**-", "___/   \\___"},
		"--earthday":            {".----.", "(o)", "#", "~"},
		"--koinobori":           {"-<O|", ")))><"},
		"--oceans":              {"(___,", "><o>"},
		"--tanabata":            {"<*>", "[=]", "[~]"},
		"--catday":              {"/\\___/\\", ")-o-(", "~--"},
		"--pirate":              {"|~~X>", "o___o___o", "~~~"},
		"--origami":             {"<__/\\", "-|>"},
		"--christmas":           {"| |", "/o + o", "*"},
		"--halloween":           {"V-V-V", "^v^"},
		"--valentine":           {"*************", "<3"},
		"--birthday --at 07/15": {"|o~o~o~o~o|", "(_)"},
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
	for _, args := range eventCommands("--birthday --at 07/15") {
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

func TestCountdown(t *testing.T) {
	now := time.Date(2026, 12, 25, 1, 2, 3, 0, time.FixedZone("JST", 9*3600))
	p, err := parse([]string{"--newyear"}, now, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		left time.Duration
		want string
	}{
		{100 * 24 * time.Hour, "100 Days and\n00:00:00 until NEWYEAR"},
		{p.target.Sub(now), "6 Days and\n22:57:57 until NEWYEAR"},
		{24 * time.Hour, "1 Day and\n00:00:00 until NEWYEAR"},
		{24*time.Hour - time.Second, "23:59:59 until NEWYEAR"},
		{11 * time.Second, "00:00:11 until NEWYEAR"},
		{10 * time.Second, "00:00:10 until NEWYEAR"},
		{time.Millisecond, "00:00:01 until NEWYEAR"},
	} {
		var c canvas
		c.reset(79, 24)
		c.frame(p, tc.left, 0, now)
		frame := c.ansi(false)
		if got := p.countdown(secondsLeft(tc.left)); got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
		for _, want := range []string{"until NEWYEAR", "####", "LOCAL"} {
			if !strings.Contains(frame, want) {
				t.Errorf("missing %q at %s", want, tc.left)
			}
		}
		hasBar := strings.Contains(frame, "....") || strings.Contains(frame, "====")
		if strings.Contains(frame, "TARGET") || hasBar {
			t.Errorf("unexpected target or progress bar at %s", tc.left)
		}
	}
}

func TestShowTarget(t *testing.T) {
	now := time.Date(2026, 12, 31, 23, 59, 55, 0, time.FixedZone("JST", 9*3600))
	p, err := parse([]string{"--birthday", "--at", "01/01", "--show-target"}, now, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	var c canvas
	c.reset(79, 24)
	c.frame(p, p.target.Sub(now), 0, now)
	frame := c.ansi(false)
	for _, want := range []string{"* until BIRTHDAY *", "TARGET  2027-01-01 00:00:00", "LOCAL   2026-12-31  23:59:55"} {
		if !strings.Contains(frame, want) {
			t.Errorf("missing %q in %q", want, frame)
		}
	}
	c.reset(15, 7)
	c.frame(p, p.target.Sub(now), 0, now)
	frame = c.ansi(false)
	if !strings.Contains(frame, "00:00:05") || !strings.Contains(frame, "23:59:55") || strings.Contains(frame, "TARGET") {
		t.Errorf("unexpected compact countdown: %q", frame)
	}
}

func TestLargeClock(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	p, err := parse([]string{"--halloween", "--show-target"}, now, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	d := (309*24+21)*time.Hour + 56*time.Minute + 15*time.Second
	var c canvas
	for width, dots := range map[int]int{79: 8, 160: 16} {
		c.reset(width, 24)
		c.frame(p, d, 0, now)
		frame := c.ansi(false)
		for _, want := range []string{"309 Days and", "* until HALLOWEEN *", "TARGET", "LOCAL", "#####"} {
			if !strings.Contains(frame, want) {
				t.Errorf("missing %q at width %d", want, width)
			}
		}
		if strings.Count(frame, "*") != dots+2 {
			t.Errorf("missing separators at width %d", width)
		}
	}
	c.reset(40, 16)
	c.frame(p, d, 0, now)
	if !strings.Contains(c.ansi(false), "309 Days and") || !strings.Contains(c.ansi(false), "21:56:15 until HALLOWEEN") {
		t.Error("missing compact countdown")
	}
}

func TestBirthdaySchedule(t *testing.T) {
	zone := time.FixedZone("JST", 9*3600)
	now := time.Date(2026, 7, 15, 10, 0, 0, 0, zone)
	for args, want := range map[string]string{
		"--birthday --at 12/25 2:41":                  "2026-12-25 02:41:00",
		"--birthday --at 12/25 02:41":                 "2026-12-25 02:41:00",
		"--birthday --at 12/25 2:41:30 --show-target": "2026-12-25 02:41:30",
		"--birthday --at 07/15 0:00":                  "2026-07-15 00:00:00",
		"--birthday --at 07/15":                       "2026-07-15 00:00:00",
		"--birthday --at 7/15":                        "2026-07-15 00:00:00",
		"--birthday --at 7/15 10:00":                  "2026-07-15 10:00:00",
		"--birthday --at 7/15 2:41:30 --show-target":  "2026-07-15 02:41:30",
		"--at 2/29 12:45 --birthday -s":               "2028-02-29 12:45:00",
		"--birthday --at 07/15 10:00":                 "2026-07-15 10:00:00",
		"--birthday --at 07/15 10:00:30":              "2026-07-15 10:00:30",
		"--birthday --at 07/15 10:01 --show-target":   "2026-07-15 10:01:00",
		"--at 02/29 12:45 --birthday -s":              "2028-02-29 12:45:00",
	} {
		p, err := parse(strings.Fields(args), now, io.Discard)
		if err != nil || p.target.Location() != zone || p.target.Format(time.DateTime) != want || p.greeting != "HAPPY BIRTHDAY" {
			t.Errorf("%s: got %v, %v, want %s", args, p.target, err, want)
		}
	}
	for _, args := range []string{
		"--birthday", "--birthday 07-15", "--birthday --in 0", "--birthday --at 07-15",
		"--birthday --at 0/15", "--birthday --at 007/15", "--birthday --at 2/30",
		"--birthday --at 02/30", "--birthday --at 7/5", "--birthday --at 07/15 24:00",
		"--birthday --at 07/15 2:4", "--birthday --at 07/15 2:41:5",
		"--birthday --at 07/15 2:60", "--birthday --at 07/15 002:41",
		"--birthday --at 07/15 10:60", "--birthday --at 07/15 10:00:60",
		"--birthday --at 07/15 10:00 extra", "--birthday --at 07/15 --in 1s",
		"--newyear --at 07/15 10:00",
	} {
		if _, err := parse(strings.Fields(args), now, io.Discard); err == nil {
			t.Errorf("accepted invalid input %q", args)
		}
	}
}

func TestDayHeader(t *testing.T) {
	p := plan{event: events[0]}
	for _, width := range []int{35, 79, 159} {
		for d, want := range map[time.Duration]string{24 * time.Hour: "1 Day and", 48 * time.Hour: "2 Days and", 24*time.Hour - time.Second: ""} {
			var c canvas
			c.reset(width, 22)
			c.count(p, d)
			frame := c.ansi(false)
			if want == "" {
				if strings.Contains(frame, "Day") {
					t.Errorf("unexpected day header: %q", frame)
				}
				continue
			}
			first := strings.Index(frame, want)
			clock := strings.Index(frame, "#")
			if width < 47 {
				clock = strings.Index(frame, "00:00:00")
			}
			if first < 0 || clock < first || !strings.Contains(frame[first:clock], "\n") {
				t.Errorf("missing separate header at width %d: %q", width, frame)
			}
		}
	}
}

func TestCelebrateToday(t *testing.T) {
	zone := time.FixedZone("JST", 9*3600)
	for _, tc := range []struct {
		args string
		date string
		want string
	}{
		{"--newyear", "2027-01-01", "HAPPY NEW YEAR 2027"},
		{"--valentine", "2027-02-14", "HAPPY VALENTINE'S DAY"},
		{"--halloween", "2027-10-31", "HAPPY HALLOWEEN"},
		{"--christmas", "2027-12-25", "MERRY CHRISTMAS"},
		{"--birthday --at 02/29 10:00:30", "2028-02-29", "HAPPY BIRTHDAY"},
		{"--birthday --at 07/15 10:00 -s", "2027-07-15", "HAPPY BIRTHDAY"},
	} {
		now, err := time.ParseInLocation(time.DateTime, tc.date+" 23:59:59", zone)
		if err != nil {
			t.Fatal(err)
		}
		args := strings.Fields(tc.args)
		p, err := parse(args, now, io.Discard)
		if err != nil || p.target.After(now) || p.target.Format(time.DateOnly) != tc.date || p.greeting != tc.want {
			t.Errorf("%s on event day: %v, %q, %v", tc.args, p.target, p.greeting, err)
		}
		tomorrow := now.Add(time.Second)
		p, err = parse(args, tomorrow, io.Discard)
		if err != nil || !p.target.After(tomorrow) || p.target.Month() != now.Month() || p.target.Day() != now.Day() {
			t.Errorf("%s after midnight: %v, %v", tc.args, p.target, err)
		}
	}
}

func TestTimestampUsesLocalDay(t *testing.T) {
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.FixedZone("JST", 9*3600))
	for _, stamp := range []string{"2026-12-24T15:00:00Z", "2026-12-25T10:00:00+09:00"} {
		p, err := parse([]string{"--at", stamp}, now, io.Discard)
		if err != nil || p.target.After(now) || p.target.Day() != 25 {
			t.Errorf("expected immediate celebration for %s: %v, %v", stamp, p.target, err)
		}
	}
	if _, err := parse([]string{"--at", "2026-12-24T14:59:59Z"}, now, io.Discard); err == nil {
		t.Error("accepted a timestamp from yesterday")
	}
}

func TestFinalSeconds(t *testing.T) {
	now := time.Date(2026, 12, 31, 23, 59, 49, 0, time.UTC)
	for _, args := range eventCommands("--birthday --at 01/01", "--at 2027-01-01T00:00:00Z") {
		p, err := parse(strings.Fields(args), now, io.Discard)
		if err != nil {
			t.Fatal(err)
		}
		label := "* until " + strings.ToUpper(p.name) + " *"
		for _, size := range [][2]int{{79, 24}, {159, 36}, {20, 11}} {
			var c canvas
			var caption string
			var row int
			for sec := 11; sec > 0; sec-- {
				left := time.Duration(sec) * time.Second
				c.reset(size[0], size[1])
				c.frame(p, left, 0, p.target.Add(-left))
				frame := c.ansi(false)
				if strings.Contains(frame, "=") || strings.Contains(frame, "....") {
					t.Errorf("unexpected bar at %ds on %v", sec, size)
				}
				if sec == 11 && size[0] < 47 {
					continue // The compact clock has no separate caption.
				}
				if strings.Count(frame, label) != 1 || !strings.Contains(frame, "###") {
					t.Fatalf("missing digits or event caption for %s at %ds on %v", args, sec, size)
				}
				if sec <= 10 && strings.Contains(frame, remainingTime(sec)+" until") {
					t.Errorf("duplicate clock for %s at %ds on %v", args, sec, size)
				}
				lines := strings.Split(frame, "\n")
				if caption == "" {
					for i, line := range lines {
						if strings.Contains(line, label) {
							caption, row = line, i
						}
					}
				}
				if lines[row] != caption || !strings.Contains(strings.Join(lines[:row], ""), "###") {
					t.Errorf("caption moved or changed for %s at %ds on %v", args, sec, size)
				}
			}
		}
	}
}
