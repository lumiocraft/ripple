<p align="center">
  <img src="assets/demo.gif" alt="Lumio Ripple: soft rings and sparks spreading from each click on the desktop" width="360">
</p>

<h1 align="center">Lumio Ripple</h1>

<p align="center">
  <a href="https://github.com/lumiocraft/lumio-ripple/actions/workflows/ci.yml"><img src="https://github.com/lumiocraft/lumio-ripple/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/lumiocraft/lumio-ripple/releases/latest"><img src="https://img.shields.io/github/v/release/lumiocraft/lumio-ripple?color=555555" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/lumiocraft/lumio-ripple?color=555555" alt="License: MIT"></a>
  <img src="https://img.shields.io/badge/platform-Windows%2010%20%7C%2011-555555" alt="Platform">
</p>

<p align="center">
  Every click leaves a soft ripple and a scatter of sparks on your screen.<br>
  It draws on top of everything, and the click still lands where you aimed it.<br>
  One small exe. No Java, no installer, no account, no network.
</p>

<p align="center">
  <a href="../../releases/latest"><b>Download for Windows</b></a>
  &nbsp;|&nbsp;
  <a href="#the-styles">The styles</a>
  &nbsp;|&nbsp;
  <a href="#build-it-yourself">Build it yourself</a>
</p>

---

## What it does

- **A ripple wherever you click.** Left or right button, anywhere on the primary screen: a ring expands from the cursor and fades, with a handful of sparks thrown out and pulled down by gravity.
- **Your click still works.** The overlay is click-through: it never takes the click, never steals focus and never sits in your way.
- **Nine colour styles.** From soft Pastel and Moss to hot ones: Crimson, Toxic, Clay and Gold, plus Neon, Ink and Sunset. All original palettes, all warm.
- **Four sizes.** Tiny to Large, for people who want a hint of it or the whole show.
- **Costs nothing when idle.** It only redraws while ripples are alive; with no clicks there is nothing to render.

<p align="center"><img src="assets/palettes.png" alt="All nine palettes: Pastel, Neon, Ink, Moss, Sunset, Crimson, Toxic, Clay and Gold" width="760"></p>

## The styles

| Style | What it is |
|---|---|
| **Pastel** | soft peach, butter and sage (default) |
| **Neon** | orange, yellow and lime on dark |
| **Ink** | quiet charcoal and stone, for when colour is too loud |
| **Sunset** | coral, amber and rose |
| **Moss** | moss, olive and sage |
| **Crimson** | blood red and ember orange, hard and hot |
| **Toxic** | acid green and lime, radioactive |
| **Clay** | terracotta, sand and brick |
| **Gold** | molten gold and white heat |

Right-click the tray icon to switch style, change the size (Tiny / Small / Medium / Large), pause it, or start it with Windows.

## Install

1. Open the [latest release](../../releases/latest) and download `lumio-ripple-1.2.1-windows-amd64.zip` (`arm64` for Windows on ARM).
2. Unzip it anywhere and double-click `lumio-ripple.exe`.
3. Click something. A little icon appears in the tray.

No installer, no admin rights, no background service, no account. Delete the folder to remove it (use **Quit** in the tray menu first, and turn off **Start with Windows** if you enabled it).

> Windows SmartScreen may say "Windows protected your PC" because the file is new and not code-signed (signing costs money this project does not have). Choose **More info**, then **Run anyway**. You can also [build it yourself](#build-it-yourself) and read every line first.

Every release has a `SHA256SUMS.txt`. To check your download, run `Get-FileHash lumio-ripple-1.2.1-windows-amd64.zip` in PowerShell and compare it with the matching line.

## Use

| Action | What happens |
|---|---|
| Left or right click anywhere | a ripple expands from the cursor with sparks |
| Right-click the tray icon | Style, Size, Pause, Start with Windows, Quit |
| Leave it alone | nothing is drawn and nothing is used |

## Privacy

- **No network code at all.** The exe makes no connections and sends nothing anywhere.
- **No keyboard reading.** It asks Windows whether a mouse button is down (the left and right button only) and where the cursor is. It never asks about keyboard keys, never reads window contents, and never sees what you type.
- **No screen capture.** It draws over the screen; it never reads the screen.
- **One config file**, `%AppData%\Lumio\Ripple\config.json`, holding the style and size you picked.

## Why another click effect?

Click effects on Windows are either ancient paid cursor packs, or part of a big suite that wants a driver and a subscription. Ripple is one native exe under 3 MB that does one thing: a nice ring where you clicked. It is click-through, so unlike cursor trails it cannot make you miss a button, and it is idle when you are, so it does not show up in your fan curve.

If you want a companion instead of an effect, try [Lumio PawPal](https://github.com/lumiocraft/lumio-pawpal) (a cat that follows your cursor), [Lumio Squish](https://github.com/lumiocraft/lumio-squish) (a blob you can throw) or [Lumio Perch](https://github.com/lumiocraft/lumio-perch) (a bird that sits on your active window).

## Build it yourself

You need [Go](https://go.dev/dl/) 1.22 or newer.

```sh
git clone https://github.com/lumiocraft/lumio-ripple.git
cd lumio-ripple
go test ./...
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -H=windowsgui" -o lumio-ripple.exe ./cmd/lumio-ripple
```

On Windows, `.\build.ps1` builds both architectures and a zip. `go run ./cmd/lumio-ripple --gif` regenerates the README images on any OS (no window needed).

## How it works

- The rings and sparks are drawn by a small software renderer (`internal/fx`): anti-aliased circles and rings over a supersampled canvas. No image assets, no shaders.
- The overlay is a full-screen layered Win32 window with per-pixel alpha, always on top, never focused, and `WS_EX_TRANSPARENT` so every click passes straight through to whatever is underneath.
- Clicks are found by checking the mouse button state once per frame (`GetAsyncKeyState` for the left and right button), because the window itself never receives the click.
- Effects, easing and lifetimes live in `internal/fx/model.go` with no Windows code, which is what the unit tests cover. The Win32 layer is `internal/overlay`.
- Plain Go with direct Win32 calls via `golang.org/x/sys/windows`: no cgo, no GUI toolkit, no web view.

## Known limits

- Windows 10 and 11 only, and the effect covers the primary monitor.
- Exclusive full-screen games draw over it, and some games ignore overlays entirely. Windowed and borderless games are fine.
- Not code-signed, so SmartScreen warns the first time. That is expected for a free unsigned exe.
- Nobody has watched it on a real desktop yet: it is tested by unit tests and by a real Windows runner in CI (`--selftest` builds the overlay window and runs 200 frames), not by human eyes on a physical PC. If something feels off, please open an issue with your Windows version.

## License

MIT, see [LICENSE](LICENSE). The effects are original, drawn in code by this project.

<p align="center">
  Made by <b>Lumio</b>: small, cute things for your desktop.<br>
  <a href="https://payhip.com/lumiodigitalshop">Payhip</a> &middot;
  <a href="https://www.redbubble.com/people/LumioDesignsCo/shop">Redbubble</a> &middot;
  <a href="https://ko-fi.com/lumiostudio">Ko-fi</a>
</p>
