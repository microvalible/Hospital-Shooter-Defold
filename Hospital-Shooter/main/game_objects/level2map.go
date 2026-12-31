components {
  id: "level2_NEW"
  component: "/main/assets/maps/level2_NEW.tilemap"
}
embedded_components {
  id: "bulletcollision"
  type: "collisionobject"
  data: "collision_shape: \"/main/assets/maps/level2_NEW.tilemap\"\n"
  "type: COLLISION_OBJECT_TYPE_STATIC\n"
  "mass: 0.0\n"
  "friction: 0.1\n"
  "restitution: 0.5\n"
  "group: \"default\"\n"
  "mask: \"bullet\"\n"
  ""
}
embedded_components {
  id: "wallcollision"
  type: "collisionobject"
  data: "collision_shape: \"/main/assets/maps/level2_NEW.tilemap\"\n"
  "type: COLLISION_OBJECT_TYPE_STATIC\n"
  "mass: 0.0\n"
  "friction: 0.1\n"
  "restitution: 0.5\n"
  "group: \"default\"\n"
  "mask: \"player\"\n"
  ""
}
