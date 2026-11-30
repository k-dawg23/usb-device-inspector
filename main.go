package main

import (
	"embed"
	"fmt"
	"image/color"
	"strconv"
	"strings"
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/k-dawg23/usb-device-inspector/internal/usb"
)

//go:embed branding.png
var branding embed.FS

func main() {
	a := app.NewWithID("uk.kdawg.usb-device-inspector")
	a.Settings().SetTheme(inspectorTheme{})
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
	detailContent := container.NewVBox(widget.NewLabel("Select a device from the hierarchy to view its details."))
	showDetails := func(d *usb.Device) {
		if d == nil {
			details.SetText("Select a device to view details.")
			detailContent.Objects = []fyne.CanvasObject{widget.NewLabel("Select a device from the hierarchy to view its details.")}
		} else {
			details.SetText(describe(*d))
			detailContent.Objects = deviceDetails(*d)
		}
		detailContent.Refresh()
	}
	values := make([]*widget.Label, 6)
	indicators := make([]fyne.CanvasObject, 6)
	for i, name := range []string{"USB buses", "Device entries", "Hubs", "Peripherals", "Unclassified", "Unknown bus"} {
		values[i] = widget.NewLabelWithStyle("0", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
		values[i].SizeName = "summaryValue"
		indicators[i] = container.NewCenter(container.NewHBox(values[i], widget.NewLabel(name)))
	}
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
			showDetails(nil)
			return
		}
		showDetails(&devices[n])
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
				showDetails(nil)
				c := usb.Summarise(ds)
				summary.SetText(fmt.Sprintf("USB buses: %d | Device entries: %d | Hubs: %d | Peripherals: %d | Unclassified: %d | Unknown bus: %d", c.Buses, c.Devices, c.Hubs, c.Peripherals, c.Unclassified, c.UnknownBus))
				for i, n := range []int{c.Buses, c.Devices, c.Hubs, c.Peripherals, c.Unclassified, c.UnknownBus} {
					values[i].SetText(strconv.Itoa(n))
				}
				if err != nil {
					status.SetText("Some USB information is unavailable or changed.")
				} else {
					status.SetText("Refresh complete.")
				}
				refresh.Enable()
			})
		}()
	})
	refresh.Importance = widget.HighImportance
	helpText := wrapped("Tab to Focus tree (Space), then press Space. Use Up and Down to navigate, Right to expand, Left to collapse, and Space to select. Tab returns to other controls.")
	helpText.Hide()
	help := widget.NewButton("Keyboard help", func() {
		if helpText.Visible() {
			helpText.Hide()
		} else {
			helpText.Show()
		}
	})
	leftHeader := container.NewBorder(nil, nil, nil, container.NewHBox(focus, help), widget.NewLabelWithStyle("USB Hierarchy", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
	left := container.NewBorder(container.NewVBox(leftHeader, helpText), nil, nil, widget.NewSeparator(), tree)
	right := container.NewVScroll(detailContent)
	split := container.NewHSplit(left, right)
	split.Offset = 0.4
	logoBytes, _ := branding.ReadFile("branding.png")
	logo := canvas.NewImageFromResource(fyne.NewStaticResource("branding.png", logoBytes))
	logo.FillMode = canvas.ImageFillContain
	logo.SetMinSize(fyne.NewSize(48, 48))
	title := widget.NewLabelWithStyle("USB Device Inspector", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	title.SizeName = "appTitle"
	subtitle := widget.NewLabel("One Week Builds")
	subtitle.SizeName = "secondaryText"
	header := container.NewBorder(nil, nil, logo, container.NewCenter(container.NewThemeOverride(refresh, refreshTheme{})), container.NewVBox(title, subtitle))
	headerSurface := container.NewStack(canvas.NewRectangle(color.NRGBA{R: 16, G: 27, B: 53, A: 255}), container.NewPadded(header))
	summaryRow := container.NewGridWithColumns(6, indicators...)
	footer := container.NewBorder(nil, nil, nil, widget.NewLabel("Counts describe sysfs entries, not physical enclosures."), status)
	w.SetContent(container.NewBorder(container.NewVBox(headerSurface, summaryRow, widget.NewSeparator()), footer, nil, nil, split))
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

type inspectorTheme struct{}

func (inspectorTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}
func (inspectorTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}
func (inspectorTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case "appTitle":
		return 22
	case "deviceTitle":
		return 20
	case "summaryValue":
		return 18
	case "sectionTitle":
		return 16
	case "secondaryText":
		return 13
	}
	return theme.DefaultTheme().Size(name)
}
func (inspectorTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return color.NRGBA{24, 24, 24, 255}
	case theme.ColorNameForeground:
		return color.NRGBA{255, 255, 255, 255}
	case theme.ColorNameForegroundOnPrimary:
		return color.NRGBA{16, 27, 53, 255}
	case theme.ColorNameSelection:
		return color.NRGBA{32, 90, 120, 255}
	case theme.ColorNameFocus:
		return color.NRGBA{40, 111, 136, 255}
	case theme.ColorNameButton:
		return color.NRGBA{39, 41, 46, 255}
	case theme.ColorNameShadow:
		return color.NRGBA{72, 79, 89, 255}
	case theme.ColorNamePrimary:
		return color.NRGBA{37, 150, 190, 255}
	case theme.ColorNameSeparator:
		return color.NRGBA{56, 61, 70, 255}
	case theme.ColorNameInputBackground:
		return color.NRGBA{34, 37, 43, 255}
	}
	return theme.DefaultTheme().Color(name, theme.VariantDark)
}

type refreshTheme struct{ inspectorTheme }

func (refreshTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if name == theme.ColorNameHover || name == theme.ColorNameFocus {
		return color.NRGBA{50, 171, 213, 255}
	}
	return (inspectorTheme{}).Color(name, variant)
}

func deviceDetails(d usb.Device) []fyne.CanvasObject {
	heading := func(s string) *widget.Label {
		l := widget.NewLabelWithStyle(s, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
		l.SizeName = "sectionTitle"
		return l
	}
	section := func(name, content string) []fyne.CanvasObject {
		return []fyne.CanvasObject{widget.NewSeparator(), heading(name), wrapped(content)}
	}
	name := heading(d.Label())
	name.SizeName = "deviceTitle"
	manufacturer := widget.NewLabel("Manufacturer: " + available(d.Manufacturer))
	manufacturer.SizeName = "secondaryText"
	objects := []fyne.CanvasObject{name, manufacturer, wrapped(fmt.Sprintf("Classification: %s\nNegotiated signalling rate: %s\nUSB specification version: %s", d.Classification(), usb.Speed(d.Speed), available(d.Version)))}
	objects = append(objects, section("Identification", fmt.Sprintf("Vendor ID: %s\nProduct ID: %s", available(d.VendorID), available(d.ProductID)))...)
	objects = append(objects, section("Connection", fmt.Sprintf("Bus: %s\nDevice address: %s\nConnection path: %s", available(d.Bus), available(d.Address), available(d.Path)))...)
	objects = append(objects, section("Technical information", fmt.Sprintf("Device class: %s\nSubclass: %s\nProtocol: %s", available(d.Class), available(d.Subclass), available(d.Protocol)))...)
	objects = append(objects, section("Speed and power", fmt.Sprintf("Maximum supported speed: Unknown\nDeclared maximum power: %s", available(d.Power)))...)
	objects = append(objects, widget.NewSeparator(), heading("Interfaces (reported: "+available(d.InterfaceCount)+")"))
	if len(d.Interfaces) == 0 {
		objects = append(objects, widget.NewLabel("Unavailable"))
	}
	for _, i := range d.Interfaces {
		objects = append(objects, heading(i.Name), wrapped(fmt.Sprintf("Class: %s\nSubclass: %s\nProtocol: %s\nDriver: %s", available(i.Class), available(i.Subclass), available(i.Protocol), i.Driver)))
	}
	objects = append(objects, section("Connection Observations", "Speed is the current reported signalling rate, not measured throughput or maximum device capability. USB version does not establish maximum speed. Devices can normally run at different rates; shared upstream capacity may affect performance. Investigate the connection if needed. Declared power is configuration information, not measured consumption.")...)
	return objects
}

func wrapped(s string) *widget.Label {
	l := widget.NewLabel(s)
	l.Wrapping = fyne.TextWrapWord
	return l
}
