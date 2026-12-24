// Property Showcase — covers the properties and values documented in
// https://hexler.net/touchosc/manual/script-properties-and-values
local t = import 'tpaac.libsonnet';
local l = t.layout;

local bg = t.color('0.025', '0.035', '0.055', '1');
local panel = t.color('0.07', '0.10', '0.15', '1');
local panel2 = t.color('0.10', '0.15', '0.22', '1');
local ink = t.color('0.92', '0.96', '1', '1');
local muted = t.color('0.50', '0.64', '0.78', '1');
local cyan = t.color('0.10', '0.75', '0.94', '1');
local magenta = t.color('0.95', '0.25', '0.57', '1');
local lime = t.color('0.45', '0.90', '0.34', '1');
local amber = t.color('1', '0.68', '0.16', '1');
local violet = t.color('0.55', '0.42', '0.98', '1');
local gridColor = t.color('0.45', '0.80', '0.96', '0.34');

local rootFrame = l.frame(0, 0, 1280, 800);
local pageFrame = l.frame(0, 48, 1280, 752);
local pageLocal = l.frame(0, 0, 1280, 752);
local pageSafe = l.inset(pageLocal, l.edges(18, 38, 32, 38));
local pageTitleSplit = l.takeTop(pageSafe, 34, 10);
local pageIntroSplit = l.takeTop(pageTitleSplit.rest, 22, 10);
local titleFrame = pageTitleSplit.top;
local introFrame = pageIntroSplit.top;
local pageBody = pageIntroSplit.rest;

local pageOpts = {
  background: t.on(),
  color: bg,
  tabColorOff: panel,
  tabColorOn: cyan,
  textColorOff: muted,
  textColorOn: bg,
};
local staticOpts = {
  background: t.off(),
  textColor: muted,
  textSize: '14',
  textAlignH: t.alignLeft(),
  textAlignV: t.alignMiddle(),
};
local titleOpts = staticOpts + { textColor: ink, textSize: '24' };
local controlOpts(color, shape=t.rect()) = {
  background: t.on(),
  color: color,
  cornerRadius: '8',
  grabFocus: t.on(),
  interactive: t.on(),
  outline: t.on(),
  outlineStyle: t.outlineEdges(),
  pointerPriority: t.pointerNewest(),
  shape: shape,
};
local title(name, text) = t.labelNode(name, titleFrame, titleOpts, text);
local caption(name, frame, text) = t.labelNode(name, frame, staticOpts, text);
local note(name, frame, text) =
  local copy = l.assertFits(l.text(frame, text, { fontSize: 15, lineHeight: 1.25, wrap: true }), name);
  t.textNode(name, copy.frame, {
    background: t.on(), color: panel, cornerRadius: '8', textColor: muted,
    textAlignH: t.alignLeft(), textAlignV: t.alignTop(),
  } + copy.textOpts, text);
local page(name, label, children) = t.groupNode(name, pageFrame, pageOpts + { tabLabel: label }, children);

local shapeBox(name, boxFrame, captionFrame, shape, color, label) = [
  t.boxNode(name, boxFrame, controlOpts(color, shape) + {
    pointerPriority: t.pointerOldest(),
    tag: 'shape-demo',
  }),
  caption(name + '_caption', captionFrame, label),
];

local commonShapes = l.takeTop(l.inset(pageBody, l.edges(36, 208, 0, 4)), 132, 12);
local commonShapeBoxes = l.row(commonShapes.top, [1, 1, 1, 1, 1, 1], 40);
local commonShapeCaptions = l.row(l.takeTop(commonShapes.rest, 22).top, [1, 1, 1, 1, 1, 1], 40);
local commonOutlines = l.takeTop(l.inset(pageBody, l.edges(256, 469, 0, 4)), 124, 12);
local commonOutlineBoxes = l.row(commonOutlines.top, [1, 1, 1], 28);
local commonOutlineCaptions = l.row(l.takeTop(commonOutlines.rest, 22).top, [1, 1, 1], 28);

