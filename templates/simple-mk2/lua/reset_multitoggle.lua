function onValueChanged()
  if self.values.touch then
    local matrix = self.parent.children.multitoggle.children
    for i = 1, #matrix do
      matrix[i].values.x = 0
    end
  end
end
