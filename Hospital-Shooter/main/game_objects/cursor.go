components {
  id: "cursor"
  component: "/main/scripts/cursor.script"
}
embedded_components {
  id: "sprite"
  type: "sprite"
  data: "default_animation: \"green\"\n"
  "material: \"/builtins/materials/sprite.material\"\n"
  "textures {\n"
  "  sampler: \"texture_sampler\"\n"
  "  texture: \"/main/assets/textures/cursor.tilesource\"\n"
  "}\n"
  ""
}