local commonPage = page('common', 'COMMON', [
  title('common_title', 'COMMON — frame, color, visible, interactive, outline, corner radius, shape, tag, orientation and pointer priority'),
  caption('common_intro', introFrame, 'Six BOX controls use every Shape value. All accept touch; their tag is “shape-demo” and pointer priority is OLDEST.'),
] +
  shapeBox('rectangle', commonShapeBoxes[0], commonShapeCaptions[0], t.rect(), cyan, 'RECTANGLE') +
  shapeBox('circle', commonShapeBoxes[1], commonShapeCaptions[1], t.circle(), magenta, 'CIRCLE') +
  shapeBox('triangle', commonShapeBoxes[2], commonShapeCaptions[2], t.triangle(), lime, 'TRIANGLE') +
  shapeBox('diamond', commonShapeBoxes[3], commonShapeCaptions[3], t.diamond(), amber, 'DIAMOND') +
  shapeBox('pentagon', commonShapeBoxes[4], commonShapeCaptions[4], t.pentagon(), violet, 'PENTAGON') +
  shapeBox('hexagon', commonShapeBoxes[5], commonShapeCaptions[5], t.hexagon(), cyan, 'HEXAGON') + [
  t.boxNode('corners_full', commonOutlineBoxes[0], controlOpts(ink, t.triangle()) + {
    background: t.off(), cornerRadius: '0', outlineStyle: t.outlineFull(), orientation: t.orientNorth(),
  }),
  t.boxNode('corners_edges', commonOutlineBoxes[1], controlOpts(cyan, t.triangle()) + {
    background: t.off(), cornerRadius: '0', outlineStyle: t.outlineEdges(), orientation: t.orientEast(),
  }),
  t.boxNode('corners_corners', commonOutlineBoxes[2], controlOpts(magenta, t.triangle()) + {
    background: t.off(), cornerRadius: '0', outlineStyle: t.outlineCorners(), orientation: t.orientSouth(),
  }),
  caption('full_caption', commonOutlineCaptions[0], 'FULL outline · NORTH'),
  caption('edges_caption', commonOutlineCaptions[1], 'EDGES outline · EAST'),
  caption('corners_caption', commonOutlineCaptions[2], 'CORNERS outline · SOUTH'),
  // Included to demonstrate serialization of visible=0 without changing the layout.
  t.boxNode('hidden_example', l.takeTop(l.inset(pageBody, l.edges(256, 102, 0, 982)), 120).top, controlOpts(magenta) + { visible: t.off() }),
  note('common_note', l.takeTop(l.inset(pageBody, l.edges(444, 470, 0, 4)), 92).top, 'The three lower boxes demonstrate the complete OutlineStyle set. hidden_example is intentionally not rendered (visible=0), while its source keeps the common-property example inspectable.'),
]);

local textColumns = l.takeLeft(l.inset(pageBody, l.edges(0, 0, 0, 4)), 360, 78);
local textLeft = textColumns.left;
local textRight = l.takeLeft(textColumns.rest, 550).left;
local textLeftWrapped = l.takeTop(textLeft, 152, 24);
local textLeftSingle = l.takeTop(textLeftWrapped.rest, 68, 32);
local textLeftLabel = l.takeTop(textLeftSingle.rest, 70);
local textButtonRow = l.takeTop(l.inset(textRight, l.edges(18, 0, 0, 0)), 110, 13);
local textButtons = l.row(textButtonRow.top, [1, 1, 1], 50);
local textButtonCaptions = l.takeTop(textButtonRow.rest, 22);
local textCaptionCells = l.row(textButtonCaptions.top, [1, 1, 1], 50);
local valueButton = l.takeTop(l.inset(textButtonCaptions.rest, l.edges(43, 0, 0, 0)), 64, 12);
local valueCaption = l.takeTop(valueButton.rest, 22, 16);
local buttonNote = l.takeTop(valueCaption.rest, 92, 44);
local scriptRow = l.takeTop(buttonNote.rest, 70, 12);
local scriptCells = l.row(scriptRow.top, [190, 330], 30);
local scriptCaption = l.takeTop(scriptRow.rest, 22);

