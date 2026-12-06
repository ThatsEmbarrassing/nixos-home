{ layersDir }: {
  name = "sky";
  enabled = true;
  source = "${layersDir}/sky.png";
  layer_type = "static";
  z_index = 0;
  depth = 0.0;
  opacity = 1.0;
  blend_mode = "Normal";
  offset = [
    0.0
    0.0
  ];
  parallax_speed = 0.0;
  react_to_audio = false;
  react_to_mouse = false;
}
