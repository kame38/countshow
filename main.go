package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	"golang.org/x/term"
)

var version = "dev"

const workerStart = "COUNTSHOW_POPUP_START"

type event struct {
	name, greeting, description string
	month                       time.Month
	day                         int
}

var events = []event{
	{"newyear", "HAPPY NEW YEAR", "Fireworks", time.January, 1},
	{"valentine", "HAPPY VALENTINE'S DAY", "Floating hearts", time.February, 14},
	{"sakura", "HAPPY SAKURA DAY", "Cherry blossoms and drifting petals", time.March, 27},
	{"earthday", "HAPPY EARTH DAY", "Spinning globe and orbiting moon", time.April, 22},
	{"koinobori", "HAPPY CHILDREN'S DAY", "Children's Day carp streamers", time.May, 5},
	{"oceans", "HAPPY WORLD OCEANS DAY", "Whale and swimming fish", time.June, 8},
	{"tanabata", "HAPPY TANABATA", "Shooting stars and paper wishes", time.July, 7},
	{"catday", "HAPPY CAT DAY", "Blinking cat and a ball of yarn", time.August, 8},
	{"pirate", "AHOY, MATEY!", "Pirate ship on rolling waves", time.September, 19},
	{"halloween", "HAPPY HALLOWEEN", "Pumpkin and bats", time.October, 31},
	{"origami", "HAPPY ORIGAMI DAY", "Paper crane and gliding planes", time.November, 11},
	{"christmas", "MERRY CHRISTMAS", "Tree and snow", time.December, 25},
}

type plan struct {
	event
	target        time.Time
	silent, plain bool
	showTarget    bool
	length        time.Duration
}

// A scheduled time stays valid through the end of its local calendar day.
func todayOrLater(t, now time.Time) bool {
	return t.After(now) || (t.Year() == now.Year() && t.YearDay() == now.YearDay())
}

func (e event) next(now time.Time, hour, minute, second int) time.Time {
	for y := now.Year(); ; y++ {
		t := time.Date(y, e.month, e.day, hour, minute, second, 0, now.Location())
		if t.Month() == e.month && t.Day() == e.day && todayOrLater(t, now) {
			return t
		}
	}
}

const birthdayUsage = "--birthday requires --at M/DD [H:MM[:SS]]. Try countshow --birthday --at 07/15 9:30"

// Join an unquoted birthday time before flag parsing so options can follow it.
func joinDateTime(args []string) []string {
	for i, arg := range args {
		if (arg != "--at" && arg != "-at") || i+2 >= len(args) {
			continue
		}
		date, clock := args[i+1], args[i+2]
		if strings.Contains(date, "/") && strings.Contains(clock, ":") && !strings.HasPrefix(clock, "-") {
			result := append([]string(nil), args[:i+1]...)
			result = append(result, date+" "+clock)
			return append(result, args[i+3:]...)
		}
	}
	return args
}

func birthdayTarget(value string, now time.Time) (time.Time, error) {
	// Normalize single-digit months and hours before the strict local-time round trip.
	if len(value) >= 2 && value[1] == '/' {
		value = "0" + value
	}
	if date, clock, ok := strings.Cut(value, " "); ok && len(clock) >= 2 && clock[1] == ':' {
		value = date + " 0" + clock
	}
	for _, layout := range []string{"01/02", "01/02 15:04", "01/02 15:04:05"} {
		if len(value) != len(layout) {
			continue
		}
		t, err := time.Parse(layout, value)
		if err != nil {
			break
		}
		e := event{month: t.Month(), day: t.Day()}
		target := e.next(now, t.Hour(), t.Minute(), t.Second())
		if target.Format(layout) != value {
			return time.Time{}, errors.New("the requested birthday time does not exist in the local time zone")
		}
		return target, nil
	}
	return time.Time{}, errors.New(birthdayUsage)
}