local textButtonsPage = page('text_buttons', 'TEXT + BUTTONS', [
  title('text_button_title', 'TEXT + BUTTON — text properties and all ButtonType values'),
  t.textNode('wrapped_text', textLeftWrapped.top, {
    background: t.on(), color: panel, cornerRadius: '8', font: t.fontDefault(),
    textAlignH: t.alignLeft(), textAlignV: t.alignTop(), textClip: t.on(), textColor: ink, textSize: '18', textWrap: t.on(),
  }, 'TEXT: textWrap=1\nThis long sentence wraps inside the control while retaining top-left alignment and clipping.'),
  t.textNode('single_line_text', textLeftSingle.top, {
    background: t.on(), color: panel2, cornerRadius: '8', font: t.fontMono(),
    textAlignH: t.alignCenter(), textAlignV: t.alignMiddle(), textClip: t.off(), textColor: cyan, textSize: '18', textWrap: t.off(),
  }, 'TEXT: mono · center · no wrap'),
  t.labelNode('length_label', textLeftLabel.top, {
    background: t.on(), color: panel, cornerRadius: '8', font: t.fontMono(), textAlignH: t.alignRight(), textAlignV: t.alignBottom(),
    textClip: t.on(), textColor: amber, textLength: '12', textSize: '22',
  }, 'LABEL · textLength=12'),
  t.buttonNode('momentary', textButtons[0], controlOpts(cyan, t.circle()) + {
    buttonType: t.btnMomentary(), press: t.on(), release: t.on(), valuePosition: t.off(),
  }),
  t.buttonNode('toggle_release', textButtons[1], controlOpts(magenta, t.triangle()) + {
    buttonType: t.btnToggleRelease(), press: t.on(), release: t.on(), valuePosition: t.off(),
  }),
  t.buttonNode('toggle_press', textButtons[2], controlOpts(lime, t.pentagon()) + {
    buttonType: t.btnTogglePress(), press: t.on(), release: t.on(), valuePosition: t.off(),
  }),
  caption('momentary_caption', textCaptionCells[0], 'MOMENTARY: x=1 while held'),
  caption('release_caption', textCaptionCells[1], 'TOGGLE RELEASE: flips on lift'),
  caption('press_caption', textCaptionCells[2], 'TOGGLE PRESS: flips on touch-down'),
  t.buttonNode('value_position', valueButton.top, controlOpts(amber) + {
    buttonType: t.btnMomentary(), orientation: t.orientEast(), press: t.on(), release: t.on(), valuePosition: t.on(),
  }),
  caption('position_caption', valueCaption.top, 'VALUE POSITION: press at different horizontal positions; x follows pointer position.'),
  note('button_note', buttonNote.top, 'ButtonType determines when a toggle changes state. Press and Release enable its corresponding pointer events. Value Position is independent: it calculates x from the pointer position using Orientation.'),
  t.buttonNode('script_property', scriptCells[0], controlOpts(violet) + {
    buttonType: t.btnMomentary(), script: t.luaScript('lua/script_property.lua'),
  }),
  t.labelNode('script_status', scriptCells[1], {
    background: t.on(), color: panel, cornerRadius: '8', font: t.fontMono(),
    textAlignH: t.alignCenter(), textAlignV: t.alignMiddle(), textColor: ink, textSize: '16',
  }, 'Press SCRIPT PROPERTY'),
  caption('script_property_caption', scriptCaption.top, 'The button’s script property updates this label; it demonstrates the common script property.'),
]);

local faderBlock = l.takeTop(l.takeLeft(l.inset(pageBody, l.edges(26, 0, 0, 14)), 486).left, 340, 12);
local faderCells = l.row(faderBlock.top, [1, 1, 1, 1], 42);
local faderCaptions = l.row(l.takeTop(faderBlock.rest, 22).top, [1, 1, 1, 1], 42);
local encoderBlock = l.takeTop(l.takeLeft(l.inset(pageBody, l.edges(26, 0, 0, 622)), 430).left, 180, 14);
local encoderCells = l.row(encoderBlock.top, [1, 1], 70);
local encoderCaptions = l.row(l.takeTop(encoderBlock.rest, 22).top, [1, 1], 70);
local faderNote = l.takeTop(l.inset(encoderBlock.rest, l.edges(66, 0, 0, 0)), 112);

