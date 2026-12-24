// TPAAC Showcase — a compact catalog of the current node, message and Lua APIs.
local t = import 'tpaac.libsonnet';

local bg = t.color('0.035', '0.045', '0.065', '1');
local panel = t.color('0.09', '0.12', '0.17', '1');
local ink = t.color('0.92', '0.96', '1', '1');
local muted = t.color('0.55', '0.66', '0.78', '1');
local cyan = t.color('0.12', '0.78', '0.94', '1');
local pink = t.color('0.96', '0.25', '0.56', '1');
local lime = t.color('0.50', '0.92', '0.36', '1');
local amber = t.color('1', '0.70', '0.20', '1');
local gridInk = t.color('0.40', '0.80', '0.94', '0.35');
local white = t.color('1', '1', '1', '1');

local rootFrame = t.frame(0, 0, 1024, 640);
local pageFrame = t.frame(0, 46, 1024, 594);

local titleOpts = {
  background: t.off(),
  textColor: ink,
  textSize: '26',
  textAlignH: t.alignLeft(),
  textAlignV: t.alignMiddle(),
};
local captionOpts = {
  background: t.off(),
  textColor: muted,
  textSize: '13',
  textAlignH: t.alignLeft(),
  textAlignV: t.alignMiddle(),
};
local controlOpts(color, shape=t.rect()) = {
  background: t.on(),
  color: color,
  cornerRadius: '8',
  grabFocus: t.on(),
  interactive: t.on(),
  outline: t.on(),
  outlineStyle: t.outlineEdges(),
  shape: shape,
};
local pagerPageOpts = {
  background: t.on(),
  color: bg,
  tabColorOff: panel,
  tabColorOn: cyan,
  textColorOff: muted,
  textColorOn: bg,
};

// This target ID belongs to value_readout below. It makes the local-message
// route explicit and easy to inspect in TouchOSC's Messages panel.
local readoutID = '50000000-0000-4000-8000-000000000001';
local updateReadout = t.localMsg({
  triggers: t.anyTrigger('x'),
  type: 'VALUE',
  conversion: 'INTEGER',
  value: 'x',
  scaleMin: '0',
  scaleMax: '127',
  dstType: 'VALUE',
  dstVar: 'text',
  dstID: readoutID,
});

local oscValue(path, value='x', receive='1') = t.oscMsg({
  send: '1',
  receive: receive,
  feedback: '1',
  noDuplicates: '1',
  connections: '1111111111',
  path: t.simplePath(path),
  arguments: t.singleArg(t.valFloat(value)),
  triggers: t.anyTrigger(value),
});
local midiCC(cc, value='x') = t.midiMsg({
  type: 'CONTROLCHANGE',
  channel: '0',
  data1: cc,
  data2: '0',
  feedback: '1',
  triggers: t.anyTrigger(value),
  values: [
    t.midiValue('CONSTANT', '', '0', '15'),
    t.midiValue('CONSTANT', '', '0', '127'),
    t.midiValue('VALUE', value, '0', '127'),
  ],
});
local note(number) = t.midiMsg({
  type: 'NOTE_ON',
  channel: '1',
  data1: number,
  data2: '0',
  triggers: t.anyTrigger('x'),
  values: [
    t.midiValue('CONSTANT', '', '0', '15'),
    t.midiValue('CONSTANT', '', '0', '127'),
    t.midiValue('VALUE', 'x', '0', '127'),
  ],
});
local caption(name, x, y, text) = t.labelNode(name, t.frame(x, y, 210, 22), captionOpts, text);

local momentary = t.buttonNode('momentary', t.frame(42, 96, 82, 82), controlOpts(cyan, t.circle()) + {
  buttonType: t.btnMomentary(),
  outlineStyle: t.outlineCorners(),
  press: t.on(),
  release: t.on(),
  valuePosition: '1',
}) + t.nodeMessages(
  osc=[
    // Constant, property, integer and float arguments in one OSC packet.
    t.oscMsg({
      send: '1',
      connections: '1111111111',
      path: t.namedPath('/press'),
      arguments: t.multiArgs([
        t.constStr('button'),
        t.propName(),
        t.constInt('7'),
        t.constFloat('0.5'),
        t.valFloat('x'),
      ]),
      triggers: t.multiTrigger(['x', 'touch']),
    }),
    // A separate no-argument touch event demonstrates touchTrigger/noArgs.
    t.oscMsg({
      send: '1',
      connections: '1111111111',
      path: t.simplePath('/showcase/momentary/touch'),
      arguments: t.noArgs(),
      triggers: t.touchTrigger(),
    }),
  ],
  midi=[note('36')],
  localMsgs=[updateReadout]
);