func parse(args []string, now time.Time, out io.Writer) (plan, error) {
	var p plan
	f := flag.NewFlagSet("countshow", flag.ContinueOnError)
	// Keep flag's default diagnostics off stdout. The caller reports each error once.
	f.SetOutput(io.Discard)
	f.Usage = func() {}
	if len(args) > 0 && args[0] == "help" {
		switch len(args) {
		case 1:
			usage(out)
		case 2:
			if err := topic(out, strings.TrimLeft(args[1], "-")); err != nil {
				return p, err
			}
		default:
			return p, errors.New("countshow help [OPTION]")
		}
		return p, flag.ErrHelp
	}
	var chosen []event
	for _, e := range events {
		f.BoolFunc(e.name, fmt.Sprintf("%02d-%02d  %s", e.month, e.day, e.greeting), func(v string) error {
			if v != "true" {
				return errors.New("specify event without a value")
			}
			chosen = append(chosen, e)
			return nil
		})
	}
	f.BoolFunc("birthday", "cake and balloons (requires --at)", func(v string) error {
		if v != "true" {
			return errors.New(birthdayUsage)
		}
		chosen = append(chosen, event{name: "birthday", greeting: "HAPPY BIRTHDAY"})
		return nil
	})
	f.BoolVar(&p.silent, "s", false, "stay silent until the event")
	f.BoolVar(&p.plain, "plain", false, "disable terminal animation")
	f.DurationVar(&p.length, "length", 12*time.Second, "celebration duration")
	f.BoolVar(&p.showTarget, "show-target", false, "show the scheduled local date and time")
	var at string
	f.Func("at", "birthday date or RFC3339 timestamp", func(value string) error {
		if value == "" {
			return errors.New("expected a date")
		}
		at = value
		return nil
	})
	ver := f.Bool("version", false, "print version")
	license := f.Bool("license", false, "print MIT license")
	if err := f.Parse(joinDateTime(args)); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			usage(out)
			return p, err
		}
		if name, ok := strings.CutPrefix(err.Error(), "flag provided but not defined: -"); ok {
			return p, unknown("--" + name)
		}
		if len(chosen) == 1 && chosen[0].name == "birthday" && strings.HasSuffix(err.Error(), " -at") {
			return p, errors.New(birthdayUsage)
		}
		for _, o := range options {
			if o.value != "" && (strings.HasSuffix(err.Error(), " -"+o.name) || strings.Contains(err.Error(), "flag -"+o.name+":")) {
				return p, fmt.Errorf("%s expects %s. Try countshow %s", o.flag(), o.value, o.example)
			}
		}
		return p, err
	}
	if f.NArg() != 0 {
		if len(chosen) == 1 && chosen[0].name == "birthday" {
			return p, errors.New(birthdayUsage)
		}
		return p, unknown(f.Arg(0))
	}
	if *license {
		fmt.Fprint(out, licenseText)
		return p, flag.ErrHelp
	}
	if *ver {
		fmt.Fprintln(out, version)
		return p, flag.ErrHelp
	}
	if len(chosen) > 1 {
		return p, errors.New("choose one event flag, e.g. --newyear")
	}
	if p.length <= 0 {
		return p, errors.New("--length must be positive")
	}
	if len(chosen) == 1 {
		p.event = chosen[0]
	} else if at != "" {
		p.event = event{name: "party", greeting: "CELEBRATE!"}
	} else {
		usage(out)
		return p, flag.ErrHelp
	}
	switch {
	case p.name == "birthday":
		target, err := birthdayTarget(at, now)
		if err != nil {
			return p, err
		}
		p.target = target
	case at != "":
		t, err := time.Parse(time.RFC3339, at)
		if err != nil {
			return p, errors.New("--at needs an RFC3339 timestamp, e.g. 2030-01-01T00:00:00+09:00")
		}
		p.target = t.In(now.Location())
		if !todayOrLater(p.target, now) {
			return p, errors.New("--at must be today or later in local time")
		}
	default:
		p.target = p.next(now, 0, 0, 0)
	}
	if p.name == "newyear" {
		p.greeting += fmt.Sprintf(" %d", p.target.Year())
	}
	return p, nil
}

