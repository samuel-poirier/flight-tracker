# Raspberry Pi kiosk

This page is how to start the flight tracker on boot and show it full screen in Chromium on Raspberry Pi OS Bookworm with the desktop. The build flags and the board's configuration variables live in the [README](../README.md#deploy-to-a-raspberry-pi-zero). Nothing in this repository was run on Raspberry Pi hardware. The installer was exercised with `--sysroot` and in a Debian bookworm chroot.

`pi@raspberrypi.local` on this page is a placeholder. Use the hostname and account you set in Raspberry Pi Imager.

## Image

Use [Raspberry Pi Imager](https://github.com/raspberrypi/rpi-imager) and a Raspberry Pi OS image with the desktop. The Lite image has no Chromium session to attach the kiosk to.

| Board | Image | Binary |
| --- | --- | --- |
| Raspberry Pi Zero or Zero W | Raspberry Pi OS (32-bit) with desktop | `just build-pi` (`bin/flight-tracker-linux-armv6`) |
| Raspberry Pi Zero 2 W | Raspberry Pi OS (64-bit) with desktop | `just build-pi2` (`bin/flight-tracker-linux-arm64`) |

A Zero 2 W can also run the 32-bit image. That userland is `armhf`, so the installer selects the armv6 binary even when `uname -m` prints `aarch64` because the kernel is 64-bit. `dpkg --print-architecture` is the check that matches the binary. `just deploy-pi` copies both binaries and the installer chooses.

In Imager's OS customization (the gear icon before you write the card):

1. Set the hostname to `raspberrypi`, or another name you will remember. The examples use `raspberrypi`.
2. Set a username and password. The examples use the username `pi`.
3. Enter the Wi-Fi name and password for the network the Pi will join.
4. Set the locale.
5. Enable SSH and choose password authentication.

Write the card, boot the Pi, and wait until `ssh pi@raspberrypi.local` connects. The first boot can take a few minutes.

## Memory

The original Zero, the Zero W, and the Zero 2 W each have 512 MB of RAM. Chromium on a 512 MB Zero or Zero W is very tight. On ARMv6 it can be unusably slow, and the browser can be killed before the page is drawn. The Zero 2 W is also 512 MB. A 64-bit OS uses a bit more RAM than a 32-bit OS, so the Zero 2 W can fail the same way, just less often.

Raspberry Pi OS swap is `dphys-swapfile`. To give the browser a gigabyte of swap, set `CONF_SWAPSIZE=1024` in `/etc/dphys-swapfile`, then run:

```bash
sudo dphys-swapfile setup
sudo dphys-swapfile swapon
```

Swap on the SD card is slow and wears the card. `zram-tools` compresses RAM instead:

```bash
sudo apt-get install zram-tools
sudo systemctl enable --now zramswap
```

On a 512 MB board, zram can still be too small for Chromium. If the browser cannot stay up, skip the kiosk and open the board from another computer on the same network: `http://raspberrypi.local:8080`. A lighter browser on the Pi, such as the `epiphany-browser` package (GNOME Web) or `surf`, is a manual substitute. The installer does not configure those. `surf` is an X11 program, so it fits an X11 session better than the labwc default.

## Build and copy

On the development machine, from the repository root, with Go 1.27 and [just](https://github.com/casey/just):

```bash
just build-pi-all
just deploy-pi host=pi@raspberrypi.local
```

`just deploy-pi` builds both binaries, then copies `bin/flight-tracker-linux-armv6`, `bin/flight-tracker-linux-arm64`, and `scripts/pi` to `~/flight-tracker-deploy` on the Pi. It does not install them until you pass `install=1`:

```bash
just deploy-pi host=pi@raspberrypi.local install=1
```

That runs `sudo bash ~/flight-tracker-deploy/scripts/pi/install.sh` over SSH. You can also copy the directory yourself and run the installer on the Pi.

## What the installer does

`scripts/pi/install.sh` is safe to run again. A second run leaves files that already match, and it does not overwrite `/etc/flight-tracker.env` or `/etc/flight-tracker-kiosk.env` if they exist, so a calendar URL you added stays put.

It reads `/proc/device-tree/model` and `uname -m`, and on a real Pi it also reads `dpkg --print-architecture`. A model string that is a Zero or Zero W, and not a Zero 2, always selects the armv6 binary. If the matching file is missing it exits with an error that names the path and the `just` recipe (`just build-pi` or `just build-pi2`).

On the Pi it then:

1. Creates a system user `flight-tracker` with shell `/usr/sbin/nologin` when that user does not exist.
2. Installs the chosen binary at `/opt/flight-tracker/flight-tracker`.
3. Writes `/etc/flight-tracker.env` (mode 640, group `flight-tracker`) with `FLIGHT_TRACKER_DEMO=1` when the file is absent, so the first boot shows the built-in board. Replace that with a calendar source from the [README configuration](../README.md#configuration). The iCal URL is a secret. Keep it in this file, not in git.
4. Writes `/etc/flight-tracker-kiosk.env` with `FLIGHT_TRACKER_KIOSK_URL=http://127.0.0.1:8080` when the file is absent. That URL matches the default listen address `:8080` (`FLIGHT_TRACKER_ADDR`). If you change the listen port, change this URL too.
5. Installs `scripts/pi/kiosk.sh` at `/usr/local/bin/flight-tracker-kiosk` and `scripts/pi/flight-tracker-kiosk.desktop` at `/etc/xdg/autostart/flight-tracker-kiosk.desktop`.
6. Installs and enables `scripts/pi/flight-tracker.service`.
7. Installs the `chromium` and `unclutter` packages when they are missing. Pass `--skip-packages` to leave packages alone.
8. Turns on desktop autologin and turns off screen blanking with `raspi-config` when that command exists.
9. Installs a blank cursor theme and points the session at it.

Run it as root. `sudo` from the desktop account lets `raspi-config` see that account as `SUDO_USER`. If you are already root and `SUDO_USER` is empty, pass `--user` with the desktop account:

```bash
sudo bash ~/flight-tracker-deploy/scripts/pi/install.sh --user pi
```

`--dry-run` prints every action and changes nothing:

```bash
sudo bash ~/flight-tracker-deploy/scripts/pi/install.sh --dry-run
```

### Service

The unit waits for the network, runs as `flight-tracker`, and restarts after a failure:

```ini
[Unit]
Description=Flight tracker board
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=flight-tracker
Group=flight-tracker
WorkingDirectory=/opt/flight-tracker
EnvironmentFile=-/etc/flight-tracker.env
ExecStart=/opt/flight-tracker/flight-tracker
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
```

`RestartSec=5` is a pause so a bad `FLIGHT_TRACKER_*` value does not spin the CPU. The source file is `scripts/pi/flight-tracker.service`. After install, `systemctl cat flight-tracker` prints the same unit. When systemd is running, the installer enables and restarts the service. Otherwise it enables the unit and the service starts on the next boot.

### Kiosk

Bookworm's default desktop compositor on current images is labwc (Wayland). Older Bookworm images use wayfire. X11 is the session `raspi-config` selects when Wayland is turned off. The launch script uses `--ozone-platform=wayland` when `WAYLAND_DISPLAY` is set, and `--ozone-platform=x11` when only `DISPLAY` is set.

The autostart entry is a normal XDG `.desktop` file. Raspberry Pi OS runs `lxsession-xdg-autostart` from the system labwc autostart, from the wayfire defaults, and from the X11 desktop, so that one file covers those sessions. A file at `~/.config/labwc/autostart` replaces the system autostart. If that file exists and does not run `lxsession-xdg-autostart`, the installer appends `/usr/local/bin/flight-tracker-kiosk`. If you later create a labwc autostart that drops `lxsession-xdg-autostart`, add that command yourself. The same idea applies to an existing `~/.config/wayfire.ini`: the installer adds a `flight-tracker-kiosk` autostart key when the file is already there. It does not create a new `wayfire.ini`, because an incomplete one would replace the system defaults.

`/usr/local/bin/flight-tracker-kiosk` waits until the host and port in `FLIGHT_TRACKER_KIOSK_URL` accept a TCP connection (120 seconds by default), clears `exit_type` and `exited_cleanly` in the Chromium profile so Chromium does not offer to restore pages, and starts Chromium with `--kiosk`, `--noerrdialogs`, `--disable-infobars`, and `--disable-session-crashed-bubble`. It also passes `--no-first-run` and `--disable-translate` so the first-run and translate dialogs do not cover the board. On X11 it starts `unclutter` to hide the pointer and turns off DPMS with `xset` for the current session. The blank cursor theme is `flight-tracker-blank`. labwc draws the pointer itself, so the installer sets `XCURSOR_THEME` in the labwc environment (and in `/etc/environment` for wayfire and X11) before the session starts.

Screen blanking uses `raspi-config nonint do_blanking 1`. In the Bookworm `raspi-config`, `1` means do not enable blanking: on labwc that removes the `swayidle` line, on wayfire it sets `dpms_timeout=-1`, and on X11 it installs the blanking file under `/etc/X11/xorg.conf.d/`. Desktop autologin is `raspi-config nonint do_boot_behaviour B4`. When `raspi-config` is missing, the installer writes the X11 blanking file and the console sequence that turns console blanking off, and it leaves the boot setting alone.

## Boot

Reboot so autologin, blanking, and the cursor theme apply to a new graphical session:

```bash
ssh pi@raspberrypi.local sudo reboot
```

The desktop should log in on its own and Chromium should open `http://127.0.0.1:8080` full screen. With the default env file that page is the built-in demo.

To use a real calendar, edit `/etc/flight-tracker.env` on the Pi, comment `FLIGHT_TRACKER_DEMO`, set one source, and restart:

```bash
sudo systemctl restart flight-tracker
```

The page has no login. It shows a personal schedule. The kiosk talks to loopback, and the default listen address is still every interface. Keep the Pi on a private network.

## Leave the kiosk

Alt+F4 closes the Chromium window. The autostart entry does not open it again until the next graphical login.

From SSH:

```bash
ssh pi@raspberrypi.local
sudo systemctl stop flight-tracker
```

`sudo systemctl stop flight-tracker` stops the board. Closing Chromium is Alt+F4, or `pkill chromium` from that SSH session.

To skip Chromium on later logins and leave the board running for another computer's browser:

```bash
sudo touch /etc/flight-tracker-kiosk.disabled
```

Remove that file and log in again to show the kiosk:

```bash
sudo rm /etc/flight-tracker-kiosk.disabled
```

To roll the install back, including the service user, the unit, the autostart entry, the blank cursor, and an env file this installer created:

```bash
sudo bash ~/flight-tracker-deploy/scripts/pi/uninstall.sh
```

Uninstall deletes `/etc/flight-tracker.env` when this installer created it. That deletes a calendar URL stored there. An env file that was already present before the first install is left in place. `--dry-run` prints the rollback and changes nothing. If the installer turned on desktop autologin or turned off blanking through `raspi-config`, uninstall puts those settings back.

## Troubleshooting

`journalctl -u flight-tracker -b --no-pager` is the service log. A line that says the binary cannot be executed means the armv6 and arm64 choice does not match the OS. Rebuild with `just build-pi-all`, copy again, and re-run the installer.

`curl -fsS http://127.0.0.1:8080/healthz` prints `ok` when the process is up. It does not check the calendar. `ss -ltn` shows whether port 8080 is listening. One source is required: with demo, a file, an embed URL, and an iCal URL all unset, the process exits before it listens and systemd restarts it. The env file is the place to fix that.

The kiosk writes `~/.local/state/flight-tracker-kiosk.log` for the desktop user. A repeating "waiting for 127.0.0.1:8080" line means the service is not listening yet. "chromium is not installed" means the package install did not succeed. "kiosk disabled" means `/etc/flight-tracker-kiosk.disabled` exists.

A blank screen after boot is usually one of these:

- The service is down. Read `journalctl -u flight-tracker -b`.
- Chromium was killed. `dmesg | grep -i oom` shows an out-of-memory kill. See [Memory](#memory).
- The desktop did not autologin, so the autostart entry never ran. `raspi-config nonint do_boot_behaviour B4` needs the desktop image (`lightdm`).
- A custom `~/.config/labwc/autostart` replaced the system one and does not start the kiosk or `lxsession-xdg-autostart`.
- The kiosk URL port does not match `FLIGHT_TRACKER_ADDR`.

`cat /proc/device-tree/model | tr -d '\0'`, `uname -m`, and `dpkg --print-architecture` are the three lines to compare with the binary the installer chose. The installer logs that choice on stdout.

## Try the scripts without a Pi

`--sysroot DIR` writes under `DIR` instead of `/`. `--model` and `--arch` stand in for the device tree and `uname -m`. `FLIGHT_TRACKER_PI_DEB_ARCH=armhf` or `arm64` stands in for `dpkg --print-architecture`. These switches are for a rehearsal. A real Pi install does not need them.

```bash
bash scripts/pi/self-test.sh
bash scripts/pi/install.sh --dry-run --model "Raspberry Pi Zero W Rev 1.1" --arch armv6l --user pi --skip-packages
```

`scripts/pi/self-test.sh` installs into a temporary sysroot for a Zero W (`armv6l`), a Zero 2 W on `armv7l`, a Zero 2 W on `aarch64`, and a Zero 2 W whose userland is `armhf`, then installs again and uninstalls. It also starts the kiosk script against a local port with a fake `chromium` on `PATH`. That is the automated check. It is not a boot of Raspberry Pi OS on the hardware.
