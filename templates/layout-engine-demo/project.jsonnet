// NOVA MIXER — a visual TouchOSC demo of TPAAC's SCKelemen/layout-powered API.
local t = import 'tpaac.libsonnet';
local l = t.layout;

local bg = t.color('0.018', '0.024', '0.040', '1');
local panel = t.color('0.055', '0.075', '0.120', '1');
local panel2 = t.color('0.080', '0.110', '0.170', '1');
local ink = t.color('0.92', '0.96', '1', '1');
local muted = t.color('0.47', '0.62', '0.78', '1');
local cyan = t.color('0.06', '0.78', '0.98', '1');
local violet = t.color('0.52', '0.40', '0.98', '1');
local pink = t.color('0.98', '0.26', '0.56', '1');
local lime = t.color('0.46', '0.92', '0.38', '1');
local amber = t.color('1', '0.69', '0.15', '1');
local red = t.color('1', '0.30', '0.28', '1');
local gridColor = t.color('0.20', '0.76', '0.98', '0.28');

local rootFrame = l.frame(0, 0, 1280, 800);
local canvas = l.inset(rootFrame, l.pad(30));
local header = l.takeTop(canvas, 72, 18);
local sideAndMain = l.takeLeft(header.rest, 230, 18);
local sidebar = sideAndMain.left;
local main = sideAndMain.rest;
local workspaceAndMixer = l.takeTop(main, 332, 18);
local workspace = workspaceAndMixer.top;
local mixer = workspaceAndMixer.rest;
local padAndScenes = l.takeLeft(workspace, 680, 18);
local padArea = padAndScenes.left;
local sceneArea = padAndScenes.rest;

local labelOpts = {
  background: t.off(), textColor: muted, textAlignH: t.alignLeft(), textAlignV: t.alignMiddle(), textSize: '14',
};
local titleOpts = labelOpts + { textColor: ink, textSize: '25' };
local controlOpts(color, shape=t.rect()) = {
  background: t.on(), color: color, cornerRadius: '10', outline: t.on(), outlineStyle: t.outlineEdges(),
  grabFocus: t.on(), interactive: t.on(), pointerPriority: t.pointerNewest(), shape: shape,
};
local panelBox(name, frame) = t.boxNode(name, frame, {
  background: t.on(), color: panel, cornerRadius: '16', outline: t.on(), outlineStyle: t.outlineEdges(),
});
local caption(name, frame, text) = t.labelNode(name, frame, labelOpts, text);
local fitText(name, frame, text, opts={}) =
  local copy = l.assertFits(l.text(frame, text, { fontSize: 15, lineHeight: 1.25, wrap: true } + opts), name);
  t.textNode(name, copy.frame, {
    background: t.off(), textColor: muted, textAlignH: t.alignLeft(), textAlignV: t.alignTop(),
  } + copy.textOpts, text);

// Header: a fixed title group and a flexible transport group.
local headerCells = l.takeLeft(header.top, 338, 18);
local headerTitle = l.takeTop(headerCells.left, 34, 2);
local transportCells = l.row(headerCells.rest, [1, 1, 1, 1], 12);
local transportNames = ['PLAY', 'LOOP', 'HOLD', 'STOP'];

// Sidebar: its cards have fixed functional heights and share a final status card.
local deviceCard = l.takeTop(sidebar, 116, 14);
local sendCard = l.takeTop(deviceCard.rest, 170, 14);
local macroCard = l.takeTop(sendCard.rest, 154, 14);
local connectionCard = macroCard.rest;
local macroContent = l.takeTop(l.inset(macroCard.top, l.pad(14)), 18, 10).rest;
local macroCells = l.grid(macroContent, 2, 2, 10);

// Grid is the main performance surface. It keeps 12 pads equal when the canvas changes.
local pads = l.grid(l.inset(padArea, l.pad(16)), 4, 3, 12);
local padColors = [cyan, violet, pink, lime, amber, cyan, lime, pink, violet, amber, cyan, lime];
local padLabels = ['KICK', 'SNARE', 'HAT', 'CLAP', 'BASS', 'CHORD', 'STAB', 'VOX', 'RISE', 'DROP', 'FX A', 'FX B'];

