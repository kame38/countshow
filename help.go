package main

import (
	_ "embed"
	"fmt"
	"io"
	"strings"
)

//go:embed LICENSE
var licenseText string

type option struct {
	name, value, description, example string
}

var options = []option{
	{"newyear", "", "Jan 1   Fireworks", "--newyear -s"},
	{"valentine", "", "Feb 14  Floating hearts", "--valentine --in 5s"},
	{"halloween", "", "Oct 31  Pumpkin and bats", "--halloween --in 5s"},
	{"christmas", "", "Dec 25  Tree and snow", "--christmas --in 5s"},
	{"birthday", "", "Cake and balloons (requires --at MM/DD)", "--birthday --at 07/15 10:00"},
	{"in", "DURATION", "Delay (30s, 2m, 1h or 0 for now)", "--in 30s"},
	{"at", "DATE", "Birthday MM/DD [HH:MM[:SS]] or an RFC3339 timestamp", "--at 2030-01-01T00:00:00+09:00"},
	{"show-target", "", "Show the scheduled local date and time", "--newyear --show-target"},
	{"s", "", "Silent wait (background popup on local macOS terminals)", "--newyear -s"},
	{"length", "DURATION", "Animation duration (default 12s)", "--in 5s --length 20s"},
	{"plain", "", "Print text without animation", "--in 30s --plain"},
	{"help", "", "Show help or look up an option", "help birthday"},
	{"version", "", "Print version", "--version"},
	{"license", "", "Print MIT license", "--license"},
}

func (o option) flag() string {
	if o.name == "s" {
		return "-s"
	}
	return "--" + o.name
}

func (o option) line(w io.Writer) {
	label := o.flag()
	if o.name == "help" {
		label = "-h, --help"
	}
	fmt.Fprintf(w, "  %-20s %s\n", strings.TrimSpace(label+" "+o.value), o.description)
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "Try it now", "  countshow --in 5s")
	fmt.Fprintln(w, "countshow [EVENT] [--in DURATION | --at DATE] [--show-target] [-s]")
	for _, o := range options {
		switch o.name {
		case "newyear":
			fmt.Fprintln(w, "\nEvents")
		case "in":
			fmt.Fprintln(w, "\nSchedule (choose one)")
		case "show-target":
			fmt.Fprintln(w, "\nOptions")
		}
		o.line(w)
	}
	fmt.Fprintln(w, "\n  countshow --newyear -s\n  countshow --birthday --at 07/15 10:00\n  countshow help christmas")
}

func topic(w io.Writer, name string) error {
	for _, o := range options {
		if name == o.name {
			o.line(w)
			if name == "birthday" {
				fmt.Fprintln(w, "  Use --at MM/DD [HH:MM[:SS]] for the next local occurrence.")
				fmt.Fprintln(w, "  countshow --birthday --at 07/15")
				fmt.Fprintln(w, "  countshow "+o.example)
				fmt.Fprintln(w, "  countshow --birthday --at 07/15 10:00:30")
				return nil
			}
			if name == "s" {
				fmt.Fprintln(w, "  On macOS, use the printed command to cancel before the event.")
				fmt.Fprintln(w, "  Plain output, SSH and redirected streams keep the wait in the foreground.")
			}
			fmt.Fprintln(w, "  countshow "+o.example)
			return nil
		}
	}
	return unknown(name)
}

// Adjacent transpositions, insertions, deletions and substitutions each cost one.
func distance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	var older []int
	for i := 1; i <= len(a); i++ {
		row := make([]int, len(b)+1)
		row[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			row[j] = min(prev[j]+1, row[j-1]+1, prev[j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				row[j] = min(row[j], older[j-2]+1)
			}
		}
		older, prev = prev, row
	}
	return prev[len(b)]
}

func unknown(raw string) error {
	name, _, _ := strings.Cut(strings.TrimLeft(raw, "-"), "=")
	name = strings.ToLower(name)
	msg := fmt.Sprintf("Unknown option %q.", raw)
	best := 3
	var matches []string
	for _, o := range options {
		if len(name) > len(o.name)+2 || name == "" {
			continue
		}
		score := distance(name, o.name)
		if len(name) >= 2 && strings.HasPrefix(o.name, name) {
			score = min(score, 1)
		}
		if score > min(2, len(name)/2) || score > best {
			continue
		}
		if score < best {
			best = score
			matches = nil
		}
		matches = append(matches, o.flag())
	}
	if len(matches) > 0 {
		msg += fmt.Sprintf("\nDid you mean %s?", strings.Join(matches, ", "))
	}
	return fmt.Errorf("%s", msg)
}