local fadersEncoderPage = page('faders_encoder', 'FADERS + ENCODER', [
  title('fader_title', 'FADER + ENCODER — cursor, bar, centered, grid, response and orientation'),
  t.faderNode('north', faderCells[0], controlOpts(cyan) + {
    bar: t.on(), barDisplay: t.cursorAlways(), centered: t.off(), cursor: t.on(), cursorDisplay: t.cursorActive(),
    grid: t.on(), gridColor: gridColor, gridSteps: '8', orientation: t.orientNorth(), response: t.responseAbs(), responseFactor: '100',
  }),
  t.faderNode('east', faderCells[1], controlOpts(magenta) + {
    bar: t.on(), barDisplay: t.cursorActive(), centered: t.on(), cursor: t.on(), cursorDisplay: t.cursorAlways(),
    grid: t.on(), gridColor: gridColor, gridSteps: '5', orientation: t.orientEast(), response: t.responseRel(), responseFactor: '35',
  }),
  t.faderNode('south', faderCells[2], controlOpts(lime) + {
    bar: t.off(), barDisplay: t.cursorAlways(), centered: t.off(), cursor: t.on(), cursorDisplay: t.cursorAlways(),
    grid: t.on(), gridColor: gridColor, gridSteps: '3', orientation: t.orientSouth(), response: t.responseAbs(), responseFactor: '70',
  }),
  t.faderNode('west', faderCells[3], controlOpts(amber) + {
    bar: t.on(), barDisplay: t.cursorActive(), centered: t.on(), cursor: t.on(), cursorDisplay: t.cursorAlways(),
    grid: t.off(), gridColor: gridColor, gridSteps: '2', orientation: t.orientWest(), response: t.responseRel(), responseFactor: '20',
  }),
  caption('north_caption', faderCaptions[0], 'NORTH'), caption('east_caption', faderCaptions[1], 'EAST'),
  caption('south_caption', faderCaptions[2], 'SOUTH'), caption('west_caption', faderCaptions[3], 'WEST'),
  t.encoderNode('encoder_absolute', encoderCells[0], controlOpts(violet, t.circle()) + {
    cursor: t.on(), cursorDisplay: t.cursorAlways(), grid: t.on(), gridColor: gridColor, gridSteps: '12', response: t.responseAbs(), responseFactor: '100',
  }),
  t.encoderNode('encoder_relative', encoderCells[1], controlOpts(amber, t.circle()) + {
    cursor: t.on(), cursorDisplay: t.cursorActive(), grid: t.on(), gridColor: gridColor, gridSteps: '6', response: t.responseRel(), responseFactor: '25',
  }),
  caption('encoder_abs_caption', encoderCaptions[0], 'ENCODER · absolute · 12 grid steps'),
  caption('encoder_rel_caption', encoderCaptions[1], 'ENCODER · relative · factor 25'),
  note('fader_note', faderNote.top, 'FADER and ENCODER x values are floats from 0.0 to 1.0. The four faders use all Orientation values and contrast absolute/relative response, cursor modes, bars and grids.'),
]);

local xyBlock = l.takeTop(l.takeLeft(l.inset(pageBody, l.edges(6, 0, 0, 10)), 1004).left, 300, 14);
local xyCells = l.row(xyBlock.top, [1, 1, 1], 52);
local xyCaptions = l.row(l.takeTop(xyBlock.rest, 22).top, [1, 1, 1], 52);
local xyNote = l.takeTop(l.inset(xyBlock.rest, l.edges(86, 0, 0, 0)), 96);

local xyRadarPage = page('xy_radar', 'XY + RADAR', [
  title('xy_radar_title', 'XY + RADAR — two-axis cursor, lines, locks and grid properties'),
  t.xyNode('xy_guides', xyCells[0], controlOpts(magenta) + {
    cursor: t.on(), cursorDisplay: t.cursorAlways(), lines: t.on(), linesDisplay: t.cursorActive(), lockX: t.off(), lockY: t.off(),
    gridX: t.on(), gridY: t.on(), gridStepsX: '6', gridStepsY: '6', gridColor: gridColor, response: t.responseAbs(), responseFactor: '100',
  }),
  t.xyNode('xy_locked', xyCells[1], controlOpts(amber) + {
    cursor: t.on(), cursorDisplay: t.cursorActive(), lines: t.on(), linesDisplay: t.cursorAlways(), lockX: t.on(), lockY: t.off(),
    gridX: t.on(), gridY: t.off(), gridStepsX: '4', gridStepsY: '2', gridColor: gridColor, response: t.responseRel(), responseFactor: '40',
  }),
  t.radarNode('radar_guides', xyCells[2], controlOpts(cyan, t.circle()) + {
    cursor: t.on(), cursorDisplay: t.cursorAlways(), lines: t.on(), linesDisplay: t.cursorActive(), lockX: t.off(), lockY: t.off(),
    gridX: t.on(), gridY: t.on(), gridStepsX: '5', gridStepsY: '8', gridColor: gridColor,
  }),
  caption('xy_guides_caption', xyCaptions[0], 'XY · absolute · both grids + guides'),
  caption('xy_locked_caption', xyCaptions[1], 'XY · relative · lock X · X grid only'),
  caption('radar_caption', xyCaptions[2], 'RADAR · polar X/Y grid + guides'),
  note('xy_note', xyNote.top, 'XY and RADAR both expose floating-point x and y values. RADAR has the same cursor, lines, locks and grid controls as XY, but uses polar rendering.'),
]);