// TRIANGLE is a native TouchOSC control shape. The default (north) orientation
// gives the requested upward pointing toggle.
local toggle = t.buttonNode('toggle', t.frame(190, 96, 126, 82), controlOpts(pink, t.triangle()) + {
  buttonType: t.btnToggle(),
  valuePosition: '1',
}) + t.nodeMessages(
  osc=[oscValue('/showcase/toggle')],
  midi=[midiCC('20')],
  localMsgs=[updateReadout]
);

// Its frame is vertical, while horizontal response makes it a deliberately
// cross-oriented control for testing TouchOSC's orientation property.
local verticalFader = t.faderNode('vertical_fader', t.frame(352, 78, 74, 270), controlOpts(lime) + {
  bar: t.on(),
  barDisplay: '1',
  centered: t.off(),
  cursor: t.on(),
  cursorDisplay: t.cursorActive(),
  grid: t.on(),
  gridColor: gridInk,
  gridSteps: '8',
  orientation: t.horizontal(),
  response: t.responseAbs(),
  responseFactor: '100',
}) + t.nodeMessages(osc=[oscValue('/showcase/fader/vertical')], midi=[midiCC('21')], localMsgs=[updateReadout]);

// Conversely, this broad control uses vertical response.
local horizontalFader = t.faderNode('horizontal_fader', t.frame(474, 100, 262, 62), controlOpts(amber) + {
  bar: t.on(),
  barDisplay: '2',
  centered: t.on(),
  cursor: t.on(),
  cursorDisplay: t.cursorAlways(),
  grid: t.on(),
  gridColor: gridInk,
  gridSteps: '6',
  orientation: t.vertical(),
  response: t.responseRel(),
  responseFactor: '55',
}) + t.nodeMessages(osc=[oscValue('/showcase/fader/horizontal')], midi=[midiCC('22')], localMsgs=[updateReadout]);

local encoder = t.encoderNode('encoder', t.frame(486, 214, 142, 142), controlOpts(cyan, t.circle()) + {
  cursor: t.on(),
  cursorDisplay: t.cursorAlways(),
  grid: t.on(),
  gridColor: gridInk,
  gridSteps: '12',
  response: t.responseRel(),
  responseFactor: '70',
}) + t.nodeMessages(
  osc=[oscValue('/showcase/encoder')],
  midi=[midiCC('23')],
  localMsgs=[updateReadout]
);

local xy = t.xyNode('xy_pad', t.frame(770, 76, 210, 210), controlOpts(pink) + {
  cursor: t.on(),
  cursorDisplay: t.cursorActive(),
  gridColor: gridInk,
  gridX: t.on(),
  gridY: t.on(),
  gridStepsX: '8',
  gridStepsY: '8',
  lines: t.on(),
  linesDisplay: '1',
  lockX: t.off(),
  lockY: t.off(),
  response: t.responseAbs(),
  responseFactor: '100',
}) + t.nodeMessages(
  osc=[t.oscMsg({
    send: '1', receive: '1', feedback: '1', connections: '1111111111',
    path: t.simplePath('/showcase/xy'),
    arguments: t.multiArgs([t.valFloat('x'), t.valFloat('y')]),
    triggers: t.multiTrigger(['x', 'y']),
  })],
  midi=[midiCC('24', 'x'), midiCC('25', 'y')]
);

local radio = t.radioNode('radio', t.frame(770, 344, 210, 58), controlOpts(amber) + {
  orientation: t.horizontal(),
  radioType: '1',
  steps: '5',
}) + t.nodeMessages(osc=[oscValue('/showcase/radio')], midi=[midiCC('26')]);

