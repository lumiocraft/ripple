# Changelog

## 1.2.2 - 2026-12-03

Release re-cut so the download file names match the product name. No code change from the previous version.

## 1.2.1 - 2026-12-01

Colour patch. No new features; effects and click-through behaviour are unchanged.

- Palettes are all warm now. Ocean is replaced by Moss (moss, olive, sage) and Aura by Clay (terracotta, sand, brick). A saved setting of `ocean` or `aura` still loads and maps to Moss or Clay.
- Pastel, Neon, Ink and Toxic lose their lilac, cyan, slate and teal colours (peach/butter/sage, orange/yellow/lime, charcoal/stone, acid green/lime).
- The palette field `Glow` is now `Dot` (the centre dot on the sheet). The soft coloured disc behind each ring is gone. A ring now has a bright core and sparks only.
- Ink uses lighter stone tones (it was near-invisible on a dark desktop).
- README images are drawn on a warm dark desktop (#2A2724) so the palest rings and sparks stay visible, and are re-rendered with `go run ./cmd/ripple --gif`. The GIF uses a palette built from its own frames instead of the stock web palette.
- New tests: no style may use a hue between 160 and 305 degrees, legacy style keys map correctly, the GIF palette has no cold colours.

## 1.2.0 - 2026-11-30

- Four darker, bolder palettes: Crimson, Toxic, Aura and Gold. Nine colour styles now.

## 1.1.0 - 2026-11-30

- New Ocean palette: teal, sky and sea glass.
- Five colour styles now: Pastel, Neon, Ink, Ocean and Sunset.

## 1.0.0 - 2026-11-30

First release.

- A ripple and a burst of sparks wherever you click, left or right button, on the primary screen.
- Click-through full-screen overlay: it never takes the click and never takes focus.
- Four colour styles: Pastel, Neon, Ink and Sunset.
- Four sizes: Tiny, Small, Medium and Large.
- Tray menu: style, size, pause, start with Windows, quit.
- Remembers style and size between runs.
- Redraws only while effects are alive, so it costs nothing when idle.
- Pure Go, no cgo, no third-party runtime, no network.
