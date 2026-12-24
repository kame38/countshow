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
		"": "Try it now", "help": "--newyear", "-h": "--help", "--help": "--birthday MM-DD",
		"help birthday": "countshow --birthday 07-15 --in 5s", "help --in": "countshow --in 30s",
		"help show-target": "countshow --newyear --show-target",
		"--license":        licenseText,
	} {
		var out strings.Builder
		_, err := parse(strings.Fields(args), time.Now(), &out)
		if err != flag.ErrHelp || !strings.Contains(out.String(), want) || strings.Contains(out.String(), "--demo") {
			t.Errorf("%q: %v %q", args, err, out.String())
		}
	}
}

func TestSuggestions(t *testing.T) {
	t.Setenv("LANG", "ja_JP.UTF-8")
	for args, want := range map[string]string{
		"--newyaer": "Unknown option \"--newyaer\".\nDid you mean --newyear?", "--newyea": "--newyear", "--chri": "--christmas",
		"help brithday": "--birthday", "halloween": "--halloween", "--hlep": "--help",
		"--birthday": "07-15", "--birthday 13-32": "07-15", "--in 2": "30s", "--length": "20s",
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
