function onValueChanged(key)
  if key == "x" or key == "y" then
    sendOSC("/" .. self.name, self.values.x, self.values.y)
  end
end
