{ layersDir }: {
  name = "mountains";
  enabled = true;
  source = "${layersDir}/mountains.png";
  layer_type = "static";
  z_index = 2;
  depth = 0.8;
  opacity = 1.0;
  blend_mode = "Normal";
  offset = [
    0.0
    0.0
  ];
  parallax_speed = 0.5;
  react_to_audio = true;
  react_to_mouse = true;
  mouse_depth_factor = 0.4;
  mouse = {
    enabled = true;
    sensitivity = 0.35;
    max_offset = [
      20.0
      10.0
    ];
  };
  audio = {
    enabled = true;
    frequency_zone = "Low";
    response_curve = "Smooth";
    amplitude_sensitivity = 0.4;
    transform = {
      shift = false;
      scale = true;
      rotate = false;
      scale_amount = 0.06;
    };
  };
}
