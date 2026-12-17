# Desktop window uses Wails v2

The board should open full screen on a Raspberry Pi without a separate web server and without Chromium. Wails v2 embeds WebKitGTK 4.1 and serves the existing HTTP handler inside the process. Wails v3 is not used: it crashed on an emulated ARM1176, and `linux/arm` is not a supported v3 target. The desktop code lives in its own module so the headless server stays on the standard library and can still run when the window does not fit in memory.

## Considered options

Wails v3, a Chromium kiosk pointed at the headless server, and adding the Wails module to the root `go.mod`.

## Consequences

The desktop binary needs GTK 3 and `libwebkit2gtk-4.1`. The Pi Zero build has to be linked in a Raspbian armhf rootfs, with ARMv6 C flags, or it will not run on ARM1176. Nothing in this repository has been run on a real Pi, and memory use on 512 MB is unmeasured.
