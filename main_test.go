package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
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

func TestKeyboardTreeNavigation(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	ui := newInspector(a, func() ([]usb.Device, error) {
		return []usb.Device{
			{Name: "usb1", Bus: "1", Path: "0", Product: "Root", Class: "09"},
			{Name: "1-2", Bus: "1", Path: "2", Product: "Peripheral", Class: "03"},
		}, nil
	})
	defer ui.window.Close()
	ui.refresh.OnTapped()
	deadline := time.Now().Add(3 * time.Second)
	for ui.busy.Load() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if ui.busy.Load() {
		t.Fatal("refresh did not complete")
	}
	ui.tree.CloseBranch("0")
	ui.window.Canvas().Focus(ui.tree)
	ui.tree.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	if !ui.tree.IsBranchOpen("0") {
		t.Fatal("Right did not expand root")
	}
	ui.tree.TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})
	if !strings.Contains(ui.details.Text, "Peripheral") {
		t.Fatal("Space did not select child:", ui.details.Text)
	}
	ui.tree.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	ui.tree.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	if ui.tree.IsBranchOpen("0") {
		t.Fatal("Left did not collapse root")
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

func TestStructuredDetails(t *testing.T) {
	d := usb.Device{Product: "Example", Manufacturer: "Maker", VendorID: "1234", ProductID: "abcd", Bus: "2", Address: "3", Path: "4", Class: "ef", Subclass: "02", Protocol: "01", Version: "2.00", Speed: "480", Power: "100mA", InterfaceCount: "2", Interfaces: []usb.Interface{{Name: "2-4:1.0", Class: "0e", Subclass: "01", Protocol: "00", Driver: "uvcvideo"}, {Name: "2-4:1.1", Class: "01", Driver: "snd-usb-audio"}}}
	var text strings.Builder
	for _, object := range deviceDetails(d) {
		if label, ok := object.(*widget.Label); ok {
			text.WriteString(label.Text)
			text.WriteByte('\n')
		}
	}
	if strings.Index(text.String(), "Interfaces (reported: 2)") > strings.Index(text.String(), "Connection Observations") {
		t.Error("observations should follow interfaces")
	}
	for _, want := range []string{"Example", "Maker", "1234", "abcd", "Connection Observations", "480 Mbps", "2.00", "100mA", "Interfaces (reported: 2)", "2-4:1.0", "uvcvideo", "snd-usb-audio", "not measured consumption"} {
		if !strings.Contains(text.String(), want) {
			t.Errorf("missing %q", want)
		}
	}
}
