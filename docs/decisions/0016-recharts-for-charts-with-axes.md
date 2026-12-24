# ADR 0016: Recharts for charts with axes

Status: accepted (2026-12-24). Amends ADR 0006.

## Context
ADR 0006 kept our own small SVGs until the day we need axes and tooltips. The purchases and prices of
a product now need dates, a grid, a scale, and the value of each day by touch, mouse and keyboard.

## Decision
- Recharts 3 (MIT), pinned, draws the charts that have axes.
- One module imports it, `web/src/ui/HistoryCharts.tsx`, loaded with a dynamic import when Produit opens.
- What a chart shows (days, ticks, scales, texts) is computed by pure functions of
  `web/src/ui/history.ts`, tested without a browser. Recharts only draws.
- Colours are the tokens of `index.css`. No animation: Motion only answers a gesture.
- The jars, the rail and the bars of Habitudes stay our own drawings.

## Consequences
- About 125 kB more, compressed, in a file apart: the other screens do not wait for it. The service
  worker still stores it with the app.
- Rejected alternatives: visx (about 55 kB, but the keyboard and more assembly are ours to write); our
  own SVG (axes, tooltip and keyboard to write and maintain).