local pageControls = t.groupNode('controls_page', pageFrame, pagerPageOpts + { tabLabel: 'CONTROLS' }, [
  caption('page1_title', 42, 24, 'INTERACTIVE CONTROLS — OSC + MIDI + local feedback'),
  momentary, toggle, verticalFader, horizontalFader, encoder, xy, radio,
  caption('cap_button', 42, 184, 'BUTTON: circular momentary / upward toggle; all outline styles'),
  caption('cap_fader', 352, 354, 'FADER: vertical frame → horizontal / broad frame → vertical'),
  caption('cap_encoder', 474, 366, 'ENCODER: relative + 12-step grid'),
  caption('cap_xy', 770, 292, 'XY: 2 OSC args, 2 MIDI CCs'),
  caption('cap_radio', 770, 410, 'RADIO: 5 horizontal steps'),
  t.labelNode('readout_caption', t.frame(42, 418, 200, 26), captionOpts, 'LOCAL MESSAGE → text value'),
  t.labelNode('value_readout', t.frame(42, 450, 274, 82), controlOpts(panel) + {
    font: t.fontMono(), textColor: ink, textLength: '8', textSize: '42', textAlignH: t.alignCenter(), textAlignV: t.alignMiddle(),
  }, '0') + { '+@ID': readoutID },
  t.textNode('notes', t.frame(352, 430, 628, 96), {
    background: t.on(), color: panel, cornerRadius: '8', textColor: muted,
    textSize: '15', textAlignH: t.alignLeft(), textAlignV: t.alignTop(), textClip: t.on(),
  }, 'Messages use send/receive/feedback/connections, fixed and dynamic OSC paths, multi-arguments, touch/value triggers, MIDI CC + Note On, and a local integer-to-text mapping.'),
]);

local grid = t.gridNode('grid', t.frame(42, 90, 430, 380), controlOpts(cyan) + {
  exclusive: t.on(),
  gridNaming: '1',
  gridOrder: '1',
  gridStart: '1',
  gridType: '1',
  gridX: '4',
  gridY: '4',
}) + t.nodeMessages(
  osc=[t.oscMsg({
    send: '1', connections: '1111111111', path: t.simplePath('/showcase/grid'),
    arguments: t.singleArg(t.valInt('x')), triggers: t.anyTrigger('x'),
  })],
  midi=[midiCC('30')]
);

local scriptButton = t.buttonNode('script_button', t.frame(568, 160, 170, 100), controlOpts(lime) + {
  buttonType: t.btnMomentary(),
  script: t.luaScript('lua/script_button.lua'),
}, ) + t.nodeMessages(osc=[oscValue('/showcase/script-button', receive='0')], midi=[note('48')]);

local pageStructure = t.groupNode('structure_page', pageFrame, pagerPageOpts + { tabLabel: 'STRUCTURE' }, [
  caption('page2_title', 42, 24, 'STRUCTURE + SCRIPTING'),
  t.boxNode('box', t.frame(42, 76, 446, 408), {
    background: t.off(), color: white, cornerRadius: '12', outline: t.on(), outlineStyle: t.outlineFull(),
    visible: t.on(), tag: 'decorative-box',
  }),
  grid,
  caption('cap_grid', 42, 482, 'GRID: 4×4, exclusive, numbered and ordered'),
  scriptButton,
  t.labelNode('script_status', t.frame(528, 286, 500, 64), controlOpts(panel) + {
    font: t.fontMono(), textColor: ink, textSize: '18', textAlignH: t.alignCenter(), textAlignV: t.alignMiddle(),
  }, 'Ready — press the Lua button'),
  t.textNode('script_notes', t.frame(528, 378, 450, 106), {
    background: t.on(), color: panel, cornerRadius: '8', textColor: muted,
    textSize: '14', textAlignH: t.alignLeft(), textAlignV: t.alignTop(),
  }, 'script_button.lua imports lua/lib/format.lua at build time, requires the named Shared Script at runtime, then updates the label. The root contains the shared script once.'),
]);

local shared = t.sharedScript('showcase_common', 'lua/shared/showcase_common.lua');
local pager = t.pagerNode('showcase', rootFrame, {
  background: t.on(),
  color: bg,
  cornerRadius: '0',
  interactive: t.on(),
  tabLabels: t.on(),
  tabbar: t.on(),
  tabbarDoubleTap: t.on(),
  tabbarSize: '46',
  textSizeOff: '14',
  textSizeOn: '17',
  page: '0',
}, [pageControls, pageStructure]) + t.nodeMessages(
  osc=[t.oscMsg({
    send: '1', receive: '1', connections: '1111111111',
    path: t.simplePath('/showcase/page'), arguments: t.singleArg(t.valInt('page')), triggers: t.anyTrigger('page'),
  })],
  midi=[t.midiMsg({
    type: 'PROGRAMCHANGE', channel: '0', data1: '0', data2: '0', triggers: t.anyTrigger('page'),
    values: [
      t.midiValue('CONSTANT', '', '0', '15'),
      t.midiValue('VALUE', 'page', '0', '1'),
      t.midiValue('VALUE', 'page', '0', '127'),
    ],
  })]
);

local root = t.groupNode('root', rootFrame, { background: t.on(), color: bg }, [pager]);
t.project(root, sharedScripts=[shared])
