// Package usb models reported USB information independently of presentation.
package usb

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type Interface struct{ Name, Class, Subclass, Protocol, Driver string }
type Device struct {
	Name, VendorID, ProductID, Manufacturer, Product                                     string
	Bus, Address, Path, Speed, Version, Class, Subclass, Protocol, InterfaceCount, Power string
	Interfaces                                                                           []Interface
	TopologyMismatch                                                                     bool
}
type Counts struct{ Buses, Devices, Hubs, Peripherals, Unclassified, UnknownBus int }

// Classification requires positive class evidence. Class 00 delegates to interfaces.
func (d Device) Classification() string {
	if regexp.MustCompile(`^usb[0-9]+$`).MatchString(d.Name) {
		return "hub"
	}
	c := strings.ToLower(d.Class)
	if c == "09" {
		return "hub"
	}
	if len(c) == 2 && c != "00" {
		if _, err := strconv.ParseUint(c, 16, 8); err == nil {
			return "peripheral"
		}
	}
	if c == "00" && len(d.Interfaces) > 0 {
		allKnown := true
		for _, i := range d.Interfaces {
			v, err := strconv.ParseUint(i.Class, 16, 8)
			if len(i.Class) != 2 || err != nil || v == 0 {
				allKnown = false
				continue
			}
			if v == 9 {
				return "hub"
			}
		}
		n, err := strconv.Atoi(d.InterfaceCount)
		if err != nil || n != len(d.Interfaces) {
			allKnown = false
		}
		if allKnown {
			return "peripheral"
		}
	}

	return "unclassified"
}
func Summarise(ds []Device) Counts {
	c := Counts{Devices: len(ds)}
	buses := map[uint64]bool{}
	for _, d := range ds {
		n, err := strconv.ParseUint(d.Bus, 10, 32)
		if err != nil || n == 0 {
			c.UnknownBus++
		} else {
			buses[n] = true
		}
		switch d.Classification() {
		case "hub":
			c.Hubs++
		case "peripheral":
			c.Peripherals++
		default:
			c.Unclassified++
		}
	}
	c.Buses = len(buses)
	return c
}
func Speed(s string) string {
	if !regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)?$`).MatchString(s) {
		return "Unavailable"
	}
	n, err := strconv.ParseFloat(s, 64)
	if err != nil || n <= 0 || math.IsNaN(n) || math.IsInf(n, 0) {
		return "Unavailable"
	}
	label := map[float64]string{1.5: "Low Speed", 12: "Full Speed", 480: "High Speed", 5000: "SuperSpeed (5 Gbps)", 10000: "SuperSpeedPlus (10 Gbps)", 20000: "SuperSpeedPlus (20 Gbps)"}[n]
	value := strconv.FormatFloat(n, 'f', -1, 64) + " Mbps"
	if label != "" {
		return value + " — " + label
	}
	return value
}

// Topology parses validated sysfs bus and port numbers; root hubs have path 0.
func Topology(d Device) ([]uint64, bool) {
	if d.TopologyMismatch {
		return nil, false
	}
	b, e := strconv.ParseUint(d.Bus, 10, 32)
	if e != nil || b == 0 {
		return nil, false
	}
	out := []uint64{b}
	if d.Path == "0" {
		return out, true
	}
	if d.Path == "" {
		return nil, false
	}
	for _, p := range strings.Split(d.Path, ".") {
		n, e := strconv.ParseUint(p, 10, 32)
		if e != nil || n == 0 {
			return nil, false
		}
		out = append(out, n)
	}
	return out, true
}
func Sort(ds []Device) {
	sort.SliceStable(ds, func(i, j int) bool {
		a, ao := Topology(ds[i])
		b, bo := Topology(ds[j])
		if ao != bo {
			return ao
		}
		if ao {
			for k := 0; k < len(a) && k < len(b); k++ {
				if a[k] != b[k] {
					return a[k] < b[k]
				}
			}
			if len(a) != len(b) {
				return len(a) < len(b)
			}
		}
		return ds[i].Name < ds[j].Name
	})
}
func (d Device) Label() string {
	if d.Product != "" {
		return d.Product
	}
	if d.VendorID != "" && d.ProductID != "" {
		return fmt.Sprintf("USB device %s:%s", d.VendorID, d.ProductID)
	}
	return "USB device (identification unavailable)"
}

func sortInterfaces(in []Interface) {
	sort.Slice(in, func(i, j int) bool { return in[i].Name < in[j].Name })
}
