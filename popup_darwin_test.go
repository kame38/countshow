package main

import (
	"io"
	"strings"
	"testing"
	"time"
)

func TestPopupFrame(t *testing.T) {
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, args := range eventCommands("--birthday --at 07/15") {
		p, err := parse(strings.Fields(args), now, io.Discard)
		if err != nil {
			t.Fatal(err)
		}
		var c canvas
		c.reset(62, 19)
		c.frame(p, 0, 1.5, now)
		t.Run(p.name, func(t *testing.T) { checkPopupFrame(t, &c, p.greeting) })
	}
}

func checkPopupFrame(t *testing.T, c *canvas, greeting string) {
	for _, color := range []bool{true, false} {
		f := c.popupFrame(color)
		if !strings.Contains(f.Text, greeting) || !strings.Contains(f.Text, "LOCAL") || strings.Count(f.Text, "\n") != 18 {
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
