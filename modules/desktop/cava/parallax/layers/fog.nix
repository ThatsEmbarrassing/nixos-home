{ layersDir }: {
  name = "fog";
  enabled = true;
  source = "${layersDir}/fog.png";
  layer_type = "static";
  z_index = 3;
  depth = 1.0;
  opacity = 0.45;
  blend_mode = "Screen";
  offset = [
    0.0
    0.45
  ];
  parallax_speed = 0.9;
  react_to_mouse = true;
  mouse_depth_factor = 0.6;
  mouse = {
    enabled = true;
    sensitivity = 0.4;
    max_offset = [
      45.0
      15.0
    ];
  };
  animation = {
    enabled = true;
    type = "Float";
    speed = 0.15;
    amplitude = 0.15;
  };
}
