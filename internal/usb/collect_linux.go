//go:build linux

package usb

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

var deviceName = regexp.MustCompile(`^(usb[0-9]+|[0-9]+-[0-9]+(\.[0-9]+)*)$`)
var interfaceName = regexp.MustCompile(`^([0-9]+-[0-9]+(?:\.[0-9]+)*):[0-9]+\.[0-9]+$`)

const maxAttribute = 4096

// Collect reads only approved attributes. root is /sys in production and a
// self-contained synthetic sysfs root in tests. No serial attribute is read.
func Collect(root string) ([]Device, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return nil, err
	}
	fd, err := unix.Open(root, unix.O_PATH|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	defer unix.Close(fd)
	bus, err := openDir(fd, "bus/usb/devices")
	if err != nil {
		return nil, errors.New("USB information is unavailable")
	}
	defer bus.Close()
	entries, err := bus.ReadDir(-1)
	if err != nil {
		return nil, errors.New("USB information could not be listed")
	}
	partial := false
	devices := map[string]*Device{}
	interfaces := map[string][]Interface{}
	for _, entry := range entries {
		name := entry.Name()
		if !deviceName.MatchString(name) && !interfaceName.MatchString(name) {
			continue
		}
		dir, rel, e := confinedDir(fd, root, filepath.Join("bus/usb/devices", name))
		if e != nil || !under(rel, "devices") {
			if dir != nil {
				dir.Close()
			}
			partial = true
			continue
		}
		if deviceName.MatchString(name) {
			d := &Device{Name: name, VendorID: attribute(dir, "idVendor"), ProductID: attribute(dir, "idProduct"), Manufacturer: attribute(dir, "manufacturer"), Product: attribute(dir, "product"), Bus: attribute(dir, "busnum"), Address: attribute(dir, "devnum"), Path: attribute(dir, "devpath"), Speed: attribute(dir, "speed"), Version: attribute(dir, "version"), Class: attribute(dir, "bDeviceClass"), Power: attribute(dir, "bMaxPower"), Subclass: attribute(dir, "bDeviceSubClass"), Protocol: attribute(dir, "bDeviceProtocol"), InterfaceCount: attribute(dir, "bNumInterfaces")}
			validateDevice(d)
			d.TopologyMismatch = !matchesName(*d)
			devices[name] = d
		} else {
			m := interfaceName.FindStringSubmatch(name)
			owner := m[1]
			if strings.HasSuffix(owner, "-0") {
				owner = "usb" + strings.TrimSuffix(owner, "-0")
			}
			in := Interface{Name: name, Class: attribute(dir, "bInterfaceClass"), Subclass: attribute(dir, "bInterfaceSubClass"), Protocol: attribute(dir, "bInterfaceProtocol"), Driver: driver(fd, root, dir, rel)}
			in.Class = hexValue(in.Class, 2)
			in.Subclass = hexValue(in.Subclass, 2)
			in.Protocol = hexValue(in.Protocol, 2)
			interfaces[owner] = append(interfaces[owner], in)
		}
		dir.Close()
	}
	result := make([]Device, 0, len(devices))
	for name, d := range devices {
		d.Interfaces = interfaces[name]
		sortInterfaces(d.Interfaces)
		result = append(result, *d)
	}
	Sort(result)
	if partial {
		return result, errors.New("some USB information could not be read")
	}
	return result, nil
}
func under(path, prefix string) bool {
	return path == prefix || strings.HasPrefix(path, prefix+string(filepath.Separator))
}
func openDir(root int, name string) (*os.File, error) {
	fd, e := unix.Openat2(root, name, &unix.OpenHow{Flags: unix.O_RDONLY | unix.O_DIRECTORY | unix.O_CLOEXEC, Resolve: unix.RESOLVE_BENEATH | unix.RESOLVE_NO_SYMLINKS | unix.RESOLVE_NO_MAGICLINKS})
	if e != nil {
		return nil, e
	}
	return os.NewFile(uintptr(fd), "usb-directory"), nil
}
func attribute(dir *os.File, name string) string {
	fd, e := unix.Openat2(int(dir.Fd()), name, &unix.OpenHow{Flags: unix.O_RDONLY | unix.O_CLOEXEC | unix.O_NONBLOCK, Resolve: unix.RESOLVE_BENEATH | unix.RESOLVE_NO_SYMLINKS | unix.RESOLVE_NO_MAGICLINKS})
	if e != nil {
		return ""
	}
	f := os.NewFile(uintptr(fd), "usb-attribute")
	defer f.Close()
	info, e := f.Stat()
	if e != nil || !info.Mode().IsRegular() {
		return ""
	}
	b, e := io.ReadAll(io.LimitReader(f, maxAttribute+1))
	if e != nil || len(b) > maxAttribute || !utf8.Valid(b) {
		return ""
	}
	s := strings.TrimSpace(string(b))
	if len(s) > 256 {
		return ""
	}
	for _, r := range s {
		if !unicode.IsPrint(r) {
			return ""
		}
	}
	return s
}

