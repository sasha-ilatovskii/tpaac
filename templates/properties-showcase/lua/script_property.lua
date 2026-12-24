function onValueChanged(key)
  if key == 'x' and self.values.x > 0 then
    self.parent.children.script_status.values.text = 'script property executed'
  end
end
