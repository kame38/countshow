package main

import (
	"flag"
	"strings"
	"testing"
	"time"
)

func TestHelp(t *testing.T) {
	t.Setenv("COUNTSHOW_LANG", "ja")
	for args, want := range map[string]string{
		"": "Try it now", "help": "--newyear", "-h": "--help", "--help": "--birthday",
		"help birthday": "countshow --birthday --at 07/15 10:00", "help --at": "RFC3339",
		"help newyear": "2030", "help unix": "03:33:20 UTC",
		"help piday": "--pi", "help halley": "2061", "help lunarnewyear": "2100",
		"help thanksgiving": "fourth Thursday", "help 404": "--404",
		"help show-target": "countshow --newyear --show-target",
		"--license":        licenseText,
	} {
		var out strings.Builder
		_, err := parse(strings.Fields(args), time.Now(), &out)
		if err != flag.ErrHelp || !strings.Contains(out.String(), want) || strings.Contains(out.String(), "--demo") || strings.Contains(out.String(), "--in ") {
			t.Errorf("%q: %v %q", args, err, out.String())
		}
	}
}

func TestSuggestions(t *testing.T) {
	t.Setenv("LANG", "ja_JP.UTF-8")
	for args, want := range map[string]string{
		"--newyaer": "Unknown option \"--newyaer\".\nDid you mean --newyear?", "--newyea": "--newyear", "--chri": "--christmas",
		"help brithday": "--birthday", "halloween": "--halloween", "--hlep": "--help",
		"--birthday": "07/15", "--birthday 13-32": "07/15", "--in 2": "Unknown option", "--length": "20s",
		"--valentine --show-targte": "--show-target", "--zzzzzz": "Unknown option",
	} {
		var out strings.Builder
		_, err := parse(strings.Fields(args), time.Now(), &out)
		if err == nil || !strings.Contains(err.Error(), want) || out.Len() != 0 {
			t.Errorf("%q: %v %q", args, err, out.String())
		}
		if args == "--zzzzzz" && strings.Contains(err.Error(), "Did you mean") {
			t.Error("unrelated suggestion")
		}
	}
}

func TestExamples(t *testing.T) {
	for _, o := range options {
		_, err := parse(strings.Fields(o.example), time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), new(strings.Builder))
		if err != nil && err != flag.ErrHelp {
			t.Errorf("%s: %v", o.name, err)
		}
	}
}
