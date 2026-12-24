---@import "lib/osc"

function onValueChanged(key)
  if key == "x" then
    sendControl(self.name, self.values.x)
  end
end
