components {
  id: "placeholdergui"
  component: "/main/assets/GUIs/placeholdergui.gui"
}
embedded_components {
  id: "sprite"
  type: "sprite"
  data: "default_animation: \"placeholder\"\n"
  "material: \"/builtins/materials/sprite.material\"\n"
  "textures {\n"
  "  sampler: \"texture_sampler\"\n"
  "  texture: \"/main/assets/textures/backgrounds.atlas\"\n"
  "}\n"
  ""
  position {
    x: 480.0
    y: 325.0
  }
  scale {
    x: 1.299176
    y: 1.278653
  }
}
