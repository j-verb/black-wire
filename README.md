# BLACKWIRE // v0.2.1

A ridiculous, cinematic, passive network monitor for Linux terminal ricing.
Written in Go, with no third-party dependencies.

## Build

Requires Go 1.20+ and a little-endian Linux machine (x86_64 or ARM64 recommended).

```sh
go test ./...
go build -o blackwire .
./blackwire
```

For desktop screenshots, try the simulated mode:

```sh
./blackwire -demo -theme cyan
./blackwire -demo -theme amber
./blackwire -demo -theme purple
```

The available themes are green, amber, cyan, red, purple and white.

## Globe mode (new in v0.2.0)

```sh
./blackwire -globe -demo -theme green
./blackwire -globe-only -demo -theme cyan -speed 30
./blackwire -globe -theme amber
./blackwire -globe -static
```

The orthographic rotating wireframe globe uses Unicode Braille characters
for high resolution. It scales to your terminal automatically (16x6
minimum, recommended 60x20 or larger); wide terminals show remote socket
peers alongside it. The original socket graph remains the default view.
Use a monospace font with Braille support for best results.

In v0.2.1, visible peer markers in `-globe` mode have IP address labels.
Labels track the rotating globe and appear beside the associated dot.
If a label would hit the terminal edge or another label/marker, it is
omitted rather than cut off. For many peers, widen the window. Use
`-no-labels` to hide the labels. `-globe-only` remains a clean,
unlabeled widget.

Live mode uses real socket peers but their locations on the globe are
stable schematic positions derived from their addresses, NOT physical
locations. The local marker and links are decorative, not geographic or
traffic measurements. Demo mode uses simulated data. No IP geolocation
lookup, scans or network requests are performed.

## Controls and options

- Ctrl+C restores the terminal and exits.
- `-globe`: rotating globe with statistics.
- `-globe-only`: minimal globe, with mode and schematic-location disclosure.
- `-speed 18`: rotation in degrees per second (0 to 360).
- `-static`: freeze globe rotation.
- `-no-labels`: hide peer IP labels in globe mode.
- `-demo`: clearly labeled simulated data using reserved documentation addresses.
- `-theme green`: choose a color scheme.
- `-interval 2s`: connection table refresh interval (500ms minimum).
- `-plain`: stop decorative link pulses.
- `-no-color`: turn off ANSI colors.
- `-once`: print a single snapshot (rates are zero without two samples).
- `-version`: print the version.
- `-h`: show all options.

## Optional installation

```sh
mkdir -p ~/.local/bin
install -m 755 blackwire ~/.local/bin/blackwire
```

If ~/.local/bin is in your PATH, run blackwire from any directory.

## What the display means

The local host is linked to remote IP addresses grouped from Linux's
/proc/net/tcp, tcp6, udp and udp6 tables. T counts TCP sockets (including
non-established states); U counts connected UDP sockets. Brackets show
remote port numbers where terminal width allows. Listening sockets and
unconnected UDP sockets are excluded.

RX/TX are the change in non-loopback interface counters across samples.
They are aggregate interface rates, not per-connection traffic. Virtual
interfaces may count some traffic more than once. The animated arrows are
a visual effect, not a measurement of packet direction or link activity.

No root access, external services, port scanning, DNS requests, or packet
capture are required. The display is limited to sockets visible in the
current network namespace. No connection history is written to disk.

Potential future versions:
interactive theme switching, peer details, connection history, process
names where permissions allow and configurable borderless layouts.

## Build status

Source and tests are supplied. The Go toolchain was not available in the
authoring environment, so compilation and Go tests remain unverified.
