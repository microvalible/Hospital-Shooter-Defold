components {
  id: "level1"
  component: "/main/assets/maps/level1old.tilemap"
}
embedded_components {
  id: "playercollisions1"
  type: "collisionobject"
  data: "collision_shape: \"/main/assets/maps/level1old.tilemap\"\n"
  "type: COLLISION_OBJECT_TYPE_STATIC\n"
  "mass: 0.0\n"
  "friction: 0.1\n"
  "restitution: 0.5\n"
  "group: \"default\"\n"
  "mask: \"player\"\n"
  ""
}
embedded_components {
  id: "bulletcollisions1"
  type: "collisionobject"
  data: "collision_shape: \"/main/assets/maps/level1old.tilemap\"\n"
  "type: COLLISION_OBJECT_TYPE_STATIC\n"
  "mass: 0.0\n"
  "friction: 0.1\n"
  "restitution: 0.5\n"
  "group: \"default\"\n"
  "mask: \"bullet\"\n"
  ""
}
embedded_components {
  id: "zombiecollisions"
  type: "collisionobject"
  data: "collision_shape: \"/main/assets/maps/level1old.tilemap\"\n"
  "type: COLLISION_OBJECT_TYPE_STATIC\n"
  "mass: 0.0\n"
  "friction: 0.1\n"
  "restitution: 0.5\n"
  "group: \"default\"\n"
  "mask: \"zombie\"\n"
  ""
}
