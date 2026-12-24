function sendControl(name, value)
  local path = "/" .. self.name
  sendOSC(path, value)
end
