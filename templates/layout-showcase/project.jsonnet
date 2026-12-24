// Layout Showcase — a complete TouchOSC project positioned with t.layout.
local t = import 'tpaac.libsonnet';
local l = t.layout;

local bg = t.color('0.025', '0.035', '0.055', '1');
local panel = t.color('0.075', '0.11', '0.17', '1');
local ink = t.color('0.92', '0.96', '1', '1');
local muted = t.color('0.54', '0.67', '0.80', '1');
local cyan = t.color('0.10', '0.75', '0.94', '1');
local lime = t.color('0.45', '0.90', '0.34', '1');
local amber = t.color('1', '0.68', '0.16', '1');

local rootFrame = l.frame(0, 0, 1280, 800);
local canvas = l.inset(rootFrame, l.edges(38, 44, 40, 44));
local vertical = l.takeTop(canvas, 94, 26);
local cardRows = l.column(vertical.rest, [1, 1], 22);
local topCards = l.grid(cardRows[0], 3, 1, 22);
local bottomCards = l.row(cardRows[1], [1, 2, 1], 22);
local cards = topCards + bottomCards;

local headings = [
  'INSET', 'ROW + COLUMN', 'GRID',
  'TEXT GUARD', 'TOUCH CONTROLS', 'MIXED WIDTHS',
];
local descriptions = [
  'One outer inset establishes a safe margin for the whole canvas.',
  'Weighted axes split a region without manually adding up coordinates.',
  'The top row shares equal columns and exact gaps.',
  'Copy is measured conservatively at build time and must fit its frame.',
  'Every card remains an ordinary TouchOSC control with an exact final frame.',
  'The bottom row can use a 1:2:1 flex-style allocation instead of magic numbers.',
];

local cardContent = [l.inset(frame, l.pad(20)) for frame in cards];
local cardParts = [l.takeTop(content, 32, 10) for content in cardContent];
local copyBlocks = [
  l.assertFits(l.text(parts.rest, descriptions[index], {
    fontSize: 18,
    lineHeight: 1.28,
    maxLines: 4,
    wrap: true,
    overflow: 'warn',
  }), 'card_' + std.toString(index) + '_copy')
  for index in std.range(0, std.length(cards) - 1)
  for parts in [cardParts[index]]
];

local headingOpts = {
  background: t.off(), textColor: ink, textSize: '25',
  textAlignH: t.alignLeft(), textAlignV: t.alignMiddle(),
};
local copyOpts = {
  background: t.off(), textColor: muted,
  textAlignH: t.alignLeft(), textAlignV: t.alignTop(),
};
local cardOpts = {
  background: t.on(), color: panel, cornerRadius: '14', outline: t.on(),
  outlineStyle: t.outlineEdges(), grabFocus: t.on(), interactive: t.on(),
};

local cardNodes = std.flattenArrays([
  [
    t.boxNode('card_' + std.toString(index), cards[index], cardOpts + {
      color: [cyan, lime, amber, amber, cyan, lime][index],
    }),
    t.labelNode('card_' + std.toString(index) + '_heading', cardParts[index].top, headingOpts, headings[index]),
    t.textNode('card_' + std.toString(index) + '_copy', copyBlocks[index].frame, copyOpts + copyBlocks[index].textOpts, descriptions[index]),
  ]
  for index in std.range(0, std.length(cards) - 1)
]);

local headerCopy = l.assertFits(l.text(vertical.top, 'AUTOLAYOUT — one canvas inset, a header split, a 3-column grid and a weighted bottom row. Resize geometry, not six independent coordinates.', {
  fontSize: 28,
  lineHeight: 1.18,
  maxLines: 2,
  wrap: true,
}), 'header_copy');

local root = t.groupNode('layout_showcase', rootFrame, { background: t.on(), color: bg }, [
  t.textNode('header', headerCopy.frame, {
    background: t.off(), textColor: ink, textAlignH: t.alignLeft(), textAlignV: t.alignMiddle(),
  } + headerCopy.textOpts, 'AUTOLAYOUT — one canvas inset, a header split, a 3-column grid and a weighted bottom row. Resize geometry, not six independent coordinates.'),
] + cardNodes);

t.project(root)
