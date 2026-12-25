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

func eventOptions() []option {
	var result []option
	for _, e := range events {
		description := fmt.Sprintf("%-7s %s", e.when.label, e.description)
		example := "--" + e.name
		if e.name == "newyear" {
			example += " -s"
		}
		result = append(result, option{name: e.name, description: description, example: example})
	}
	return result
}

var options = append(eventOptions(), []option{
	{"birthday", "", "Cake and balloons (requires --at M/DD)", "--birthday --at 07/15 10:00"},
	{"at", "DATE", "Birthday M/DD [H:MM[:SS]] or an RFC3339 timestamp", "--at 2030-01-01T00:00:00+09:00"},
	{"show-target", "", "Show the scheduled local date and time", "--newyear --show-target"},
	{"s", "", "Silent wait (background popup on local macOS terminals)", "--newyear -s"},
	{"length", "DURATION", "Animation duration (default 12s)", "--christmas --length 20s"},
	{"plain", "", "Print text without animation", "--newyear --plain"},
	{"help", "", "Show help or look up an option", "help birthday"},
	{"version", "", "Print version", "--version"},
	{"license", "", "Print MIT license", "--license"},
}...)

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
	fmt.Fprintln(w, "Try it now", "  countshow --newyear")
	fmt.Fprintln(w, "countshow [EVENT] [--at DATE] [--show-target] [-s]")
	for _, o := range options {
		switch o.name {
		case "newyear":
			fmt.Fprintln(w, "\nEvents")
		case "at":
			fmt.Fprintln(w, "\nSchedule")
		case "show-target":
			fmt.Fprintln(w, "\nOptions")
		}
		o.line(w)
	}
	fmt.Fprintln(w, "\nIf today's event time has passed, the celebration starts immediately.")
	fmt.Fprintln(w, "\n  countshow --newyear -s\n  countshow --birthday --at 07/15 10:00\n  countshow help christmas")
}

func topic(w io.Writer, name string) error {
	if name == "piday" {
		name = "pi"
	}
	for _, o := range options {
		if name == o.name {
			o.line(w)
			if name == "birthday" {
				fmt.Fprintln(w, "  Use --at M/DD [H:MM[:SS]] in local time. The default is midnight.")
				fmt.Fprintln(w, "  countshow --birthday --at 7/15")
				fmt.Fprintln(w, "  countshow "+o.example)
				fmt.Fprintln(w, "  countshow --birthday --at 7/15 9:30:15")
				return nil
			}
			switch name {
			case "newyear":
				fmt.Fprintln(w, "  Milestone years feature extra fireworks (2030), golden meteors (2100) or a galaxy (3000).")
			case "unix":
				fmt.Fprintln(w, "  May 18, 2033 at 03:33:20 UTC worldwide. Use --show-target for local time.")
			case "halley":
				fmt.Fprintln(w, "  One-time event at local midnight on July 28, 2061. The date is an estimate.")
			case "lunarnewyear":
				fmt.Fprintln(w, "  Uses the Chinese calendar at local midnight. Dates available for 2000-2100.")
			case "s":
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