// confinedDir resolves links within the root in the kernel and verifies the
// opened directory, so changing links cannot redirect later attribute reads.
func confinedDir(rootFD int, root, name string) (*os.File, string, error) {
	fd, err := unix.Openat2(rootFD, name, &unix.OpenHow{Flags: unix.O_PATH | unix.O_DIRECTORY | unix.O_CLOEXEC, Resolve: unix.RESOLVE_IN_ROOT | unix.RESOLVE_NO_MAGICLINKS})
	if err != nil {
		return nil, "", err
	}
	f := os.NewFile(uintptr(fd), "usb-directory")
	path, err := os.Readlink(fmt.Sprintf("/proc/self/fd/%d", fd))
	if err != nil {
		f.Close()
		return nil, "", err
	}
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, "../") {
		f.Close()
		return nil, "", errors.New("outside root")
	}
	return f, rel, nil
}
func driver(rootFD int, root string, dir *os.File, rel string) string {
	var stat unix.Stat_t
	err := unix.Fstatat(int(dir.Fd()), "driver", &stat, unix.AT_SYMLINK_NOFOLLOW)
	if errors.Is(err, unix.ENOENT) {
		var state unix.Stat_t
		if unix.Fstat(int(dir.Fd()), &state) != nil || state.Nlink == 0 {
			return "Unavailable"
		}
		return "Unbound"
	}
	if err != nil || stat.Mode&unix.S_IFMT != unix.S_IFLNK {
		return "Unavailable"
	}
	f, p, err := confinedDir(rootFD, root, filepath.Join(rel, "driver"))
	if err != nil {
		return "Unavailable"
	}
	defer f.Close()
	if filepath.Dir(p) != filepath.Join("bus", "usb", "drivers") {
		return "Unavailable"
	}
	name := filepath.Base(p)
	if len(name) > 128 || !utf8.ValidString(name) {
		return "Unavailable"
	}
	for _, r := range name {
		if !unicode.IsPrint(r) {
			return "Unavailable"
		}
	}
	return name
}

func matchesName(d Device) bool {
	bus, err := strconv.ParseUint(d.Bus, 10, 32)
	if err != nil || bus == 0 {
		return false
	}
	prefix := strconv.FormatUint(bus, 10)
	if d.Path == "0" {
		return d.Name == "usb"+prefix
	}
	if d.Path == "" {
		return false
	}
	return d.Name == prefix+"-"+d.Path
}

var decimalAttribute = regexp.MustCompile(`^[0-9]+$`)
var versionAttribute = regexp.MustCompile(`^[0-9]+\.[0-9]+$`)
var powerAttribute = regexp.MustCompile(`^[0-9]+[[:space:]]*mA$`)

func hexValue(v string, width int) string {
	if len(v) != width {
		return ""
	}
	if _, err := strconv.ParseUint(v, 16, width*4); err != nil {
		return ""
	}
	return v
}
func decimalValue(v string) string {
	if !decimalAttribute.MatchString(v) {
		return ""
	}
	if _, err := strconv.ParseUint(v, 10, 32); err != nil {
		return ""
	}
	return v
}
func validateDevice(d *Device) {
	d.VendorID = hexValue(d.VendorID, 4)
	d.ProductID = hexValue(d.ProductID, 4)
	d.Class = hexValue(d.Class, 2)
	d.Subclass = hexValue(d.Subclass, 2)
	d.Protocol = hexValue(d.Protocol, 2)
	d.Bus = decimalValue(d.Bus)
	d.Address = decimalValue(d.Address)
	d.InterfaceCount = decimalValue(d.InterfaceCount)
	if !versionAttribute.MatchString(d.Version) {
		d.Version = ""
	}
	if !powerAttribute.MatchString(d.Power) {
		d.Power = ""
	}
	if d.Path != "0" {
		for _, p := range strings.Split(d.Path, ".") {
			if decimalValue(p) == "" || p == "0" {
				d.Path = ""
				break
			}
		}
	}
}
