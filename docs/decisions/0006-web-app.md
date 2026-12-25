# ADR 0006: Installable web app in React

Status: accepted (2026-12-23). Its consequence on charts is amended by ADR 0016,
its rule on motion by ADR 0019,
phone first by ADR 0021 for the map, and its look by ADR 0022.

## Context
The app is used on a phone, at home, before a drive order. A native app would be too much.

## Decision
- React, TypeScript, Vite and Tailwind, installable (PWA). The shell works offline, the data
  needs the server.
- react-query holds server data. Any successful write refreshes every query: all screens are
  computed from the same facts.
- The pantry is drawn as jars on shelves: the level of a jar is the estimated stock. This is
  the one bold element, everything around it stays plain. Administration has its own: the
  receipts hanging from a rail, drawn with the same colours (change of 2026-12-24).
- Motion answers a gesture (swipe, check). Every swipe has a button doing the same, and the
  system's reduced motion setting is respected.
- Texts are in French in one file, `web/src/i18n.ts`. No i18n library: one language.

## Consequences
- Charts are small SVGs of our own. A chart library comes back on the table the day we need
  axes and tooltips.
