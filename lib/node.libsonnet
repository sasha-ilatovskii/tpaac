{
  on():: '1',
  off():: '0',

  rect():: '1',
  circle():: '2',
  triangle():: '3',
  diamond():: '4',
  pentagon():: '5',
  hexagon():: '6',

  outlineFull():: '0',
  outlineEdges():: '2',
  outlineCorners():: '1',

  horizontal():: '0',
  vertical():: '1',

  orientNorth():: '0',
  orientEast():: '1',
  orientSouth():: '2',
  orientWest():: '3',

  pointerOldest():: '0',
  pointerNewest():: '1',

  alignLeft():: '1',
  alignCenter():: '2',
  alignRight():: '3',
  alignTop():: '1',
  alignMiddle():: '2',
  alignBottom():: '3',

  responseAbs():: '0',
  responseRel():: '1',

  cursorAlways():: '0',
  cursorActive():: '1',

  btnMomentary():: '0',
  btnToggleRelease():: '1',
  btnTogglePress():: '2',
  btnToggle():: self.btnToggleRelease(),

  radioSelect():: '0',
  radioMeter():: '1',

  fontDefault():: '0',
  fontMono():: '1',

  prop(typ, key, val):: {
    '+@type': typ,
    key: key,
    value: val,
  },

  color(r, g, b, a):: {
    r: r,
    g: g,
    b: b,
    a: a,
  },

  frame(x='0', y='0', w='10', h='10'):: {
    x: x,
    y: y,
    w: w,
    h: h,
  },

  valEntry(key, defaultVal):: {
    key: key,
    locked: '0',
    lockedDefaultCurrent: '0',
    default: defaultVal,
    defaultPull: '0',
  },

  touchValue():: self.valEntry('touch', 'false'),
  textValue(textDefault):: self.valEntry('text', textDefault),
  xyValue():: self.valEntry('x', '0'),

  baseProps(name, frm, opts={}, extra=[]):: [
    self.prop('b', 'background', std.get(opts, 'background', '0')),
    self.prop('c', 'color', std.get(opts, 'color', self.color('1', '1', '1', '1'))),
    self.prop('f', 'cornerRadius', std.get(opts, 'cornerRadius', '0')),
  ] + extra + [
    self.prop('r', 'frame', frm),
    self.prop('b', 'grabFocus', std.get(opts, 'grabFocus', '0')),
    self.prop('b', 'interactive', std.get(opts, 'interactive', '0')),
    self.prop('b', 'locked', '0'),
    self.prop('s', 'name', name),
    self.prop('i', 'orientation', std.get(opts, 'orientation', '0')),
    self.prop('b', 'outline', std.get(opts, 'outline', '0')),
    self.prop('i', 'outlineStyle', std.get(opts, 'outlineStyle', '0')),
    self.prop('i', 'pointerPriority', std.get(opts, 'pointerPriority', '0')),
  ] + (if std.objectHas(opts, 'script') then [
    self.prop('s', 'script', opts.script),
  ] else []) + [
    self.prop('i', 'shape', std.get(opts, 'shape', '1')),
  ] + (if std.objectHas(opts, 'tabColorOff') then [
    self.prop('c', 'tabColorOff', opts.tabColorOff),
  ] else []) + (if std.objectHas(opts, 'tabColorOn') then [
    self.prop('c', 'tabColorOn', opts.tabColorOn),
  ] else []) + (if std.objectHas(opts, 'tabLabel') then [
    self.prop('s', 'tabLabel', opts.tabLabel),
  ] else []) + (if std.objectHas(opts, 'textColorOff') then [
    self.prop('c', 'textColorOff', opts.textColorOff),
  ] else []) + (if std.objectHas(opts, 'textColorOn') then [
    self.prop('c', 'textColorOn', opts.textColorOn),
  ] else []) + (if std.objectHas(opts, 'tag') then [
    self.prop('s', 'tag', opts.tag),
  ] else []) + [
    self.prop('b', 'visible', std.get(opts, 'visible', '1')),
  ],

  makeNode(typ, name, frm, opts={}, vals=[], children=null, extra=[], msgs=null):: local t = self; {
    '+@type': typ,
    properties: {
      property: t.baseProps(name, frm, opts, extra),
    },
    values: {
      value: vals,
    },
  } + (if children != null && std.length(children) > 0 then {
    children: {
      node: children,
    },
  } else {}) + (if msgs != null then {
    messages: msgs,
  } else {}),

  boxNode(name, frm, opts={}):: self.makeNode('BOX', name, frm, opts, self.touchValue()),
  groupNode(name, frm, opts={}, children=[]):: self.makeNode('GROUP', name, frm, opts, self.touchValue(), children),

  textNode(name, frm, opts={}, textDefault=''):: self.makeNode('TEXT', name, frm, opts, [
    self.textValue(textDefault),
    self.touchValue(),
  ], null, [
    self.prop('i', 'font', std.get(opts, 'font', '0')),
    self.prop('i', 'textAlignH', std.get(opts, 'textAlignH', '3')),
    self.prop('i', 'textAlignV', std.get(opts, 'textAlignV', '3')),
    self.prop('b', 'textClip', std.get(opts, 'textClip', '1')),
    self.prop('c', 'textColor', std.get(opts, 'textColor', self.color('1', '1', '1', '1'))),
    self.prop('i', 'textSize', std.get(opts, 'textSize', '14')),
    self.prop('b', 'textWrap', std.get(opts, 'textWrap', '0')),
  ]),

  labelNode(name, frm, opts={}, textDefault=''):: self.makeNode('LABEL', name, frm, opts, [
    self.textValue(textDefault),
    self.touchValue(),
  ], null, [
    self.prop('i', 'font', std.get(opts, 'font', '0')),
    self.prop('i', 'textAlignH', std.get(opts, 'textAlignH', '3')),
    self.prop('i', 'textAlignV', std.get(opts, 'textAlignV', '3')),
    self.prop('b', 'textClip', std.get(opts, 'textClip', '1')),
    self.prop('c', 'textColor', std.get(opts, 'textColor', self.color('1', '1', '1', '1'))),
    self.prop('i', 'textLength', std.get(opts, 'textLength', '0')),
    self.prop('i', 'textSize', std.get(opts, 'textSize', '14')),
  ]),

  buttonNode(name, frm, opts={}):: self.makeNode('BUTTON', name, frm, opts, [
    self.xyValue(),
    self.touchValue(),
  ], null, [
    self.prop('i', 'buttonType', std.get(opts, 'buttonType', '0')),
    self.prop('b', 'press', std.get(opts, 'press', '1')),
    self.prop('b', 'release', std.get(opts, 'release', '1')),
    self.prop('b', 'valuePosition', std.get(opts, 'valuePosition', '0')),
  ]),

  encoderNode(name, frm, opts={}):: self.makeNode('ENCODER', name, frm, opts, [
    self.xyValue(),
    self.valEntry('y', '0'),
    self.touchValue(),
  ], null, [
    self.prop('b', 'cursor', std.get(opts, 'cursor', '1')),
    self.prop('i', 'cursorDisplay', std.get(opts, 'cursorDisplay', '0')),
    self.prop('b', 'grid', std.get(opts, 'grid', '0')),
    self.prop('c', 'gridColor', std.get(opts, 'gridColor', self.color('1', '1', '1', '0.25'))),
    self.prop('i', 'gridSteps', std.get(opts, 'gridSteps', '2')),
    self.prop('i', 'response', std.get(opts, 'response', '0')),
    self.prop('i', 'responseFactor', std.get(opts, 'responseFactor', '100')),
  ]),

  radialNode(name, frm, opts={}):: self.makeNode('RADIAL', name, frm, opts, [
    self.xyValue(),
    self.touchValue(),
  ], null, [
    self.prop('b', 'centered', std.get(opts, 'centered', '0')),
    self.prop('b', 'grid', std.get(opts, 'grid', '0')),
    self.prop('c', 'gridColor', std.get(opts, 'gridColor', self.color('1', '1', '1', '0.25'))),
    self.prop('i', 'gridSteps', std.get(opts, 'gridSteps', '2')),
    self.prop('b', 'inverted', std.get(opts, 'inverted', '0')),
    self.prop('i', 'response', std.get(opts, 'response', '0')),
    self.prop('i', 'responseFactor', std.get(opts, 'responseFactor', '100')),
  ]),

  faderNode(name, frm, opts={}):: self.makeNode('FADER', name, frm, opts, [
    self.xyValue(),
    self.touchValue(),
  ], null, [
    self.prop('b', 'bar', std.get(opts, 'bar', '1')),
    self.prop('i', 'barDisplay', std.get(opts, 'barDisplay', '0')),
    self.prop('b', 'centered', std.get(opts, 'centered', '0')),
    self.prop('b', 'cursor', std.get(opts, 'cursor', '1')),
    self.prop('i', 'cursorDisplay', std.get(opts, 'cursorDisplay', '0')),
    self.prop('b', 'grid', std.get(opts, 'grid', '0')),
    self.prop('c', 'gridColor', std.get(opts, 'gridColor', self.color('1', '1', '1', '0.25'))),
    self.prop('i', 'gridSteps', std.get(opts, 'gridSteps', '2')),
    self.prop('i', 'response', std.get(opts, 'response', '0')),
    self.prop('i', 'responseFactor', std.get(opts, 'responseFactor', '100')),
  ]),

  xyNode(name, frm, opts={}):: self.makeNode('XY', name, frm, opts, [
    self.xyValue(),
    self.valEntry('y', '0'),
    self.touchValue(),
  ], null, [
    self.prop('b', 'cursor', std.get(opts, 'cursor', '0')),
    self.prop('i', 'cursorDisplay', std.get(opts, 'cursorDisplay', '0')),
    self.prop('c', 'gridColor', std.get(opts, 'gridColor', self.color('1', '1', '1', '0.25'))),
    self.prop('i', 'gridStepsX', std.get(opts, 'gridStepsX', '2')),
    self.prop('i', 'gridStepsY', std.get(opts, 'gridStepsY', '2')),
    self.prop('b', 'gridX', std.get(opts, 'gridX', '0')),
    self.prop('b', 'gridY', std.get(opts, 'gridY', '0')),
    self.prop('b', 'lines', std.get(opts, 'lines', '0')),
    self.prop('i', 'linesDisplay', std.get(opts, 'linesDisplay', '0')),
    self.prop('b', 'lockX', std.get(opts, 'lockX', '0')),
    self.prop('b', 'lockY', std.get(opts, 'lockY', '0')),
    self.prop('i', 'response', std.get(opts, 'response', '0')),
    self.prop('i', 'responseFactor', std.get(opts, 'responseFactor', '100')),
  ]),

  radarNode(name, frm, opts={}):: self.makeNode('RADAR', name, frm, opts, [
    self.xyValue(),
    self.valEntry('y', '0'),
    self.touchValue(),
  ], null, [
    self.prop('b', 'cursor', std.get(opts, 'cursor', '0')),
    self.prop('i', 'cursorDisplay', std.get(opts, 'cursorDisplay', '0')),
    self.prop('c', 'gridColor', std.get(opts, 'gridColor', self.color('1', '1', '1', '0.25'))),
    self.prop('i', 'gridStepsX', std.get(opts, 'gridStepsX', '2')),
    self.prop('i', 'gridStepsY', std.get(opts, 'gridStepsY', '2')),
    self.prop('b', 'gridX', std.get(opts, 'gridX', '0')),
    self.prop('b', 'gridY', std.get(opts, 'gridY', '0')),
    self.prop('b', 'lines', std.get(opts, 'lines', '0')),
    self.prop('i', 'linesDisplay', std.get(opts, 'linesDisplay', '0')),
    self.prop('b', 'lockX', std.get(opts, 'lockX', '0')),
    self.prop('b', 'lockY', std.get(opts, 'lockY', '0')),
  ]),

  radioNode(name, frm, opts={}):: self.makeNode('RADIO', name, frm, opts, [
    self.xyValue(),
    self.touchValue(),
  ], null, [
    self.prop('i', 'radioType', std.get(opts, 'radioType', '0')),
    self.prop('i', 'steps', std.get(opts, 'steps', '4')),
  ]),

  gridNode(name, frm, opts={}, children=[]):: self.makeNode('GRID', name, frm, opts, self.touchValue(), children, [
    self.prop('b', 'exclusive', std.get(opts, 'exclusive', '0')),
    self.prop('i', 'gridNaming', std.get(opts, 'gridNaming', '0')),
    self.prop('i', 'gridOrder', std.get(opts, 'gridOrder', '0')),
    self.prop('i', 'gridStart', std.get(opts, 'gridStart', '0')),
    self.prop('i', 'gridType', std.get(opts, 'gridType', '0')),
    self.prop('i', 'gridX', std.get(opts, 'gridX', '1')),
    self.prop('i', 'gridY', std.get(opts, 'gridY', '1')),
  ]),

  pagerNode(name, frm, opts={}, children=[]):: self.makeNode('PAGER', name, frm, opts, [
    self.valEntry('page', std.get(opts, 'page', '0')),
    self.touchValue(),
  ], children, [
    self.prop('b', 'tabLabels', std.get(opts, 'tabLabels', '1')),
    self.prop('b', 'tabbar', std.get(opts, 'tabbar', '1')),
    self.prop('b', 'tabbarDoubleTap', std.get(opts, 'tabbarDoubleTap', '0')),
    self.prop('i', 'tabbarSize', std.get(opts, 'tabbarSize', '40')),
    self.prop('i', 'textSizeOff', std.get(opts, 'textSizeOff', '12')),
    self.prop('i', 'textSizeOn', std.get(opts, 'textSizeOn', '15')),
  ]),
}
