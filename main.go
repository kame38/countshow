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

type event struct {
	name, greeting string
	month          time.Month
	day            int
}

var events = []event{
	{"newyear", "HAPPY NEW YEAR", 1, 1},
	{"valentine", "HAPPY VALENTINE'S DAY", 2, 14},
	{"halloween", "HAPPY HALLOWEEN", 10, 31},
	{"christmas", "MERRY CHRISTMAS", 12, 25},
}

type plan struct {
	event
	target        time.Time
	silent, plain bool
	length        time.Duration
}

func (e event) next(now time.Time) time.Time {
	for y := now.Year(); ; y++ {
		t := time.Date(y, e.month, e.day, 0, 0, 0, 0, now.Location())
		if t.Month() == e.month && t.Day() == e.day && t.After(now) {
			return t
		}
	}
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
	f.Func("birthday", "birthday and balloons (MM-DD)", func(v string) error {
		t, err := time.Parse("01-02", v)
		if err != nil {
			return errors.New("expected MM-DD")
		}
		chosen = append(chosen, event{"birthday", "HAPPY BIRTHDAY", t.Month(), t.Day()})
		return nil
	})
	f.BoolVar(&p.silent, "s", false, "stay silent until the event")
	f.BoolVar(&p.plain, "plain", false, "disable terminal animation")
	f.DurationVar(&p.length, "length", 12*time.Second, "celebration duration")
	demo := f.Bool("demo", false, "start a five-second preview")
	delay := f.Duration("in", 0, "override date with a delay (e.g. 2m30s, 0 for now)")
	at := f.String("at", "", "override date with an RFC3339 timestamp")
	ver := f.Bool("version", false, "print version")
	license := f.Bool("license", false, "print MIT license")
	if err := f.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			usage(out)
			return p, err
		}
		if name, ok := strings.CutPrefix(err.Error(), "flag provided but not defined: -"); ok {
			return p, unknown("--" + name)
		}
		for _, o := range options {
			if o.value != "" && (strings.HasSuffix(err.Error(), " -"+o.name) || strings.Contains(err.Error(), "flag -"+o.name+":")) {
				return p, fmt.Errorf(tr("%s expects %s. Try countshow %s", "%s には %s を指定してください。例  countshow %s"), o.flag(), o.value, o.example)
			}
		}
		return p, err
	}
	if f.NArg() != 0 {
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
		return p, errors.New(tr("choose one event flag, e.g. --newyear", "イベントは一つだけ指定してください。例  countshow --newyear"))
	}
	if p.length <= 0 {
		return p, errors.New(tr("--length must be positive", "演出時間は正の値を指定してください。例  --length 12s"))
	}
	override := ""
	n := 0
	f.Visit(func(v *flag.Flag) {
		if v.Name == "in" || v.Name == "at" || v.Name == "demo" {
			override = v.Name
			n++
		}
	})
	if override == "demo" && !*demo {
		return p, errors.New("specify --demo without a value")
	}
	if n > 1 {
		return p, errors.New(tr("choose only one of --demo, --in or --at", "--demo、--in、--at は一つだけ指定してください。"))
	}
	if len(chosen) == 1 {
		p.event = chosen[0]
	} else if *demo {
		p.event = events[0]
	} else if n > 0 {
		p.event = event{name: "party", greeting: "CELEBRATE!"}
	} else {
		usage(out)
		return p, flag.ErrHelp
	}
	switch {
	case *demo:
		p.target = now.Add(5 * time.Second)
	case override == "at":
		t, err := time.Parse(time.RFC3339, *at)
		if err != nil || !t.After(now) {
			return p, errors.New(tr("--at needs a future timestamp with zone, e.g. 2030-01-01T00:00:00+09:00", "--at はタイムゾーン付きの未来の日時を指定してください。例  --at 2030-01-01T00:00:00+09:00"))
		}
		p.target = t.In(now.Location())
	case n > 0:
		if *delay < 0 {
			return p, errors.New(tr("--in cannot be negative", "--in には 0 以上の時間を指定してください。例  --in 30s"))
		}
		p.target = now.Add(*delay)
	default:
		p.target = p.next(now)
	}
	if p.name == "newyear" {
		year := p.target.Year()
		if *demo {
			year = now.Year() + 1
		}
		p.greeting += fmt.Sprintf(" %d", year)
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
		if remaining > 0 {
			screen.count(p, remaining)
		} else {
			screen.show(p, elapsed)
		}
		fmt.Fprint(out, screen.ansi(color))
	}
	// Recheck wall time after sleep, clock changes, and resume.
	left := func() time.Duration { return p.target.Sub(time.Now().Round(0)) }
	if p.silent {
		for d := left(); d > 0; d = left() {
			if !timer(ctx, min(time.Second, d)) {
				return
			}
		}
	}
	if ctx.Err() != nil {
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
		if !animate && left() > 0 {
			fmt.Fprintf(out, "%s  %s\n", p.name, p.target.Format(time.RFC3339))
		}
		for d := left(); d > 0; d = left() {
			if animate {
				draw(d, 0)
			}
			interval := time.Second
			if animate && d <= 10*time.Second {
				interval = time.Second / 20
			}
			if !timer(ctx, min(left(), (d-1)%interval+1)) {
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
	p, err := parse(args, time.Now(), os.Stdout)
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		fmt.Fprintln(os.Stderr, tr("See all options with countshow --help", "オプション一覧  countshow --help"))
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, terminate)
	run(ctx, p, os.Stdout)
	interrupted := ctx.Err() != nil
	stop()
	if interrupted {
		os.Exit(130)
	}
}
