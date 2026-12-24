//go:build !darwin

package main

import (
	"context"
	"time"
)

func popupMode() bool                               { return false }
func schedulePopup([]string, time.Time, plan) error { return nil }
func showPopup(context.Context, plan) error         { return nil }