// Scene controls use a weighted column: a larger selected scene with four compact alternatives.
local selectedScene = l.takeTop(sceneArea, 136, 14);
local sceneButtons = l.column(selectedScene.rest, [1, 1, 1, 1], 10);
local sceneNames = ['SCENE 02  /  ORBIT', 'SCENE 03  /  SIGNAL', 'SCENE 04  /  VOID', 'SCENE 05  /  SUNSET'];

// Mixer shows flex weights: the master strip is 1.45× a channel strip.
local mixerHeader = l.takeTop(mixer, 30, 10);
local mixerCells = l.row(mixerHeader.rest, [1, 1, 1, 1, 1.45], 25);
local mixerFaderSections = [l.takeTop(cell, 172, 10) for cell in mixerCells];
local mixerButtonSections = [l.takeTop(section.rest, 44, 8) for section in mixerFaderSections];
local mixerCaptionSections = [l.takeTop(section.rest, 20) for section in mixerButtonSections];
local channelColors = [cyan, violet, pink, lime, amber];
local channelNames = ['DRUMS', 'BASS', 'MUSIC', 'VOCALS', 'MASTER'];
local channelNodes(index) = [
  t.faderNode('channel_' + std.toString(index + 1), mixerFaderSections[index].top, controlOpts(channelColors[index]) + {
    bar: t.on(), barDisplay: t.cursorAlways(), cursor: t.on(), cursorDisplay: t.cursorAlways(),
    grid: t.on(), gridColor: gridColor, gridSteps: if index == 4 then '10' else '6', orientation: t.orientNorth(),
  }) + t.oscMessages([
    t.oscMsg({ send: '1', path: t.simplePath('/nova/mix/' + std.toString(index + 1)), arguments: t.singleArg(t.valFloat('x')), triggers: t.anyTrigger('x') }),
  ]),
  t.buttonNode('channel_mute_' + std.toString(index + 1), mixerButtonSections[index].top, controlOpts(channelColors[index]) + {
    buttonType: t.btnTogglePress(),
  }),
  t.labelNode('channel_mute_label_' + std.toString(index + 1), mixerButtonSections[index].top, {
    background: t.off(), interactive: t.off(), textColor: ink, textSize: '13', textAlignH: t.alignCenter(), textAlignV: t.alignMiddle(),
  }, 'MUTE'),
  t.labelNode('channel_caption_' + std.toString(index + 1), mixerCaptionSections[index].top, {
    background: t.off(), textColor: ink, textSize: '14', textAlignH: t.alignCenter(), textAlignV: t.alignMiddle(),
  }, channelNames[index]),
];

