# Layout Showcase

This template is the build-time autolayout layer for TPAAC. It produces an ordinary fixed-size TouchOSC layout; `row`, `column`, `grid`, and `text` are calculated by the pure-Go `SCKelemen/layout` Flexbox/Grid/text engine before XML generation.

```sh
go run ./cmd/tpaac validate ./templates/layout-showcase
go run ./cmd/tpaac build ./templates/layout-showcase
```

## The model

```jsonnet
local t = import 'tpaac.libsonnet';
local l = t.layout;

local canvas = l.inset(l.frame(0, 0, 1280, 800), l.pad(40));
local headerAndBody = l.takeTop(canvas, 92, 24);
local rows = l.column(headerAndBody.rest, [1, 1], 22);
local topCards = l.grid(rows[0], 3, 1, 22);
local bottomCards = l.row(rows[1], [1, 2, 1], 22);
```

`inset`, `takeTop`, `takeLeft`, `row`, `column`, and `grid` all return normal numeric frames. `row` and `column` use flex-style weights, so `l.row(area, [1, 2, 1], 16)` creates three cells with a 1:2:1 width ratio. The showcase combines a 3-column top grid with just such a weighted bottom row.

Keep geometry numeric in this layer. The existing `t.frame` API still accepts its older string values for manually positioned nodes.

## Text guard

TouchOSC resolves actual glyph metrics at runtime, so no build-time check can be pixel-perfect. `l.text` uses the engine's CSS text layout and returns actual calculated line boxes and required height. Wrap it in `l.assertFits` to make the Jsonnet evaluation fail if a copy edit does not fit.

```jsonnet
local body = l.assertFits(l.text(frame, copy, {
  fontSize: 18,
  lineHeight: 1.28,
  maxLines: 4,
  wrap: true,
  overflow: 'warn', // use 'expand' only when the parent layout has room for it
}), 'settings_card_copy');

t.textNode('copy', body.frame, baseTextOpts + body.textOpts, copy)
```

Successful validation is a strong warning check, not a typography guarantee: the engine's default font metrics are not TouchOSC's renderer. Visually inspect the imported layout in TouchOSC.
