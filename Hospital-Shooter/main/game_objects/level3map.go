components {
  id: "level3_NEW"
  component: "/main/assets/maps/level3_NEW.tilemap"
}
embedded_components {
  id: "collisionobject"
  type: "collisionobject"
  data: "collision_shape: \"/main/assets/maps/level3_NEW.tilemap\"\n"
  "type: COLLISION_OBJECT_TYPE_STATIC\n"
  "mass: 0.0\n"
  "friction: 0.1\n"
  "restitution: 0.5\n"
  "group: \"default\"\n"
  "mask: \"player\"\n"
  ""
}
embedded_components {
  id: "collisionobject1"
  type: "collisionobject"
  data: "collision_shape: \"/main/assets/maps/level3_NEW.tilemap\"\n"
  "type: COLLISION_OBJECT_TYPE_STATIC\n"
  "mass: 0.0\n"
  "friction: 0.1\n"
  "restitution: 0.5\n"
  "group: \"default\"\n"
  "mask: \"bullet\"\n"
  ""
}
