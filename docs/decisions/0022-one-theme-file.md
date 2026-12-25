# ADR 0022: One theme file, dark by default

Status: accepted (2026-12-25). Amends ADR 0006 and ADR 0016 (colours were in `index.css`).

## Context
The look follows the principles of reactflow.dev: thin borders, light cards, heavy titles, dots on the
ground. The household wants to change colours and font by itself, and a dark mode. Colours were spread over
the styles, the jars, the page and the manifest, under names of materials (cobalt, enamel).

## Decision
- `web/src/theme.css` holds the font and every colour, named by role (`primary`, `surface`, `alert`).
  Tailwind reads it. Vite reads it too, for the browser bar and the manifest, which cannot use CSS.
- Dark is the default and does not follow the system. Light is the same names under
  `:root[data-theme='light']`. The choice is kept in localStorage, and applied by a script in the page before
  the first paint.
- The cobalt stays the main colour, lighter in dark: it could not be read on black.
- The font, Geist, comes from an npm package, not from Google: it works offline and tells nobody about the visit.
- A test refuses a colour written elsewhere, or missing from one theme.

## Consequences
- Another font needs its package, then two lines of the file.
- Changing a colour needs a build, except with `make dev`.
- The icons and the picture of the opening screen are images: they do not follow.
- Rejected: colours in the settings of the server (a request before the first paint, for one household).
