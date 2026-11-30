# USB Device Inspector

A Linux desktop utility for exploring USB device entries, their connection hierarchy, interfaces and drivers. A One Week Builds project.

![USB Device Inspector showing a selected C-1U device and its connection details](assets/screenshot.png)

## Platform and requirements

The release is for Linux x86-64 and requires Linux kernel 5.6 or newer with the `openat2` system call available and permitted by the security policy. This kernel requirement alone does not guarantee compatibility with every distribution or desktop environment. Native verification was performed on Ubuntu Studio 24.04 LTS using X11; Ubuntu 24.04 CI and Fedora 45 container CI provide separate build and test evidence, not native Fedora desktop or Wayland verification.

A working graphical desktop, graphics driver and OpenGL support are required. The executable is dynamically linked: on the primary environment its libraries include glibc, `libwayland-client.so.0`, `libGL.so.1`, `libGLX.so.0`, `libGLdispatch.so.0`, `libX11.so.6`, and their dependencies. The desktop and graphics stack provide other libraries that may be loaded at runtime. Library availability and compatibility vary between distributions; these observations do not establish requirements for every system.

## Install and run

Download `usb-device-inspector-v1.0.0-linux-amd64.tar.gz` and its `.sha256` file from the release, then run the following in the download directory as an ordinary user:

```sh
sha256sum -c usb-device-inspector-v1.0.0-linux-amd64.tar.gz.sha256
tar -xzf usb-device-inspector-v1.0.0-linux-amd64.tar.gz
cd usb-device-inspector-v1.0.0-linux-amd64
./usb-device-inspector
```

No installer or elevated execution is required. The application reads Linux USB sysfs locally, without external databases, network connections or serial-number collection. It does not access peripheral contents or change USB configuration.

## Build from source

Build with Go 1.27.4, Fyne 2.8.3, CGO, a C compiler, pkg-config, and the native OpenGL and X11 development libraries. On Ubuntu 24.04 the development packages used by CI are `build-essential`, `pkg-config`, `libgl1-mesa-dev`, `xorg-dev`, `libxxf86vm-dev`, `libwayland-dev`, and `libxkbcommon-dev`. These are build prerequisites, not all runtime requirements.

Check the active Go version first; this project requires Go 1.27.4. If multiple Go installations are present, adjust your `PATH` to put the required version first, or replace `go` below with the path to that version's executable. `GOTOOLCHAIN=local` uses the selected executable without downloading a different toolchain. Build and launch as an ordinary user:

```sh
go version
GOTOOLCHAIN=local CGO_ENABLED=1 go build -o usb-device-inspector . && ./usb-device-inspector
```

## Usage

Select an entry in the USB hierarchy to see its available details. Expand or collapse hubs and use the split divider to resize the panels. Press Refresh to collect a new snapshot. Selection clears on refresh because a connection path alone cannot reliably identify a device that may have been replaced. Incomplete paths appear in a separate group. Counts describe sysfs entries, including logical root hubs; they do not necessarily represent physical enclosures. Entries with insufficient class information are unclassified, and unknown bus numbers are counted separately.

To use the hierarchy with a keyboard, Tab to **Focus tree (Space)** and press Space. Use Up and Down to move, Right to expand a branch, Left to collapse it, and Space to select an entry and show its details. Tab returns to the buttons. The **Keyboard help** button also displays this sequence in the application.

The displayed speed is the current kernel-reported negotiated signalling rate. Recognised rates are labelled Low Speed (1.5 Mbps), Full Speed (12 Mbps), High Speed (480 Mbps), SuperSpeed (5 Gbps), and SuperSpeedPlus (10 or 20 Gbps); other valid rates are shown numerically. It is not measured throughput or proof of the device's maximum capability. USB specification version does not establish maximum speed. Different speeds on a path can be normal; shared upstream capacity may affect performance, but these observations do not diagnose a bottleneck or fault. Declared maximum power is reported configuration information, not measured consumption.

Sysfs attributes can be absent, malformed or inaccessible, and devices can disappear during refresh. The app presents unavailable information where possible. Driver states distinguish an absent link from one that cannot be resolved. Automatic hotplug monitoring, USB traffic inspection, performance measurement, peripheral data access and export are outside scope.

Licensed under the [MIT License](LICENSE).
