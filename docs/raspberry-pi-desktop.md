# Desktop on a Raspberry Pi

`flight-tracker-desktop` is the same board as the headless server, drawn in a window by [Wails v2.17.3](https://github.com/wailsapp/wails/tree/v2.17.3). Wails serves the pages inside the process on its `wails://` scheme. The desktop build does not listen on a TCP port and it does not start Chromium.

The headless `flight-tracker` binary is still built by `just build-pi` and `just build-pi2`. Use it when this window does not fit. See [Fallback](#fallback).

The choice of Wails v2, and of a separate module, is recorded in [ADR 0004](adr/0004-wails-v2-desktop.md).

## Support statement

Nothing in this repository has been run on a real Raspberry Pi. CI builds both Pi binaries and launches them under QEMU, with `QEMU_CPU=arm1176` for the ARMv6 binary and `QEMU_CPU=cortex-a53` for the arm64 binary. A launch shows that the process starts and loads its libraries. It does not show that a window renders on the board, how much RAM it uses, or whether the GPU helps.

| Board | What to build | Operating system |
| --- | --- | --- |
| Pi Zero or Zero W | `just build-desktop-pi` | Raspberry Pi OS Trixie, 32-bit, with desktop |
| Pi Zero 2 W | `just build-desktop-pi2` | Raspberry Pi OS Trixie, 64-bit, with desktop |
| Pi Zero 2 W, 32-bit OS | `just build-desktop-pi` | Raspberry Pi OS Trixie, 32-bit, with desktop |

Both targets are **go with limits**. Memory on 512 MB is unmeasured. A Raspberry Pi engineer has said a modern local browser is not possible in 512 MB on a Zero 2 W ([forum thread](https://forums.raspberrypi.com/viewtopic.php?t=373517&view=print)). WebGL and GPU acceleration are unverified. If the window is blank, use the software-rendering settings in [Memory](#memory).

The desktop binary is linked against Trixie, so it needs Trixie's glibc (2.41) or newer. It does not run on Bookworm.

Expected on a Zero or Zero W: the ARMv6 binary from `just build-desktop-pi`, on 32-bit Raspberry Pi OS Trixie with a desktop session. Expected on a Zero 2 W: the arm64 binary from `just build-desktop-pi2` on 64-bit Trixie with a desktop session, or the ARMv6 binary on 32-bit Trixie.

These are **unsupported**:

- Wails v3 on ARMv6. v3 on a Zero 2 W is not recommended and is untested.
- A 64-bit OS on a Zero or Zero W. Those boards cannot run arm64. Only the Zero 2 W can.
- webkit2gtk-4.0. Trixie does not ship it. The build uses WebKitGTK 4.1 (`-tags webkit2_41`).
- Debian armhf (ARMv7) packages on ARMv6.
- Raspberry Pi OS Lite, or any image with no desktop session. Wails needs a GTK display.
- A Debian cross toolchain for ARMv6 without a Raspbian sysroot and ARMv6 C flags. `GOARM=6` alone is not enough. Debian's armhf compiler defaults to ARMv7 and the binary dies with SIGILL on a Pi Zero.
- Wails v3 `purego` on armhf. That build uses the armel loader, not the armhf one.
- Raspberry Pi OS older than Trixie for this desktop binary, including Bookworm, because of glibc. The headless server binary does not have that limit.

## Screen

1024 by 600 is the panel size, about 410 by 260 mm. CI tests that size. The window opens at 1024 by 600, full screen and frameless, so on that panel it covers the whole display, including the strip a desktop panel would otherwise use. A larger screen still gets a full-screen window.

The type is set for reading across the room, in CSS pixels:

- `--text-floor: 20px` is the smallest visible text. Labels and badges use it.
- `--text-body: 24px` is body and secondary text.
- `--text-key: 48px` is the airport codes, times, and flight numbers on Month and Timeline. Next flights uses 40px for those values and for the countdown, so both cards fit on the panel.

The views are switched from a 104 pixel rail on the left edge, so every view keeps the full 600 pixel height. The rail shows the home airport at the top, then Next, Month, and Timeline, and Settings at the bottom. Each is an icon over a label, about 92 by 88 pixels, and the current one is filled gold. The board name and the old subtitle are not drawn. Month puts the month name and two 76 by 56 pixel arrows above the grid. Next flights splits the height between its two cards and keeps both inside the 600 pixel height. Each card puts the flight on the left and a 160 pixel QR code, about 64 mm, on the right. Month and Timeline can be taller than the panel. One finger scrolls them. Timeline and the pairing overlay each keep two 80 by 80 pixel Up and Down buttons on the right. A tap moves the page by about 70 percent of the panel height. Both views reserve a right-hand gutter so those buttons do not cover a pairing, a leg label, a timestamp, or a header control. A timeline trip of two or more legs is drawn one leg per row, so flight numbers, times, and layover labels stay on one line beside that gutter. A one-leg trip stays on a single horizontal track.

Touch is the way to move around. The page has one vertical scroller (`touch-action: pan-y` on `html` and `body`), `overscroll-behavior: contain`, and `user-select: none`. Controls are at least 48 by 48 CSS pixels: the rail tabs, the month arrows, the pairing bars, the sheet close control, the timeline rows, the Timeline scroll buttons, the pairing overlay scroll buttons, and the Settings buttons. Exit app and Cancel are 72 pixels tall. A horizontal swipe on the month grid still changes the month. There is no control that works only on hover or with the mouse wheel. The scrollbar is hidden; scrolling still works.

The frameless window does not use `--wails-draggable`, so a touch does not drag the window. Wails only starts a window drag when an element sets that property to `drag`, and the board never does. The production build leaves the WebKit context menu off. That does not block scrolling. GPU policy stays on demand (`WebviewGpuPolicyOnDemand`).

On the Pi, keep one CSS pixel equal to one panel pixel. The session script sets `GDK_SCALE=1` and `GDK_DPI_SCALE=1` unless `~/.config/flight-tracker/env` already set them. If a finger lands on the wrong part of the screen, map the touch device to the panel in the compositor. For labwc, in `~/.config/labwc/rc.xml`:

```xml
<libinput>
  <device>
    <mapToOutput>HDMI-A-1</mapToOutput>
  </device>
</libinput>
```

Use the output name `xrandr` prints. A rotated panel needs the same rotation on the touch device. This check has not been run on the physical panel, and it has not been run with a finger on Pi hardware.

`scripts/check_fit_1024x600.sh` loads every view in a 1024 by 600 viewport, under Xvfb for the desktop binary and in headless Chrome for the web pages. Both run the same measurement. It fails on horizontal overflow, an element clipped on the left or right, visible text under 20px, an interactive box under 48 by 48, a pairing bar covering a day number, content the scroller cannot reach, or a non-scrolling box with `overflow: hidden` or `clip` that clips its own children. A visible text box with no height fails too. On Next flights, both cards and both QR codes must sit inside the 1024 by 600 viewport. On Timeline, a flight number, a time, an airport code, or a layover label that wraps onto a second line, or that overlaps another label, fails the check. The same check requires the Up and Down buttons, a touch target of at least 64 by 64, no overlap with Timeline content, and `scrollWidth` at most 1024. Other views may scroll vertically. Chrome also sends a synthetic touch swipe and checks that `scrollTop` moves. On Timeline it also clicks Down, writes a 1024 by 600 screenshot, then clicks Up. The desktop binary reports the WebKit measurement when `FLIGHT_TRACKER_FIT_PROBE=1`, including a report after the Down button and a second report after it scrolls to the bottom. WebKitGTK does not expose Chrome's touch-input command to the page, so the window check scrolls in script and Chrome is the one that injects the touch points.

```bash
bash scripts/check_fit_1024x600.sh /tmp/fit-1024x600
```

## Exit the window

The window is full screen and has no title bar, so it has no close control of its own. Tap **Settings** at the bottom of the left rail, then **Exit app**. A second screen asks to confirm, with **Cancel** and **Exit app** apart, so a stray tap does not close the board. Confirming calls Wails `runtime.Quit` and the process exits. The autostart entry opens it again at the next login, or run `/usr/local/bin/flight-tracker-desktop-session`.

Only the desktop window has this button. The headless server shows Settings without it, and it does not serve `POST /settings/exit`, so a browser on the network cannot stop the server.

## Packages

On the Pi, install the WebKitGTK 4.1 runtime. It pulls GTK 3 and the other libraries the binary is linked against (`libwebkit2gtk-4.1.so.0`, `libgtk-3.so.0`). Calendar fetches over HTTPS use the system CA store.

```bash
sudo apt-get update
sudo apt-get install -y libwebkit2gtk-4.1-0 ca-certificates
```

On Trixie the GTK package name may be `libgtk-3-0t64`. Installing `libwebkit2gtk-4.1-0` selects the right one. [Debian's package page](https://packages.debian.org/trixie/libwebkit2gtk-4.1-0) describes the same library. Raspberry Pi OS 32-bit takes it from the [Raspbian archive](https://archive.raspbian.org/raspbian/).

The build machine needs Docker for the Pi binaries. A native desktop build also needs the headers:

```bash
sudo apt-get install -y gcc pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev
```

Wails' own build notes are in the [v2 building guide](https://v2.wails.io/docs/gettingstarted/building/).

## Build

From the repository root, with [just](https://github.com/casey/just) and Go 1.27:

```bash
just build-desktop
just build-desktop-pi
just build-desktop-pi2
just build-desktop-all
```

| Recipe | Result |
| --- | --- |
| `just build-desktop` | Native window for this Linux machine. On the CI runner that is x86_64. |
| `just build-desktop-pi` | `bin/flight-tracker-desktop-linux-armv6`, built in a Raspbian Trixie armhf rootfs. |
| `just build-desktop-pi2` | `bin/flight-tracker-desktop-linux-arm64`, built in a Debian Trixie arm64 rootfs. |
| `just build-desktop-all` | Both Pi binaries. |

GitHub Actions publishes the 64-bit Zero 2 W pair. See [Release](#release).

`just build-pi`, `just build-pi2`, and `just build-pi-all` are unchanged. Those are the static headless server.

The desktop module is `desktop/`. It depends on Wails. The root module does not. `go build ./cmd/flight-tracker` with `CGO_ENABLED=0` still does not link Wails.

The Pi build command inside the rootfs is:

```bash
CGO_ENABLED=1 go build -trimpath -tags "desktop,production,webkit2_41"
```

`desktop` links the Wails window. Without it the binary links libc and not WebKit. `production` keeps Wails off its dev HTTP server. `webkit2_41` selects WebKitGTK 4.1. The ARMv6 build also sets `GOARM=6` and compiles C with `-march=armv6zk -mcpu=arm1176jzf-s -mfpu=vfp -mfloat-abi=hard -marm`.

`just dev-desktop` builds the native window and opens the example flights. `just check-desktop` builds it and checks that it stays up under Xvfb with no listening socket of its own. `just check-desktop-pi` and `just check-desktop-pi2` do that launch inside the rootfs. The ARMv6 one sets `QEMU_CPU=arm1176` (qemu's `-cpu arm1176`; binfmt has no argv for `-cpu`). The arm64 one sets `QEMU_CPU=cortex-a53`.

## Release

GitHub Actions builds the Pi Zero 2 W binaries and attaches them to a [release](https://github.com/samuel-poirier/flight-tracker/releases). Download the assets from that page. The workflow is [release.yml](../.github/workflows/release.yml).

| Asset | Recipe |
| --- | --- |
| `flight-tracker-linux-arm64` | `just build-pi2` |
| `flight-tracker-desktop-linux-arm64` | `just build-desktop-pi2` |
| `SHA256SUMS` | SHA-256 of those two files |

The release is the 64-bit Zero 2 W pair. ARMv6 builds stay on the development machine: `just build-pi` and `just build-desktop-pi`.

Push a tag that starts with `v`:

```bash
git tag vX.Y.Z
git push origin vX.Y.Z
```

Replace `vX.Y.Z` with the version, for example `v0.1.0`. That push runs the Release workflow. The workflow checks out the tag and uploads the three assets onto its release. Running the workflow again for the same tag replaces those assets.

To cut or rebuild a release from the GitHub UI, open **Actions**, choose **Release**, then **Run workflow**. Run it from `main`. The tag field is required, and that tag must already be on the repository. The workflow checks out the tag you enter and updates the release for it.

A pull request runs the same two recipes and uploads one workflow artifact named `pi-zero-2w`. A tag push and **Run workflow** are what publish. A pull request leaves the Releases page unchanged.

After the three files are in one directory, check them:

```bash
sha256sum -c SHA256SUMS
```

Install the desktop binary with the steps in [Install](#install). Install the headless binary with the steps in [Deploy to a Raspberry Pi Zero](../README.md#deploy-to-a-raspberry-pi-zero).

## Install

Copy the matching binary to the Pi. `pi@raspberrypi.local` below is a placeholder, not a real host.

```bash
scp bin/flight-tracker-desktop-linux-armv6 pi@raspberrypi.local:/tmp/flight-tracker-desktop
scp packaging/flight-tracker-desktop-session pi@raspberrypi.local:/tmp/flight-tracker-desktop-session
ssh pi@raspberrypi.local sudo install -m 0755 /tmp/flight-tracker-desktop /usr/local/bin/flight-tracker-desktop
ssh pi@raspberrypi.local sudo install -m 0755 /tmp/flight-tracker-desktop-session /usr/local/bin/flight-tracker-desktop-session
```

Use `bin/flight-tracker-desktop-linux-arm64` on a 64-bit Zero 2 W.

Flags and `FLIGHT_TRACKER_*` variables match the headless server. `FLIGHT_TRACKER_ADDR` is accepted and ignored. One calendar source is still required. Put it in a file the session script reads, not in the shell history of a shared account if you can avoid it:

```bash
mkdir -p ~/.config/flight-tracker
chmod 700 ~/.config/flight-tracker
printf "%s\n" "FLIGHT_TRACKER_ICS_URL='<the secret address>'" > ~/.config/flight-tracker/env
chmod 600 ~/.config/flight-tracker/env
```

To try the example before a calendar is configured, run `/usr/local/bin/flight-tracker-desktop --demo`. The iCal address is a secret. The program does not print it.

## Run

```bash
/usr/local/bin/flight-tracker-desktop-session
```

The session script loads `~/.config/flight-tracker/env` when that file exists, then execs the window. The window starts full screen and frameless (`WindowStartState` fullscreen, and `Frameless`).

## Start full screen on boot

Use Raspberry Pi OS with the desktop, and turn on desktop autologin in `raspi-config` so a session exists after boot. Lite has no session, so this window cannot start.

Copy the autostart entry:

```bash
mkdir -p ~/.config/autostart
cp packaging/flight-tracker-desktop.desktop ~/.config/autostart/flight-tracker-desktop.desktop
```

Do that copy on the Pi, from a checkout, or paste the file. The entry runs `/usr/local/bin/flight-tracker-desktop-session`. It sets no `OnlyShowIn`, so the same file is valid for Wayland and for X11.

Raspberry Pi OS desktop uses labwc on Wayland. That session starts XDG autostart entries (through `lxsession-xdg-autostart` or the session's equivalent), which reads `~/.config/autostart`. If you switch the Pi to X11 in `raspi-config`, the X11 session reads that same directory.

If a session does not start XDG entries, add this line to `~/.config/labwc/autostart`:

```text
/usr/local/bin/flight-tracker-desktop-session
```

## Uninstall

```bash
rm -f ~/.config/autostart/flight-tracker-desktop.desktop
sudo rm -f /usr/local/bin/flight-tracker-desktop /usr/local/bin/flight-tracker-desktop-session
```

Remove the `flight-tracker-desktop-session` line from `~/.config/labwc/autostart` if you added it. Delete `~/.config/flight-tracker` when you also want the calendar address gone. That file is the secret.

## Memory

512 MB is unmeasured for this window. WebKit uses extra processes (`WebKitWebProcess`, `WebKitNetworkProcess`, and on some builds `WebKitGPUProcess`) on top of the desktop session. Give the board swap before the first launch so a short spike does not kill the session:

```bash
sudo sed -i 's/^CONF_SWAPSIZE=.*/CONF_SWAPSIZE=1024/' /etc/dphys-swapfile
sudo dphys-swapfile setup
sudo dphys-swapfile swapon
```

Do not leave Chromium open beside this window.

If the window is blank, or the process is killed while drawing, force software rendering. Add these lines to `~/.config/flight-tracker/env`:

```bash
WEBKIT_DISABLE_COMPOSITING_MODE=1
LIBGL_ALWAYS_SOFTWARE=1
```

`gpu_mem=16` in `/boot/firmware/config.txt` (or `/boot/config.txt` on an older layout) leaves more RAM for the system. That does not enable GPU drawing. WebGL and GPU acceleration are unverified, so do not treat a lower `gpu_mem` as a rendering fix.

## Fallback

If the window will not stay up, run the headless server on the Pi and open the page from another device on the same private network. Build that binary with `just build-pi` or `just build-pi2`, as described in the README section [Deploy to a Raspberry Pi Zero](../README.md#deploy-to-a-raspberry-pi-zero). It is static, it does not need WebKit, and it listens on `FLIGHT_TRACKER_ADDR` (default `:8080`). The page has no login. Keep that port on a private network.
