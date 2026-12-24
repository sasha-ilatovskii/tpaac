---@import "lib/format"

-- A named TouchOSC Shared Script. It is emitted once at the layout root.
function showcaseStatus(controlName, value)
  return controlName .. " → " .. percent(value)
end
