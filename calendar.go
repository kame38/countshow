package main

import (
	"errors"
	"fmt"
	"time"
)

type event struct {
	name, greeting, description string
	when                        schedule
}

var events = []event{
	{"newyear", "HAPPY NEW YEAR", "Fireworks with special milestone years", annual(time.January, 1)},
	{"lunarnewyear", "HAPPY LUNAR NEW YEAR", "Red lanterns and fireworks", schedule{"Jan/Feb", lunarNewYear}},
	{"valentine", "HAPPY VALENTINE'S DAY", "Floating hearts", annual(time.February, 14)},
	{"pi", "HAPPY PI DAY", "Scrolling digits of pi (also --piday)", annual(time.March, 14)},
	{"404", "404: TOMORROW NOT FOUND", "A missing page", annual(time.April, 4)},
	{"earthday", "HAPPY EARTH DAY", "Spinning globe and orbiting moon", annual(time.April, 22)},
	{"tanabata", "HAPPY TANABATA", "Shooting stars and paper wishes", annual(time.July, 7)},
	{"halloween", "HAPPY HALLOWEEN", "Pumpkin and bats", annual(time.October, 31)},
	{"thanksgiving", "HAPPY THANKSGIVING", "US Thanksgiving, fourth Thursday", schedule{"Nov", thanksgiving}},
	{"christmas", "MERRY CHRISTMAS", "Tree and snow", annual(time.December, 25)},
	{"unix", "2 BILLION UNIX SECONDS", "Unix time reaches 2 billion seconds", schedule{"May 18 2033 UTC", unixMilestone}},
	{"halley", "HALLEY'S COMET", "Predicted perihelion date", schedule{"Jul 28 2061", halley}},
}

type schedule struct {
	label string
	next  func(time.Time) (time.Time, error)
}

// A scheduled time stays valid through the end of its local calendar day.
func todayOrLater(t, now time.Time) bool {
	return t.After(now) || (t.Year() == now.Year() && t.YearDay() == now.YearDay())
}

func annual(month time.Month, day int) schedule {
	label := fmt.Sprintf("%s %d", month.String()[:3], day)
	return schedule{label, func(now time.Time) (time.Time, error) {
		return nextLocalDate(now, month, day, 0, 0, 0), nil
	}}
}

func nextLocalDate(now time.Time, month time.Month, day, hour, minute, second int) time.Time {
	for y := now.Year(); ; y++ {
		t := time.Date(y, month, day, hour, minute, second, 0, now.Location())
		if t.Month() == month && t.Day() == day && todayOrLater(t, now) {
			return t
		}
	}
}

func thanksgiving(now time.Time) (time.Time, error) {
	for year := now.Year(); ; year++ {
		// The fourth Thursday always falls between November 22 and 28.
		start := time.Date(year, time.November, 22, 0, 0, 0, 0, now.Location())
		t := start.AddDate(0, 0, int(time.Thursday-start.Weekday()+7)%7)
		if todayOrLater(t, now) {
			return t, nil
		}
	}
}

// Day of year of the first day of the first lunar month, starting in 2000.
// Hong Kong Observatory, https://www.hko.gov.hk/en/gts/time/conversion.htm
var lunarNewYearDays = [...]int{
	36, 24, 43, 32, 22, 40, 29, 49, 38, 26, // 2000
	45, 34, 23, 41, 31, 50, 39, 28, 47, 36, // 2010
	25, 43, 32, 22, 41, 29, 48, 37, 26, 44, // 2020
	34, 23, 42, 31, 50, 39, 28, 46, 35, 24, // 2030
	43, 32, 22, 41, 30, 48, 37, 26, 45, 33, // 2040
	23, 42, 32, 50, 39, 28, 46, 35, 24, 43, // 2050
	33, 21, 40, 29, 48, 36, 26, 45, 34, 23, // 2060
	42, 31, 50, 38, 27, 46, 36, 24, 43, 33, // 2070
	22, 40, 29, 48, 37, 26, 45, 34, 24, 41, // 2080
	30, 49, 38, 27, 46, 36, 25, 43, 32, 21, // 2090
	40, // 2100
}

func lunarNewYear(now time.Time) (time.Time, error) {
	const firstYear = 2000
	for i := now.Year() - firstYear; i >= 0 && i < len(lunarNewYearDays); i++ {
		t := time.Date(firstYear+i, time.January, lunarNewYearDays[i], 0, 0, 0, 0, now.Location())
		if todayOrLater(t, now) {
			return t, nil
		}
	}
	return time.Time{}, errors.New("Lunar New Year dates are available for 2000-2100. Use --at with an explicit timestamp")
}

// Count down to the predicted calendar day, not a precise astronomical instant.
// https://griffithobservatory.lacity.gov/wp-content/uploads/2023/02/Module2_Student_Guide.pdf#page=12
func halley(now time.Time) (time.Time, error) {
	t := time.Date(2061, time.July, 28, 0, 0, 0, 0, now.Location())
	if !todayOrLater(t, now) {
		return time.Time{}, errors.New("the predicted return of Halley's comet on July 28, 2061 has passed")
	}
	return t, nil
}

// The Unix milestone is one instant worldwide. Use local time only for display
// and for the same-day replay rule shared by all events.
const unixSeconds = 2_000_000_000

func unixMilestone(now time.Time) (time.Time, error) {
	t := time.Unix(unixSeconds, 0).In(now.Location())
	if !todayOrLater(t, now) {
		return time.Time{}, errors.New("the 2 billion Unix seconds milestone has passed")
	}
	return t, nil
}
