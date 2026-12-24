local t = import 'tpaac.libsonnet';

local accent = t.color('0.15', '0.72', '0.95', '1');
local panel = t.color('0.05', '0.06', '0.065', '1');
local ink = t.color('0.94', '0.96', '0.98', '1');

local titleOpts = {
  background: t.off(),
  textColor: ink,
  textSize: '24',
  textAlignH: t.alignLeft(),
  textAlignV: t.alignMiddle(),
};
local title = t.labelNode('title', t.frame(40, 28, 420, 48), titleOpts, 'TPAAC Basic');

local padOpts = {
  background: t.on(),
  color: t.color('0.09', '0.10', '0.11', '1'),
  outline: t.on(),
  outlineStyle: t.outlineEdges(),
  interactive: t.on(),
  grabFocus: t.on(),
  gridX: t.on(),
  gridY: t.on(),
  gridStepsX: '8',
  gridStepsY: '8',
};
local pad = t.xyNode('pad', t.frame(40, 100, 420, 420), padOpts) + t.oscMessages([
  t.oscMsg({
    send: '1',
    path: t.simplePath('/pad'),
    arguments: t.multiArgs([
      t.valFloat('x'),
      t.valFloat('y'),
    ]),
    triggers: t.multiTrigger(['x', 'y']),
  }),
]);

local faderOpts = {
  background: t.on(),
  color: accent,
  interactive: t.on(),
  grabFocus: t.on(),
  orientation: t.vertical(),
};
local faders = [
  t.faderNode('fader-%d' % [i + 1], t.frame(520 + i * 72, 100, 54, 320), faderOpts) + t.oscMessages([
    t.oscMsg({
      send: '1',
      path: t.simplePath('/fader-%d' % [i + 1]),
      arguments: t.singleArg(t.valFloat('x')),
      triggers: t.anyTrigger('x'),
    }),
  ])
  for i in std.range(0, 3)
];

local buttonOpts = {
  background: t.on(),
  color: accent,
  interactive: t.on(),
  grabFocus: t.on(),
  buttonType: t.btnToggle(),
  cornerRadius: '6',
};
local buttons = [
  t.buttonNode('toggle-%d' % [i + 1], t.frame(520 + i * 72, 420, 54, 54), buttonOpts) + t.oscMessages([
    t.oscMsg({
      send: '1',
      path: t.simplePath('/toggle-%d' % [i + 1]),
      arguments: t.singleArg(t.valFloat('x')),
      triggers: t.anyTrigger('x'),
    }),
  ])
  for i in std.range(0, 3)
];

local rootOpts = {
  background: t.on(),
  color: panel,
};
local root = t.groupNode('root', t.frame(0, 0, 960, 540), rootOpts, [title, pad] + faders + buttons);

t.project(root)
