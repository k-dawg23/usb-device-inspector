# USB Device Inspector

A Linux desktop utility for exploring USB device entries, their connection hierarchy, interfaces and drivers. A One Week Builds project. This is development software; formal acceptance and a release are still pending.

The intended primary platform is Linux x86-64 on Ubuntu Studio 24.04 LTS with X11. Other distributions and display systems have not been accepted. The program reads Linux USB sysfs locally, without elevation, external databases, network connections or serial-number collection. It does not access peripheral contents or change USB configuration.

## Build and run

Build from source with Go 1.27.4, Fyne 2.8.3, CGO, a C compiler, pkg-config, and the native OpenGL and X11 development libraries. On Ubuntu 24.04 the development packages used by CI are `build-essential`, `pkg-config`, `libgl1-mesa-dev`, `xorg-dev`, `libxxf86vm-dev`, `libwayland-dev`, and `libxkbcommon-dev`. Build and launch as an ordinary user:

Check the active Go version first; this project requires Go 1.27.4. If multiple Go installations are present, adjust your `PATH` to put the required version first, or replace `go` below with the path to that version's executable. `GOTOOLCHAIN=local` uses the selected executable without downloading a different toolchain.

```sh
go version
GOTOOLCHAIN=local CGO_ENABLED=1 go build -o usb-device-inspector . && ./usb-device-inspector
```

A compatible graphical display, graphics driver and runtime libraries are required. Release-specific dependencies and installation instructions have not yet been verified.

## Usage

Select an entry in the USB hierarchy to see its available details. Expand or collapse hubs and use the split divider to resize the panels. Press Refresh to collect a new snapshot. Selection clears on refresh because a connection path alone cannot reliably identify a device that may have been replaced. Incomplete paths appear in a separate group. Counts describe sysfs entries, including logical root hubs; they do not necessarily represent physical enclosures. Entries with insufficient class information are unclassified, and unknown bus numbers are counted separately.

To use the hierarchy with a keyboard, Tab to **Focus tree (Space)** and press Space. Use Up and Down to move, Right to expand a branch, Left to collapse it, and Space to select an entry and show its details. Tab returns to the buttons. The **Keyboard help** button also displays this sequence in the application.

The displayed speed is the current kernel-reported negotiated signalling rate. Recognised rates are labelled Low Speed (1.5 Mbps), Full Speed (12 Mbps), High Speed (480 Mbps), SuperSpeed (5 Gbps), and SuperSpeedPlus (10 or 20 Gbps); other valid rates are shown numerically. It is not measured throughput or proof of the device's maximum capability. USB specification version does not establish maximum speed. Different speeds on a path can be normal; shared upstream capacity may affect performance, but these observations do not diagnose a bottleneck or fault. Declared maximum power is reported configuration information, not measured consumption.

Sysfs attributes can be absent, malformed or inaccessible, and devices can disappear during refresh. The app presents unavailable information where possible. Driver states distinguish an absent link from one that cannot be resolved. Automatic hotplug monitoring, USB traffic inspection, performance measurement, peripheral data access and export are outside scope. The Fedora CI container is build and test evidence, not native desktop validation.

Licensed under the [MIT License](LICENSE).
