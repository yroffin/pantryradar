# ADR 0019: Animated opening screen

Status: accepted (2026-12-24). Amends ADR 0006.

## Context
ADR 0006 keeps one bold element, the jars, and motion only to answer a gesture. We want the app to
open on a striking picture, which is dark, animated and carries the name "Pantry Radar".

## Decision
- The opening screen is the one exception: it moves without a gesture and has its own two colours,
  `night` and `radar`, which no other screen uses.
- It is an overlay above the app, which mounts and loads its data at once behind it.
- It lasts under 3 seconds, can be skipped at any time and gives up on a late picture after 1 second.
- It plays when someone enters the app: after each sign-in, and once per browser session
  (`sessionStorage`) for someone already signed in, so a reload does not show it again. The sign-in
  screen opens without it, or it would play twice in a row.
- The movement is CSS only, under `prefers-reduced-motion: no-preference`.
- The app keeps its name, "Placard". "Pantry Radar" only appears in the picture.

## Consequences
- The app is reached about 3 seconds later, unless someone skips.
- The bar of the picture follows time, not the loading of the data: it is decoration.
- The picture (WebP, about 75 kB) is stored by the service worker and works offline.
- Its texts are part of the picture: changing one needs a new picture.
