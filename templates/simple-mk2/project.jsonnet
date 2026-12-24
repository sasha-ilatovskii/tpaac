local t = import 'tpaac.libsonnet';

local black = t.color('0', '0', '0', '1');
local yellow = t.color('1', '0.93', '0', '1');
local cyan = t.color('0', '0.77', '0.66', '1');
local transparentYellow = t.color('1', '0.929412', '0', '0');
local labelBg = t.color('0', '0', '0', '0.501961');
local white = t.color('1', '1', '1', '1');

local rootFrame = t.frame(0, 0, 320, 480);
local pageFrame = t.frame(0, 40, 320, 440);

local pageOpts = {
  background: t.on(),
  color: black,
  tabColorOff: black,
  tabColorOn: cyan,
  textColorOff: white,
  textColorOn: white,
};

local faderOpts(color, orientation=t.vertical()) = {
  background: t.on(),
  color: color,
  centered: t.off(),
  interactive: t.on(),
  grabFocus: t.on(),
  orientation: orientation,
  outline: t.on(),
  outlineStyle: t.outlineCorners(),
};

local buttonOpts(color, typ=t.btnMomentary()) = {
  background: t.on(),
  color: color,
  interactive: t.on(),
  grabFocus: t.on(),
  buttonType: typ,
  cornerRadius: '1',
};

local labelOpts = {
  background: t.on(),
  color: labelBg,
  textColor: white,
  textSize: '14',
  textAlignH: t.alignCenter(),
  textAlignV: t.alignMiddle(),
};

local oscPagePath(valueNames=['x']) = {
  partial: [
    t.constStr('/'),
    t.propStr('parent.name'),
    t.constStr('/'),
    t.propName(),
  ],
};

local oscGridPath = {
  partial: [
    t.constStr('/'),
    t.propStr('parent.parent.name'),
    t.constStr('/'),
    t.propStr('parent.name'),
    t.constStr('/'),
    t.propName(),
  ],
};

local oscMirror(path, valueNames=['x'], trigger='x') = t.oscMsg({
  send: '1',
  receive: '1',
  connections: '1111111111',
  path: path,
  arguments: t.multiArgs([t.valFloat(v) for v in valueNames]),
  triggers: t.anyTrigger(trigger),
});

local midiCC(cc, channel='0', value='x', data2='0') = t.midiMsg({
  type: 'CONTROLCHANGE',
  channel: channel,
  data1: cc,
  data2: data2,
  triggers: t.anyTrigger(value),
  values: [
    t.midiValue('CONSTANT', '', '0', '15'),
    t.midiValue('CONSTANT', '', '0', '127'),
    t.midiValue('VALUE', value, '0', '127'),
  ],
});

local midiNote(note, channel='0') = t.midiMsg({
  type: 'NOTE_ON',
  channel: channel,
  data1: note,
  data2: '0',
  triggers: t.anyTrigger('x'),
  values: [
    t.midiValue('CONSTANT', '', '0', '15'),
    t.midiValue('CONSTANT', '', '0', '127'),
    t.midiValue('VALUE', 'x', '0', '127'),
  ],
});

local controlMessages(midi, path=oscPagePath(), localMsgs=[]) = t.nodeMessages(
  osc=[oscMirror(path)],
  midi=[midi],
  localMsgs=localMsgs
);

local ccFader(name, frame, cc, color=yellow, orientation=t.vertical(), localMsgs=[]) =
  t.faderNode(name, frame, faderOpts(color, orientation)) + controlMessages(midiCC(cc), localMsgs=localMsgs);

local ccToggle(name, frame, cc) =
  t.buttonNode(name, frame, buttonOpts(cyan, t.btnToggle())) + controlMessages(midiCC(cc));

local noteButton(name, frame, note) =
  t.buttonNode(name, frame, buttonOpts(yellow)) + controlMessages(midiNote(note));

local numberLabel(name, frame, text) =
  t.labelNode(name, frame, labelOpts, text);

local withID(node, id) = node + { '+@ID': id };

local faderLabelIDs = {
  fader5: '10000000-0000-4000-8000-000000000005',
  fader1: '10000000-0000-4000-8000-000000000001',
  fader2: '10000000-0000-4000-8000-000000000002',
  fader3: '10000000-0000-4000-8000-000000000003',
  fader4: '10000000-0000-4000-8000-000000000004',
};

local faderLabelLocal(labelID) = t.localMsg({
  triggers: t.anyTrigger('x'),
  type: 'VALUE',
  conversion: 'INTEGER',
  value: 'x',
  scaleMin: '0',
  scaleMax: '127',
  dstType: 'VALUE',
  dstVar: 'text',
  dstID: labelID,
});

local bottomToggles = [
  ccToggle('toggle%d' % [i + 1], t.frame(17 + i * 74, 359, 65, 65), '%d' % [5 + i])
  for i in std.range(0, 3)
];

local page1 =
  t.groupNode('1', pageFrame, pageOpts, [
    ccFader('fader5', t.frame(17, 21, 287, 65), '4', cyan, t.horizontal(), [faderLabelLocal(faderLabelIDs.fader5)]),
  ] + [
    ccFader('fader%d' % [i + 1], t.frame(17 + i * 74, 95, 65, 255), '%d' % [i], localMsgs=[faderLabelLocal(faderLabelIDs['fader%d' % [i + 1]])])
    for i in std.range(0, 3)
  ] + bottomToggles + [
    withID(numberLabel('label5', t.frame(141, 41, 40, 25), '0'), faderLabelIDs.fader5),
  ] + [
    withID(numberLabel('label%d' % [i + 1], t.frame(30 + i * 74, 210, 40, 25), '0'), faderLabelIDs['fader%d' % [i + 1]])
    for i in std.range(0, 3)
  ]);

