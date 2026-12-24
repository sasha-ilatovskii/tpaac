---@import "lib/format"
require('showcase_common')

function onValueChanged(key)
  if key == 'x' and self.values.x > 0 then
    self.parent.children.script_status.values.text = showcaseStatus(self.name, self.values.x)
  end
end