func timer(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

func waitUntil(ctx context.Context, target time.Time) bool {
	// Recheck wall time after sleep, clock changes, and resume.
	for {
		d := target.Sub(time.Now().Round(0))
		if d <= 0 {
			return ctx.Err() == nil
		}
		if !timer(ctx, min(time.Second, d)) {
			return false
		}
	}
}

func run(ctx context.Context, p plan, out *os.File) {
	fd := int(out.Fd())
	animate := !p.plain && os.Getenv("TERM") != "dumb" && term.IsTerminal(fd)
	opened := false
	var screen canvas
	color := os.Getenv("NO_COLOR") == ""
	draw := func(remaining time.Duration, elapsed float64) {
		if !opened {
			fmt.Fprint(out, "\033[?1049h\033[?25l\033[2J")
			opened = true
		}
		w, h, err := term.GetSize(fd)
		if err != nil || w < 2 || h < 1 {
			return
		}
		screen.reset(min(240, w-1), min(90, h))
		screen.frame(p, remaining, elapsed, time.Now())
		fmt.Fprint(out, screen.ansi(color))
	}
	// Recheck wall time after sleep, clock changes, and resume.
	left := func() time.Duration { return p.target.Sub(time.Now().Round(0)) }
	if (p.silent && !waitUntil(ctx, p.target)) || ctx.Err() != nil {
		return
	}
	if animate {
		restore, ok := enableANSI(out)
		animate = ok
		if ok {
			defer restore()
		}
	}
	closeScreen := func() {
		if opened {
			fmt.Fprint(out, "\033[0m\033[?25h\033[?1049l")
			opened = false
		}
	}
	defer closeScreen()
	if !p.silent {
		if d := left(); !animate && d > 0 {
			fmt.Fprintln(out, p.countdown(secondsLeft(d)))
			if p.showTarget {
				fmt.Fprintln(out, p.targetLine())
			}
		}
		for d := left(); d > 0; d = left() {
			if animate {
				draw(d, 0)
			}
			wait := (d-1)%time.Second + 1
			if animate {
				// A fractional target can tick between wall-clock seconds.
				wait = min(wait, time.Until(time.Now().Truncate(time.Second).Add(time.Second)))
			}
			if !timer(ctx, min(left(), wait)) {
				return
			}
		}
	}
	if animate {
		start := time.Now()
		for t := time.Duration(0); t < p.length; t = time.Since(start) {
			draw(0, t.Seconds())
			if !timer(ctx, min(time.Second/25, p.length-t)) {
				return
			}
		}
		closeScreen()
	}
	if ctx.Err() == nil {
		fmt.Fprintln(out, p.greeting)
	}
}

func main() {
	args := os.Args[1:]
	for i, s := range args {
		if strings.HasPrefix(s, "—") {
			args[i] = "--" + strings.TrimPrefix(s, "—")
		}
	}
	now := time.Now()
	start, worker := os.LookupEnv(workerStart)
	if worker {
		t, err := time.Parse(time.RFC3339Nano, start)
		if err != nil {
			os.Exit(2)
		}
		now = t.In(time.Local)
	}
	p, err := parse(args, now, os.Stdout)
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		fmt.Fprintln(os.Stderr, "See all options with countshow --help")
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, terminate)
	switch {
	case worker && p.silent:
		if waitUntil(ctx, p.target) {
			err = showPopup(ctx, p)
		}
	case p.silent && !p.plain && popupMode():
		err = schedulePopup(args, now, p)
	default:
		run(ctx, p, os.Stdout)
	}
	interrupted := ctx.Err() != nil
	stop()
	if interrupted {
		os.Exit(130)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
