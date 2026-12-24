local node = import 'node.libsonnet';
local message = import 'message.libsonnet';
local layout = import 'layout.libsonnet';

node + message + {
  // Build-time geometry helpers. See templates/layout-showcase.
  layout: layout,

  project(rootNode, sharedScripts=[]):: {
    '+p_xml': {
      version: '1.0',
      encoding: 'UTF-8',
    },
    lexml: {
      '+@version': if std.length(sharedScripts) > 0 then '6' else '5',
      node: rootNode + (if std.length(sharedScripts) > 0 then {
        includes: {
          include: sharedScripts,
        },
      } else {}),
    },
  },

  luaScript(src):: std.native('tpaacLuaScript')(src),
  sharedScript(name, src):: std.native('tpaacSharedScript')(name, src),
}
