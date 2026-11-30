package main

import (
	"fyne.io/fyne/v2/test"
	"github.com/k-dawg23/usb-device-inspector/internal/usb"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestDetailsExplainReportedValues(t *testing.T) {
	d := usb.Device{Product: "Example", Speed: "480", Version: "2.00", Power: "100mA", Interfaces: []usb.Interface{{Name: "1-1:1.0", Class: "03", Driver: "Unbound"}}}
	text := describe(d)
	for _, part := range []string{"Example", "480 Mbps — High Speed", "2.00", "100mA", "Unbound", "not measured", "not measured consumption"} {
		if !strings.Contains(text, part) {
			t.Errorf("missing %q", part)
		}
	}
}

func TestRefreshSelectionAndOverlap(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	start := make(chan struct{}, 2)
	release := make(chan struct{}, 2)
	var calls atomic.Int32
	ui := newInspector(a, func() ([]usb.Device, error) {
		calls.Add(1)
		start <- struct{}{}
		<-release
		return []usb.Device{{Name: "usb1", Bus: "1", Path: "0", Product: "Root", Class: "09"}}, nil
	})
	defer ui.window.Close()
	ui.refresh.OnTapped()
	<-start
	ui.refresh.OnTapped()
	if calls.Load() != 1 {
		t.Fatal("overlapping collection started")
	}
	release <- struct{}{}
	deadline := time.Now().Add(3 * time.Second)
	for ui.busy.Load() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if ui.busy.Load() {
		t.Fatal("refresh did not complete")
	}
	if !strings.Contains(ui.summary.Text, "Device entries: 1") {
		t.Fatal(ui.summary.Text)
	}
	ui.tree.Select("0")
	if !strings.Contains(ui.details.Text, "Root") {
		t.Fatal(ui.details.Text)
	}
	ui.refresh.OnTapped()
	<-start
	release <- struct{}{}
	deadline = time.Now().Add(3 * time.Second)
	for ui.busy.Load() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if ui.busy.Load() {
		t.Fatal("second refresh did not complete")
	}
	if strings.Contains(ui.details.Text, "Root") {
		t.Fatal("uncertain selection retained")
	}
}
