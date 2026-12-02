# Changelog

## Unreleased

- Commit history was rewritten so every commit has a single author identity. No code changes.
- Settings folder, startup entry and internal names no longer carry the Lumio prefix. Existing settings and the startup entry are copied once on first start (never overwritten, old copy left in place).

## 1.0.1 - 2026-12-01

- Warm palette restyle: Candy is now pink, peach and leaf; Grape is replaced by Spice (coral, amber and clay). If your saved theme was "grape", the board starts on Candy once; pick Spice from the menu. No blue, violet or cyan hues anywhere.
- Bubbles, shines and popped dimples are solid fills, not translucent overlays.
- Demo GIF and theme sheet regenerated on a warm cream background. The GIF now uses an exact-colour palette from the real frames instead of the fixed Plan9 palette, so pinks no longer snap to magenta. Fixed an alpha-premultiply overflow in the palette builder that blacked out the GIF.
- The Windows-window screenshot is removed for now; a fresh capture from the restyled build will replace it.

## 1.0.0 - 2026-11-30

First release.

- 5x4 pop-it board: click to pop, dimples stay.
- Clearing the board throws confetti and resets it.
- Drag the card anywhere; position is remembered.
- Four colour styles (Candy, Matcha, Grape, Mono) and four sizes.
- Tray menu: style, size, pause, start with Windows, quit; tray click resets the board.
- Pure Go, no cgo, no third-party runtime, no network.
