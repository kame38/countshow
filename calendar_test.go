package main

import (
	"io"
	"testing"
	"time"
)

func TestEventBoundaries(t *testing.T) {
	zone := time.FixedZone("UTC-08", -8*3600)
	for _, tc := range []struct{ flag, date, next string }{
		{"--lunarnewyear", "2024-02-10", "2025-01-29"},
		{"--lunarnewyear", "2027-02-06", "2028-01-26"},
		{"--lunarnewyear", "2100-02-09", ""},
		{"--chopin", "2027-03-01", "2028-03-01"},
		{"--pi", "2027-03-14", "2028-03-14"},
		{"--404", "2027-04-04", "2028-04-04"},
		{"--earthday", "2027-04-22", "2028-04-22"},
		{"--oceans", "2027-06-08", "2028-06-08"},
		{"--tanabata", "2027-07-07", "2028-07-07"},
		{"--thanksgiving", "2024-11-28", "2025-11-27"},
		{"--thanksgiving", "2029-11-22", "2030-11-28"},
		{"--halley", "2061-07-28", ""},
	} {
		midnight, err := time.ParseInLocation(time.DateOnly, tc.date, zone)
		if err != nil {
			t.Fatal(err)
		}
		for _, elapsed := range []time.Duration{-time.Second, 0, 24*time.Hour - time.Second, 24 * time.Hour} {
			now := midnight.Add(elapsed)
			want := tc.date
			if elapsed >= 24*time.Hour {
				want = tc.next
			}
			p, err := parse([]string{tc.flag, "-s"}, now, io.Discard)
			if want == "" {
				if err == nil {
					t.Errorf("%s on %v should have expired", tc.flag, now)
				}
				continue
			}
			if err != nil || !p.silent || p.target.Location() != zone || p.target.Format(time.DateTime) != want+" 00:00:00" {
				t.Errorf("%s at %v: got %v, %v, want %s", tc.flag, now, p.target, err, want)
			}
		}
	}
}

func TestScheduledEventOverrides(t *testing.T) {
	now := time.Date(2061, 7, 29, 12, 0, 0, 0, time.UTC)
	for _, flag := range []string{"--halley", "--thanksgiving", "--lunarnewyear", "--404", "--chopin", "--pi", "--earthday"} {
		p, err := parse([]string{flag, "--at", now.Format(time.RFC3339)}, now, io.Discard)
		if err != nil || !p.target.Equal(now) || p.name != flag[2:] {
			t.Errorf("%s ignored --at: %v %v", flag, p.target, err)
		}
	}
	for _, flag := range []string{"--sakura", "--koinobori", "--catday", "--pirate", "--origami"} {
		if _, err := parse([]string{flag}, now, io.Discard); err == nil {
			t.Errorf("%s is still active", flag)
		}
	}
}
