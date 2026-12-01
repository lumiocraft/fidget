<p align="center">
  <img src="assets/demo.gif" alt="Lumio Fidget: a pop-it board on the desktop, bubbles pop one by one, then the board clears and resets" width="360">
</p>

<h1 align="center">Lumio Fidget</h1>

<p align="center">
  <a href="https://github.com/lumiocraft/lumio-fidget/actions/workflows/ci.yml"><img src="https://github.com/lumiocraft/lumio-fidget/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/lumiocraft/lumio-fidget/releases/latest"><img src="https://img.shields.io/github/v/release/lumiocraft/lumio-fidget?color=555555" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/lumiocraft/lumio-fidget?color=555555" alt="License: MIT"></a>
  <img src="https://img.shields.io/badge/platform-Windows%2010%20%7C%2011-555555" alt="Platform">
</p>

<p align="center">
  A pop-it board that lives on your Windows desktop.<br>
  Click bubbles to pop them. Clear the board and it throws confetti and resets.<br>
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


## Real screenshot

The running window itself, not a mock-up: this is the pixel buffer the app hands to Windows, saved by the CI run on a Windows runner. The window is transparent, so it is shown on a plain dark backdrop.

<p align="center"><img src="assets/real-window.png" alt="Real screenshot of lumio-fidget from the Windows CI runner"></p>

## What it does

- **A 5x4 board of bubbles.** Click one and it pops into a dimple. Twenty bubbles, no rules, no score.
- **Clear it for confetti.** Pop the last bubble and paper confetti flies up, then a fresh board comes back.
- **Drag it anywhere.** Grab the card, move it, and it remembers where you left it.
- **Four colour styles and four sizes.** Switch from the tray menu.
- **Stays calm.** Always on top, never takes focus away from what you are typing in, and does nothing until you click it.

<p align="center"><img src="assets/themes.png" alt="Candy, Matcha, Grape and Mono boards" width="760"></p>

## The styles

| Style | What it is |
|---|---|
| **Candy** | pink, lilac and mint (default) |
| **Matcha** | green, cream and clay |
| **Grape** | violet, plum and periwinkle |
| **Mono** | quiet greys, for a tidy desktop |

## Install

1. Open the [latest release](../../releases/latest) and download `lumio-fidget-1.0.0-windows-amd64.zip` (`arm64` for Windows on ARM).
2. Unzip it anywhere and double-click `lumio-fidget.exe`.
3. The board appears near the bottom left, and a little icon appears in the tray.

No installer, no admin rights, no background service, no account. Use **Quit** in the tray menu to remove it from the screen, then delete the folder (turn off **Start with Windows** first if you enabled it).

> Windows SmartScreen may say "Windows protected your PC" because the file is new and not code-signed (signing costs money this project does not have). Choose **More info**, then **Run anyway**. You can also [build it yourself](#build-it-yourself) and read every line first.

Every release has a `SHA256SUMS.txt`. To check your download, run `Get-FileHash lumio-fidget-1.0.0-windows-amd64.zip` in PowerShell and compare it with the matching line.

## Use

| Action | What happens |
|---|---|
| Click a bubble | it pops |
| Drag the card | moves the board |
| Left-click the tray icon | puts every bubble back |
| Right-click the tray icon | Style, Size, Pause, Start with Windows, Quit |

## Privacy

- **No network code at all.** The exe makes no connections and sends nothing anywhere.
- **No keyboard hook, no screen capture.** It reads the cursor position and nothing else.
- **One config file**, `%AppData%\Lumio\Fidget\config.json`, holding the style, size and where you left the board.

## Why another desktop toy?

Most desktop toys are pets that walk around by themselves. Sometimes you just want something to fidget with while you think. Fidget is a pop-it on your desktop: small, quiet, and only reacts when you touch it.

More from Lumio: [PawPal](https://github.com/lumiocraft/lumio-pawpal) (a cat that follows your cursor), [Squish](https://github.com/lumiocraft/lumio-squish) (a blob you can throw), [Perch](https://github.com/lumiocraft/lumio-perch) (a bird on your active window) and [Ripple](https://github.com/lumiocraft/lumio-ripple) (click effects).

## Build it yourself

You need [Go](https://go.dev/dl/) 1.22 or newer.

```sh
git clone https://github.com/lumiocraft/lumio-fidget.git
cd lumio-fidget
go test ./...
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -H=windowsgui" -o lumio-fidget.exe ./cmd/lumio-fidget
```

On Windows, `.\build.ps1` builds both architectures and a zip. `go run ./cmd/lumio-fidget --gif` regenerates the README images on any OS.

## How it works

- The board is drawn by a small software renderer (`internal/popit`): circles, rings and rounded rectangles, anti-aliased by supersampling. Original art drawn in code, no image assets.
- The board logic (grid, hit testing, pop animation, clear and reset, confetti) lives in `internal/popit/model.go` with no Windows code, which is what the unit tests cover. The Win32 layer is `internal/overlay`.
- The window is a transparent layered Win32 window with per-pixel alpha. Dragging uses mouse capture; a click without movement pops the bubble underneath.
- Plain Go with direct Win32 calls via `golang.org/x/sys/windows`: no cgo, no GUI toolkit, no web view.

## Known limits

- Windows 10 and 11 only, primary monitor.
- Not code-signed, so SmartScreen warns the first time.
- Nobody has watched it on a real desktop yet: it is tested by unit tests and by a real Windows runner in CI (`--selftest` builds the window and runs 200 frames), not by human eyes on a physical PC. If something feels off, please open an issue with your Windows version.
- It is always on top. Use **Pause** or quit it for full-screen games.
- No pop sound yet.

## License

MIT, see [LICENSE](LICENSE). The art is original, drawn in code by this project.

<p align="center">
  Made by <b>Lumio</b>: small, cute things for your desktop.<br>
  <a href="https://payhip.com/lumiodigitalshop">Payhip</a> &middot;
  <a href="https://www.redbubble.com/people/LumioDesignsCo/shop">Redbubble</a> &middot;
  <a href="https://ko-fi.com/lumiostudio">Ko-fi</a>
</p>
