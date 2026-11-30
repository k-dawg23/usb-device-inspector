package usb

import "testing"

func TestSpeed(t *testing.T) {
	for _, tt := range []struct{ in, want string }{{"1.5", "1.5 Mbps — Low Speed"}, {"5000", "5000 Mbps — SuperSpeed (5 Gbps)"}, {"42", "42 Mbps"}, {"NaN", "Unavailable"}, {"-1", "Unavailable"}, {"", "Unavailable"}} {
		if got := Speed(tt.in); got != tt.want {
			t.Errorf("Speed(%q)=%q", tt.in, got)
		}
	}
}
func TestSummaryAndOrder(t *testing.T) {
	ds := []Device{{Name: "unknown"}, {Name: "10", Bus: "1", Path: "10", Class: "00"}, {Name: "2", Bus: "1", Path: "2", Class: "03"}, {Name: "root", Bus: "1", Path: "0", Class: "09"}}
	Sort(ds)
	for i, want := range []string{"root", "2", "10", "unknown"} {
		if ds[i].Name != want {
			t.Fatalf("order: %v", ds)
		}
	}
	c := Summarise(ds)
	if c.Buses != 1 || c.Devices != 4 || c.Hubs != 1 || c.Peripherals != 1 || c.Unclassified != 2 || c.UnknownBus != 1 {
		t.Fatalf("counts: %+v", c)
	}
}
func TestCompositeClassification(t *testing.T) {
	d := Device{Class: "00", InterfaceCount: "2", Interfaces: []Interface{{Class: "03"}, {Class: "08"}}}
	if d.Classification() != "peripheral" {
		t.Fatal(d.Classification())
	}
	d.Interfaces = append(d.Interfaces, Interface{Class: "09"})
	if d.Classification() != "hub" {
		t.Fatal(d.Classification())
	}
}

func TestUncertainInterfaceEvidence(t *testing.T) {
	d := Device{Class: "00", InterfaceCount: "2", Interfaces: []Interface{{Class: "03"}}}
	if d.Classification() != "unclassified" {
		t.Fatal("incomplete interface evidence classified as peripheral")
	}
	d.Interfaces = append(d.Interfaces, Interface{Class: "09"})
	if d.Classification() != "hub" {
		t.Fatal("positive hub evidence ignored")
	}
	for _, s := range []string{"0x1p2", "+12", "Inf", "NaN", ""} {
		if Speed(s) != "Unavailable" {
			t.Errorf("accepted %q", s)
		}
	}
}
