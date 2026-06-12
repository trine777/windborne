# Chart and diagram construction judgment (quality source, self-written)

> Self-written for the windborne yard (2026-06-12), closing diff-report gap V4 -- the chart-typology
> and zero-dependency construction craft ore that BOTH sides lacked (overtake point). Scope clarity:
> constructing a visual for data that already exists in the materials/brief is presentation craft,
> NOT a fabricated domain claim; what stays forbidden is inventing the underlying numbers.

## 1. When to use a visual (decision table)

| The point is... | Use | Not |
|---|---|---|
| A compares to B (2-7 items) | horizontal bar | pie (angle comparison is weak) |
| Change over time | line (or slope graph for 2 points) | bar series when trend is the message |
| Parts of a whole (<= 4 parts) | stacked single bar / waffle | pie with >4 slices or 3D anything |
| Flow / pipeline / causality | left-to-right node diagram | prose paragraphs describing the flow |
| System structure | box-and-line architecture diagram | screenshots of internal tools |
| One number that carries the slide | big-number typography (no chart) | a chart wrapping a single value |
| Correlation | scatter | dual-axis line (axis games erode trust) |
| Exact values matter row-by-row | small table | any chart (charts are for shape, tables for lookup) |

If a slide's message names a comparison, trend, composition, flow or structure and shows no
visual subject, that is a construction gap -- build one from the stated data; do not skip it
on provenance grounds.

## 2. Zero-dependency construction craft (self-contained HTML)

- Bars/columns: plain divs with width/height percentages computed from the data; label each bar
  with its value directly (no hover, decks are static).
- Lines/trends: inline SVG polyline; viewBox math from the data range; 2px stroke, dots on data
  points only when there are <= 8 points.
- Flow/architecture: inline SVG or CSS grid of boxes + arrows (SVG line/marker or border tricks);
  every node labeled; max ~9 nodes per diagram, split beyond that.
- Waffle/proportion: CSS grid of 10x10 cells, filled count = percentage.
- No external chart libraries, no remote fonts/images for the chart layer; everything renders
  offline in a single file.

## 3. Chart anti-slop rules

1. Takeaway is written ON the chart (annotation or title), not left for the reader to infer.
2. Remove: gridline noise, axis ticks beyond 4-5, legends when direct labeling fits, decimal
   places the decision does not need.
3. Highlight exactly the series/bar that carries the message (accent color); everything else
   gets the neutral tone.
4. Axes start at zero for bars (length encodes value); lines may zoom but must label the range.
5. One chart, one message: if explaining the chart needs two sentences with "but also", split it.
6. Every number on the chart traces to the brief/materials; chart geometry is craft, numbers
   are provenance-bound.
