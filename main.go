package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/k-dawg23/usb-device-inspector/internal/usb"
)

func main() {
	a := app.NewWithID("uk.kdawg.usb-device-inspector")
	ui := newInspector(a, func() ([]usb.Device, error) { return usb.Collect("/sys") })
	ui.refresh.OnTapped()
	ui.window.ShowAndRun()
}

type inspector struct {
	window                   fyne.Window
	tree                     *widget.Tree
	refresh                  *widget.Button
	summary, details, status *widget.Label
	busy                     *atomic.Bool
}

func newInspector(a fyne.App, collect func() ([]usb.Device, error)) *inspector {
	w := a.NewWindow("USB Device Inspector — One Week Builds")
	w.Resize(fyne.NewSize(1000, 650))
	var devices []usb.Device
	var hierarchy usb.Tree
	var busy atomic.Bool
	status := widget.NewLabel("Ready")
	summary := widget.NewLabel("Loading USB entries…")
	details := widget.NewLabel("Select a device to view details.")
	details.Wrapping = fyne.TextWrapWord
	tree := widget.NewTree(func(id widget.TreeNodeID) []widget.TreeNodeID {
		var indices []int
		if id == "" {
			indices = append(indices, hierarchy.Roots...)
			ids := make([]string, 0, len(indices)+1)
			for _, i := range indices {
				ids = append(ids, strconv.Itoa(i))
			}
			if len(hierarchy.Unknown) > 0 {
				ids = append(ids, "unknown")
			}
			return ids
		}
		if id == "unknown" {
			indices = hierarchy.Unknown
		} else if n, e := strconv.Atoi(id); e == nil {
			indices = hierarchy.Children[n]
		}
		ids := make([]string, 0, len(indices))
		for _, i := range indices {
			ids = append(ids, strconv.Itoa(i))
		}
		return ids
	}, func(id widget.TreeNodeID) bool {
		if id == "" {
			return true
		}
		if id == "unknown" {
			return true
		}
		n, e := strconv.Atoi(id)
		return e == nil && len(hierarchy.Children[n]) > 0
	}, func(branch bool) fyne.CanvasObject { return widget.NewLabel("") }, func(id widget.TreeNodeID, branch bool, obj fyne.CanvasObject) {
		l := obj.(*widget.Label)
		if id == "unknown" {
			l.SetText("Incomplete / unknown topology")
			return
		}
		n, e := strconv.Atoi(id)
		if e == nil && n >= 0 && n < len(devices) {
			l.SetText(fmt.Sprintf("%s (%s)", devices[n].Label(), devices[n].Name))
		}
	})
	tree.OnSelected = func(id widget.TreeNodeID) {
		n, e := strconv.Atoi(id)
		if e != nil || n < 0 || n >= len(devices) {
			details.SetText("Select a device to view details.")
			return
		}
		details.SetText(describe(devices[n]))
	}
	focus := widget.NewButton("Focus tree (Space)", func() { w.Canvas().Focus(tree) })
	var refresh *widget.Button
	refresh = widget.NewButton("Refresh", func() {
		if !busy.CompareAndSwap(false, true) {
			return
		}
		refresh.Disable()
		status.SetText("Refreshing…")
		go func() {
			ds, err := collect()
			fyne.Do(func() {
				defer busy.Store(false)
				devices = ds
				hierarchy = usb.BuildTree(ds)
				tree.UnselectAll()
				tree.Refresh()
				for _, i := range hierarchy.Roots {
					tree.OpenBranch(strconv.Itoa(i))
				}
				if len(hierarchy.Unknown) > 0 {
					tree.OpenBranch("unknown")
				}
				details.SetText("Select a device to view details.")
				c := usb.Summarise(ds)
				summary.SetText(fmt.Sprintf("USB buses: %d | Device entries: %d | Hubs: %d | Peripherals: %d | Unclassified: %d | Unknown bus: %d", c.Buses, c.Devices, c.Hubs, c.Peripherals, c.Unclassified, c.UnknownBus))
				if err != nil {
					status.SetText("Some USB information is unavailable or changed.")
				} else {
					status.SetText("Refresh complete. Counts describe sysfs entries, not physical enclosures.")
				}
				refresh.Enable()
			})
		}()
	})
	keyboardHelp := widget.NewLabel("Keyboard: Space on Focus tree; arrows move, Right expands, Left collapses, Space selects.")
	keyboardHelp.Wrapping = fyne.TextWrapWord
	left := container.NewBorder(container.NewVBox(widget.NewLabel("USB hierarchy"), keyboardHelp, focus), nil, nil, nil, tree)
	right := container.NewBorder(widget.NewLabel("Device details and observations"), nil, nil, nil, container.NewVScroll(details))
	split := container.NewHSplit(left, right)
	split.Offset = 0.4
	w.SetContent(container.NewBorder(container.NewVBox(widget.NewLabelWithStyle("USB Device Inspector", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), widget.NewLabel("One Week Builds"), summary, refresh), status, nil, nil, split))
	return &inspector{window: w, tree: tree, refresh: refresh, summary: summary, details: details, status: status, busy: &busy}
}
func available(s string) string {
	if s == "" {
		return "Unavailable"
	}
	return s
}
func describe(d usb.Device) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\nManufacturer: %s\nVendor ID: %s\nProduct ID: %s\nBus: %s\nDevice address: %s\nConnection path: %s\nDevice class: %s\nSubclass: %s\nProtocol: %s\nClassification: %s\nUSB specification version: %s\nNegotiated speed: %s\nMaximum supported speed: Unknown\nDeclared maximum power: %s\n", d.Label(), available(d.Manufacturer), available(d.VendorID), available(d.ProductID), available(d.Bus), available(d.Address), available(d.Path), available(d.Class), available(d.Subclass), available(d.Protocol), d.Classification(), available(d.Version), usb.Speed(d.Speed), available(d.Power))
	fmt.Fprintf(&b, "\nInterfaces (reported: %s):\n", available(d.InterfaceCount))
	if len(d.Interfaces) == 0 {
		b.WriteString("Unavailable\n")
	}
	for _, i := range d.Interfaces {
		fmt.Fprintf(&b, "• %s — class %s, subclass %s, protocol %s, driver: %s\n", i.Name, available(i.Class), available(i.Subclass), available(i.Protocol), i.Driver)
	}
	b.WriteString("\nObservations\nSpeed is the current reported signalling rate, not measured throughput or maximum device capability. USB version does not establish maximum speed. Devices can normally run at different rates; shared upstream capacity may affect performance. Investigate the connection if needed. Declared power is configuration information, not measured consumption.")
	return b.String()
}
