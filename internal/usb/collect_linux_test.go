//go:build linux

package usb

import (
	"golang.org/x/sys/unix"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCollectFixtureAndBoundary(t *testing.T) {
	root := t.TempDir()
	mkdir := func(p string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(root, p), 0755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(p, s string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, p), []byte(s), 0644); err != nil {
			t.Fatal(err)
		}
	}
	mkdir("bus/usb/devices")
	mkdir("devices/usb1/1-2/1-2:1.0")
	mkdir("bus/usb/drivers/example")
	write("devices/usb1/busnum", "1\n")
	write("devices/usb1/devpath", "0\n")
	write("devices/usb1/bDeviceClass", "09\n")
	write("devices/usb1/1-2/busnum", "1")
	write("devices/usb1/1-2/devpath", "2")
	write("devices/usb1/1-2/bDeviceClass", "00")
	write("devices/usb1/1-2/bNumInterfaces", "1")
	write("devices/usb1/1-2/product", strings.Repeat("a", 4097))
	write("devices/usb1/1-2/version", "2.00\u202e")
	write("devices/usb1/1-2/1-2:1.0/bInterfaceClass", "03")
	for link, target := range map[string]string{"usb1": "../../../devices/usb1", "1-2": "../../../devices/usb1/1-2", "1-2:1.0": "../../../devices/usb1/1-2/1-2:1.0", "2-1": "/etc"} {
		if err := os.Symlink(target, filepath.Join(root, "bus/usb/devices", link)); err != nil {
			t.Fatal(err)
		}
	}
	ds, err := Collect(root)
	if err == nil {
		t.Fatal("expected partial result")
	}
	if len(ds) != 2 {
		t.Fatalf("devices: %+v", ds)
	}
	if ds[1].Version != "" || ds[1].Product != "" || len(ds[1].Interfaces) != 1 || ds[1].Interfaces[0].Driver != "Unbound" || ds[1].Classification() != "peripheral" {
		t.Fatalf("device: %+v", ds[1])
	}
	if err := os.Symlink("/etc/passwd", filepath.Join(root, "devices/usb1/1-2/manufacturer")); err != nil {
		t.Fatal(err)
	}
	ds, err = Collect(root)
	if err == nil || ds[1].Manufacturer != "" {
		t.Fatalf("attribute escape: %+v %v", ds, err)
	}
}

func TestDriverStatesAndFixtureLinks(t *testing.T) {
	root := t.TempDir()
	for _, p := range []string{"bus/usb/devices", "bus/usb/drivers/example", "devices/usb1/1-2/1-2:1.0"} {
		if err := os.MkdirAll(filepath.Join(root, p), 0755); err != nil {
			t.Fatal(err)
		}
	}
	dir := filepath.Join(root, "devices/usb1/1-2/1-2:1.0")
	target, err := filepath.Rel(dir, filepath.Join(root, "bus/usb/drivers/example"))
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink(target, filepath.Join(dir, "driver")); err != nil {
		t.Fatal(err)
	}
	fd, err := unix.Open(root, unix.O_PATH|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(fd)
	d, err := openDir(fd, "devices/usb1/1-2/1-2:1.0")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if got := driver(fd, root, d, "devices/usb1/1-2/1-2:1.0"); got != "example" {
		t.Fatalf("driver %q", got)
	}
	bad := filepath.Join(root, "bus/usb/drivers/bad\x1bname")
	if err = os.Mkdir(bad, 0755); err != nil {
		t.Fatal(err)
	}
	badTarget, err := filepath.Rel(dir, bad)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Remove(filepath.Join(dir, "driver")); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink(badTarget, filepath.Join(dir, "driver")); err != nil {
		t.Fatal(err)
	}
	if got := driver(fd, root, d, "devices/usb1/1-2/1-2:1.0"); got != "Unavailable" {
		t.Fatalf("control character driver %q", got)
	}
	if err = os.Remove(filepath.Join(dir, "driver")); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink("/etc", filepath.Join(dir, "driver")); err != nil {
		t.Fatal(err)
	}
	if got := driver(fd, root, d, "devices/usb1/1-2/1-2:1.0"); got != "Unavailable" {
		t.Fatalf("escaped driver %q", got)
	}
}

func TestMalformedAttributesAndDeclaredPower(t *testing.T) {
	d := Device{VendorID: "1234", ProductID: "xyz!", Bus: "bad", Address: "7", Path: "2.bad", Class: "zz", Version: "2.00", Power: "900mA", InterfaceCount: "not-a-count"}
	validateDevice(&d)
	if d.VendorID != "1234" || d.ProductID != "" || d.Bus != "" || d.Address != "7" || d.Path != "" || d.Class != "" || d.Version != "2.00" || d.Power != "900mA" || d.InterfaceCount != "" {
		t.Fatalf("validation: %+v", d)
	}
	d.Power = "900 watts"
	validateDevice(&d)
	if d.Power != "" {
		t.Fatal("malformed power accepted")
	}
}

func TestRemovedInterfaceIsNotReportedUnbound(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "interface")
	if err := os.Mkdir(p, 0755); err != nil {
		t.Fatal(err)
	}
	fd, err := unix.Open(root, unix.O_PATH|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(fd)
	dir, err := openDir(fd, "interface")
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	if err = os.Remove(p); err != nil {
		t.Fatal(err)
	}
	if got := driver(fd, root, dir, "interface"); got != "Unavailable" {
		t.Fatalf("removed interface: %s", got)
	}
}
