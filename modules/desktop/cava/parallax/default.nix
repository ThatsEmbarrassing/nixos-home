{ pkgs, root, ... }:
let
  assets = import ./assets.nix {
    inherit pkgs root;
  };
in
{
  programs.cava-bg.settings.parallax = {
    enabled = true;
    profile_source = "normal";
    enable_3d_depth = true;

    show_visualizer = true;
    visualizer_as_parallax_layer = true;
    visualizer_layer_index = 1;

    mousee.enabled = false;

    layers = import ./layers.nix {
      layersDir = assets;
    };
  };
}