local radialBlock = l.takeTop(l.takeLeft(l.inset(pageBody, l.edges(16, 0, 0, 24)), 540).left, 230, 14);
local radialCells = l.row(radialBlock.top, [1, 1], 80);
local radialCaptions = l.row(l.takeTop(radialBlock.rest, 22).top, [1, 1], 80);
local radioFirst = l.takeTop(l.takeLeft(l.inset(pageBody, l.edges(36, 0, 0, 662)), 360).left, 70, 10);
local radioFirstCaption = l.takeTop(radioFirst.rest, 22);
local radioSecond = l.takeTop(l.inset(radioFirstCaption.rest, l.edges(38, 0, 0, 0)), 70, 10);
local radioSecondCaption = l.takeTop(radioSecond.rest, 22);
local radialNote = l.takeTop(l.takeLeft(l.inset(pageBody, l.edges(362, 0, 0, 24)), 998).left, 96);

local radialRadioPage = page('radial_radio', 'RADIAL + RADIO', [
  title('radial_radio_title', 'RADIAL + RADIO — inversion, centered response, grids and discrete selection'),
  t.radialNode('radial_regular', radialCells[0], controlOpts(cyan, t.circle()) + {
    centered: t.off(), inverted: t.off(), grid: t.on(), gridColor: gridColor, gridSteps: '12', response: t.responseAbs(), responseFactor: '100',
  }),
  t.radialNode('radial_inverted', radialCells[1], controlOpts(magenta, t.circle()) + {
    centered: t.on(), inverted: t.on(), grid: t.on(), gridColor: gridColor, gridSteps: '8', response: t.responseRel(), responseFactor: '30',
  }),
  caption('radial_regular_caption', radialCaptions[0], 'RADIAL · regular · absolute'),
  caption('radial_inverted_caption', radialCaptions[1], 'RADIAL · inverted + centered · relative'),
  t.radioNode('radio_select', radioFirst.top, controlOpts(lime) + {
    orientation: t.orientEast(), radioType: t.radioSelect(), steps: '6',
  }),
  t.radioNode('radio_meter', radioSecond.top, controlOpts(amber) + {
    orientation: t.orientEast(), radioType: t.radioMeter(), steps: '6',
  }),
  caption('radio_select_caption', radioFirstCaption.top, 'RADIO SELECT · one active step'),
  caption('radio_meter_caption', radioSecondCaption.top, 'RADIO METER · fills through active step'),
  note('radial_note', radialNote.top, 'RADIAL exposes floating x. RADIO exposes integer x from 0 to steps−1. The controls above show both response modes, inversion and the SELECT/METER radio types.'),
]);

local pagesColumns = l.takeLeft(l.inset(pageBody, l.edges(14, 0, 0, 10)), 450, 62);
local pagesGrid = l.takeTop(pagesColumns.left, 350, 12);
local pagesRight = l.takeLeft(pagesColumns.rest, 500).left;
local pagerNote = l.takeTop(l.inset(pagesRight, l.edges(2, 0, 0, 0)), 180, 40);
local pagerValueNote = l.takeTop(pagerNote.rest, 128);

local pagesPage = page('pages', 'PAGES', [
  title('pages_title', 'PAGER + PAGE — tab bar, labels, colors, text sizes and double-tap'),
  t.gridNode('grid', pagesGrid.top, controlOpts(violet) + {
    exclusive: t.on(), gridNaming: '1', gridOrder: '1', gridStart: '1', gridType: '1', gridX: '5', gridY: '4',
  }),
  caption('grid_caption', l.takeTop(pagesGrid.rest, 22).top, 'GRID is included as the TPAAC container extension: 5 columns × 4 rows, exclusive.'),
  note('pager_note', pagerNote.top, 'The root PAGER is configured with tabbar=1, tabLabels=1, tabbarSize=48, textSizeOff=14, textSizeOn=18 and tabbarDoubleTap=1. Every page GROUP sets tabLabel, tabColorOff, tabColorOn, textColorOff and textColorOn.'),
  note('value_note', pagerValueNote.top, 'Pager value page is an integer from 0 to the page count minus one. Use the tab bar to switch: this showcase deliberately requires a double tap.'),
]);

local pager = t.pagerNode('properties_showcase', rootFrame, {
  background: t.on(), color: bg, interactive: t.on(), tabbar: t.on(), tabLabels: t.on(), tabbarDoubleTap: t.on(),
  tabbarSize: '48', textSizeOff: '14', textSizeOn: '18', page: '0',
}, [commonPage, textButtonsPage, fadersEncoderPage, xyRadarPage, radialRadioPage, pagesPage]);

local root = t.groupNode('root', rootFrame, { background: t.on(), color: bg }, [pager]);
t.project(root)