local pushGrid = [
  noteButton(
    'push%d' % [row * 4 + col + 1],
    t.frame(17 + col * 73, 255 - row * 73, 68, 68),
    '%d' % [24 + row * 4 + col]
  )
  for row in std.range(0, 3)
  for col in std.range(0, 3)
];

local pushLabels = [
  numberLabel(
    'label%d' % [i + 1],
    t.frame(60 + (i % 4) * 74, 300 - std.floor(i / 4) * 73, 20, 20),
    '%d' % [i + 1]
  )
  for i in std.range(0, 15)
];

local page2 =
  t.groupNode('2', pageFrame, pageOpts, pushGrid + bottomToggles + pushLabels);

local xyMessages = t.nodeMessages(
  osc=[oscMirror(oscPagePath(), ['x', 'y'])],
  midi=[
    midiCC('0', '0', 'x'),
    midiCC('1', '0', 'y'),
  ]
);

local xyPad =
  t.xyNode('xy', t.frame(15, 20, 290, 290), {
    background: t.on(),
    color: yellow,
    interactive: t.on(),
    grabFocus: t.on(),
    outline: t.on(),
    outlineStyle: t.outlineCorners(),
    gridX: t.on(),
    gridY: t.on(),
    gridStepsX: '4',
    gridStepsY: '4',
  }) + xyMessages;

local transparentButton(name, x) =
  t.buttonNode(name, t.frame(x, 319, 90, 30), buttonOpts(transparentYellow)) + controlMessages(midiCC('9'));

local page3 =
  t.groupNode('3', pageFrame, pageOpts, [
    xyPad,
  ] + bottomToggles + [
    numberLabel('label12', t.frame(140, 25, 40, 25), '0'),
    numberLabel('label13', t.frame(260, 153, 40, 25), '0'),
    transparentButton('buttonLockX', 15),
    transparentButton('buttonReset', 115),
    transparentButton('buttonLockY', 215),
    t.labelNode('labelLockX', t.frame(15, 319, 90, 30), { background: t.off(), color: yellow, textColor: yellow, textAlignH: t.alignCenter(), textAlignV: t.alignMiddle() }, 'LOCK X'),
    t.labelNode('labelReset', t.frame(115, 319, 90, 30), { background: t.off(), color: yellow, textColor: yellow, textAlignH: t.alignCenter(), textAlignV: t.alignMiddle() }, 'RESET'),
    t.labelNode('labelLockY', t.frame(215, 319, 90, 30), { background: t.off(), color: yellow, textColor: yellow, textAlignH: t.alignCenter(), textAlignV: t.alignMiddle() }, 'LOCK Y'),
  ]);

local gridMessages = t.nodeMessages(
  osc=[oscMirror(oscGridPath)],
  midi=[
    t.midiMsg({
      type: 'CONTROLCHANGE',
      channel: '1',
      data1: '0',
      data2: '0',
      triggers: t.anyTrigger('x'),
      values: [
        t.midiValue('CONSTANT', '', '0', '15'),
        t.midiValue('INDEX', '', '0', '1'),
        t.midiValue('VALUE', 'x', '0', '127'),
      ],
    }),
  ]
);

local multitoggle =
  t.gridNode('multitoggle', t.frame(15, 20, 290, 290), {
    background: t.on(),
    color: yellow,
    cornerRadius: '1',
    exclusive: t.off(),
    gridType: '1',
    gridX: '8',
    gridY: '8',
    grabFocus: t.on(),
    interactive: t.on(),
    outline: t.on(),
    outlineStyle: t.outlineCorners(),
  }) + gridMessages;

local gridReset =
  t.buttonNode('buttonReset', t.frame(115, 319, 90, 30), buttonOpts(transparentYellow)) + {
    properties+: {
      property+: [
        t.prop('s', 'script', t.luaScript('lua/reset_multitoggle.lua')),
      ],
    },
  };

local page4 =
  t.groupNode('4', pageFrame, pageOpts, [
    multitoggle,
  ] + bottomToggles + [
    gridReset,
    t.labelNode('labelReset', t.frame(115, 319, 90, 30), { background: t.off(), color: yellow, textColor: yellow, textAlignH: t.alignCenter(), textAlignV: t.alignMiddle() }, 'RESET'),
  ]);

local pager =
  t.pagerNode('pager1', rootFrame, {
    background: t.on(),
    color: black,
    cornerRadius: '1',
    interactive: t.on(),
    tabLabels: t.on(),
    tabbar: t.on(),
    tabbarSize: '40',
    textSizeOff: '12',
    textSizeOn: '15',
  }, [page1, page2, page3, page4]) + t.nodeMessages(
    osc=[
      t.oscMsg({
        send: '1',
        receive: '1',
        connections: '1111111111',
        path: t.simplePath('/page'),
        arguments: t.singleArg(t.valFloat('page')),
        triggers: t.anyTrigger('page'),
      }),
    ],
    midi=[
      t.midiMsg({
        type: 'PROGRAMCHANGE',
        channel: '0',
        data1: '0',
        data2: '0',
        triggers: t.anyTrigger('page'),
        values: [
          t.midiValue('CONSTANT', '', '0', '15'),
          t.midiValue('VALUE', 'page', '1', '2'),
          t.midiValue('VALUE', 'page', '0', '127'),
        ],
      }),
    ]
  );

local root = t.groupNode('group', rootFrame, {
  background: t.on(),
  color: black,
}, [pager]);

t.project(root)