local root = t.groupNode('nova_mixer', rootFrame, { background: t.on(), color: bg }, [
  panelBox('header_panel', header.top),
  t.labelNode('nova_title', headerTitle.top, titleOpts, 'NOVA  /  LIVE MIX'),
  caption('nova_subtitle', headerTitle.rest, 'SCKelemen/layout · Flex / Grid / text fit'),
] + [
  t.buttonNode('transport_' + std.toString(index), transportCells[index], controlOpts([cyan, violet, lime, red][index], [t.triangle(), t.circle(), t.rect(), t.diamond()][index]) + {
    buttonType: if index == 0 then t.btnMomentary() else t.btnTogglePress(),
    orientation: if index == 0 then t.orientEast() else t.orientNorth(),
  }) + t.oscMessages([
    t.oscMsg({ send: '1', path: t.simplePath('/nova/transport/' + std.toString(index + 1)), arguments: t.singleArg(t.valFloat('x')), triggers: t.anyTrigger('x') }),
  ])
  for index in std.range(0, 3)
] + [
  t.labelNode('transport_label_' + std.toString(index + 1), transportCells[index], {
    background: t.off(), interactive: t.off(), textColor: ink, textSize: '15', textAlignH: t.alignCenter(), textAlignV: t.alignMiddle(),
  }, transportNames[index])
  for index in std.range(0, 3)
] + [
  panelBox('device_panel', deviceCard.top),
  caption('device_label', l.takeTop(l.inset(deviceCard.top, l.pad(16)), 20).top, 'OUTPUT DEVICE'),
  t.labelNode('device_value', l.takeTop(l.inset(deviceCard.top, l.edges(48, 16, 0, 16)), 34).top, {
    background: t.on(), color: panel2, cornerRadius: '8', textColor: ink, textSize: '17', textAlignH: t.alignCenter(), textAlignV: t.alignMiddle(),
  }, 'NOVA BUS 01'),
  panelBox('send_panel', sendCard.top),
  caption('send_label', l.takeTop(l.inset(sendCard.top, l.pad(16)), 20).top, 'SEND MATRIX'),
  t.xyNode('send_xy', l.takeTop(l.inset(sendCard.top, l.edges(46, 16, 16, 16)), 92).top, controlOpts(violet) + {
    cursor: t.on(), cursorDisplay: t.cursorAlways(), lines: t.on(), linesDisplay: t.cursorActive(),
    gridX: t.on(), gridY: t.on(), gridStepsX: '4', gridStepsY: '4', gridColor: gridColor,
  }),
  panelBox('macro_panel', macroCard.top),
  caption('macro_label', l.takeTop(l.inset(macroCard.top, l.pad(14)), 18).top, 'MACROS'),
] + [
  t.buttonNode('macro_' + std.toString(index + 1), macroCells[index], controlOpts([cyan, pink, lime, amber][index], [t.circle(), t.diamond(), t.pentagon(), t.hexagon()][index]) + {
    buttonType: t.btnToggleRelease(),
  })
  for index in std.range(0, 3)
] + [
  t.labelNode('macro_label_' + std.toString(index + 1), macroCells[index], {
    background: t.off(), interactive: t.off(), textColor: ink, textSize: '12', textAlignH: t.alignCenter(), textAlignV: t.alignMiddle(),
  }, 'MACRO ' + std.toString(index + 1))
  for index in std.range(0, 3)
] + [
  panelBox('connection_panel', connectionCard),
  fitText('connection_text', l.inset(connectionCard, l.pad(16)), 'READY\nOSC OUT · /nova/*\n12 pads · 5 channel strips', { fontSize: 15, maxLines: 4 }),
  panelBox('pad_panel', padArea),
] + [
  t.buttonNode('pad_' + std.toString(index + 1), pads[index], controlOpts(padColors[index], if index == 0 then t.circle() else t.rect()) + {
    buttonType: t.btnMomentary(), press: t.on(), release: t.on(), valuePosition: t.off(),
  }) + t.oscMessages([
    t.oscMsg({ send: '1', path: t.simplePath('/nova/pad/' + std.toString(index + 1)), arguments: t.singleArg(t.valFloat('x')), triggers: t.anyTrigger('x') }),
  ])
  for index in std.range(0, 11)
] + [
  // Labels share the same grid frames, with an inset at the lower edge.
  t.labelNode('pad_label_' + std.toString(index + 1), l.takeTop(l.inset(pads[index], l.edges(pads[index].h - 30, 10, 0, 10)), 20).top, {
    background: t.off(), textColor: ink, textSize: '15', textAlignH: t.alignCenter(), textAlignV: t.alignMiddle(),
  }, padLabels[index])
  for index in std.range(0, 11)
] + [
  panelBox('scene_panel', sceneArea),
  t.buttonNode('scene_selected', selectedScene.top, controlOpts(cyan, t.hexagon()) + { buttonType: t.btnTogglePress() }),
  t.labelNode('scene_selected_label', l.takeTop(l.inset(selectedScene.top, l.edges(58, 12, 0, 12)), 30).top, {
    background: t.off(), interactive: t.off(), textColor: ink, textSize: '21', textAlignH: t.alignCenter(), textAlignV: t.alignMiddle(),
  }, 'SCENE 01\nNEBULA'),
] + [
  t.buttonNode('scene_' + std.toString(index + 2), sceneButtons[index], controlOpts([violet, pink, lime, amber][index]) + { buttonType: t.btnToggleRelease() })
  for index in std.range(0, 3)
] + [
  t.labelNode('scene_label_' + std.toString(index + 2), sceneButtons[index], {
    background: t.off(), interactive: t.off(), textColor: ink, textSize: '12', textAlignH: t.alignCenter(), textAlignV: t.alignMiddle(),
  }, sceneNames[index])
  for index in std.range(0, 3)
] + [
  panelBox('mixer_panel', mixer),
  caption('mixer_title', mixerHeader.top, 'MIXER  —  flex weights: MASTER = 1.45× channel width'),
] + std.flattenArrays([channelNodes(index) for index in std.range(0, 4)]));

t.project(root)
