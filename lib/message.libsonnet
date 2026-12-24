{
  partialEntry(typ, conv, val):: {
    type: typ,
    conversion: conv,
    value: val,
    scaleMin: '0',
    scaleMax: '1',
  },

  constStr(val):: self.partialEntry('CONSTANT', 'STRING', val),
  constInt(val):: self.partialEntry('CONSTANT', 'INTEGER', val),
  constFloat(val):: self.partialEntry('CONSTANT', 'FLOAT', val),
  propStr(val):: self.partialEntry('PROPERTY', 'STRING', val),
  propName():: self.partialEntry('PROPERTY', 'STRING', 'name'),
  valFloat(val):: self.partialEntry('VALUE', 'FLOAT', val),
  valInt(val):: self.partialEntry('VALUE', 'INTEGER', val),

  simplePath(path):: local t = self; {
    partial: t.constStr(path),
  },

  namedPath(suffix):: local t = self; {
    partial: [
      t.constStr('/'),
      t.propName(),
      t.constStr(suffix),
    ],
  },

  touchTrigger():: {
    trigger: {
      var: 'touch',
      condition: 'ANY',
    },
  },

  anyTrigger(varName):: {
    trigger: {
      var: varName,
      condition: 'ANY',
    },
  },

  multiTrigger(vars):: {
    trigger: [
      {
        var: v,
        condition: 'ANY',
      }
      for v in vars
    ],
  },

  noArgs():: null,

  singleArg(entry):: {
    partial: entry,
  },

  multiArgs(entries):: {
    partial: entries,
  },

  oscMsg(opts):: {
    enabled: std.get(opts, 'enabled', '1'),
    send: std.get(opts, 'send', '0'),
    receive: std.get(opts, 'receive', '0'),
    feedback: std.get(opts, 'feedback', '0'),
    noDuplicates: std.get(opts, 'noDuplicates', '0'),
    connections: std.get(opts, 'connections', '0000000001'),
    path: opts.path,
    arguments: std.get(opts, 'arguments', null),
  } + if std.objectHas(opts, 'triggers') then {
    triggers: opts.triggers,
  } else {},

  midiValue(typ, key='', scaleMin='0', scaleMax='127'):: {
    type: typ,
    key: key,
    scaleMin: scaleMin,
    scaleMax: scaleMax,
  },

  midiMsg(opts):: local t = self; {
    enabled: std.get(opts, 'enabled', '1'),
    send: std.get(opts, 'send', '1'),
    receive: std.get(opts, 'receive', '1'),
    feedback: std.get(opts, 'feedback', '0'),
    noDuplicates: std.get(opts, 'noDuplicates', '0'),
    connections: std.get(opts, 'connections', '1111111111'),
    message: {
      type: opts.type,
      channel: std.get(opts, 'channel', '0'),
      data1: std.get(opts, 'data1', '0'),
      data2: std.get(opts, 'data2', '0'),
    },
    values: {
      value: std.get(opts, 'values', [
        t.midiValue('CONSTANT', '', '0', '15'),
        t.midiValue('CONSTANT', '', '0', '127'),
        t.midiValue('VALUE', 'x', '0', '127'),
      ]),
    },
  } + if std.objectHas(opts, 'triggers') then {
    triggers: opts.triggers,
  } else {},

  localMsg(opts):: {
    enabled: std.get(opts, 'enabled', '1'),
    type: opts.type,
    conversion: opts.conversion,
    value: opts.value,
    scaleMin: std.get(opts, 'scaleMin', '0'),
    scaleMax: std.get(opts, 'scaleMax', '1'),
    dstType: opts.dstType,
    dstVar: opts.dstVar,
    dstID: opts.dstID,
  } + if std.objectHas(opts, 'triggers') then {
    triggers: opts.triggers,
  } else {},

  messageBlock(osc=[], midi=[], localMsgs=[]):: (
    if std.length(osc) > 0 then { osc: osc } else {}
  ) + (
    if std.length(midi) > 0 then { midi: midi } else {}
  ) + (
    if std.length(localMsgs) > 0 then { ['local']: localMsgs } else {}
  ),

  nodeMessages(osc=[], midi=[], localMsgs=[]):: local t = self; {
    messages: t.messageBlock(osc, midi, localMsgs),
  },

  oscMessages(msgs):: local t = self; {
    messages: t.messageBlock(osc=msgs),
  },

  midiMessages(msgs):: local t = self; {
    messages: t.messageBlock(midi=msgs),
  },

  localMessages(msgs):: local t = self; {
    messages: t.messageBlock(localMsgs=msgs),
  },
}
