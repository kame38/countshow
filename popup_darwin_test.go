package main

import (
	"strings"
	"testing"
	"time"
)

func TestPopupFrame(t *testing.T) {
	var c canvas
	c.reset(62, 19)
	p := plan{event: event{name: "birthday", greeting: "HAPPY BIRTHDAY"}}
	c.frame(p, 0, 1.5, time.Now())
	for _, color := range []bool{true, false} {
		f := c.popupFrame(color)
		if !strings.Contains(f.Text, p.greeting) || !strings.Contains(f.Text, "LOCAL") || strings.Count(f.Text, "\n") != 18 {
			t.Fatalf("bad popup frame: %q", f.Text)
		}
		if len(f.Runs) == 0 || (!color && (len(f.Runs) != 1 || f.Runs[0][2] != 97)) {
			t.Errorf("unexpected colors: %v", f.Runs)
		}
		end := 0
		for _, run := range f.Runs {
			if run[0] < end || run[1] <= 0 || run[0]+run[1] > len(f.Text) || run[2] < 90 || run[2] > 97 {
				t.Errorf("invalid color range %v", run)
			}
			end = run[0] + run[1]
		}
	}
}
