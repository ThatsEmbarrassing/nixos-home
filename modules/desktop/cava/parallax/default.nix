{
  pkgs,
  inputs,
  root,
  ...
}:
let
  pythonEnv = pkgs.python3.withPackages (ps: [
    ps.opencv4
    ps.numpy
  ]);

  wallpaperLayers =
    pkgs.runCommand "cava-bg-wallpaper-layers"
      {
        nativeBuildInputs = [ pythonEnv ];
        src = root + "/assets/wallpaper.jpg";
        sky_src = root + "/assets/planet_sky.jpg";
      }
      ''
        mkdir -p $out
        python3 ${./scripts/slice.py}
      '';
in
{
  programs.cava-bg.settings.parallax = {
    enabled = true;
    profile_source = "normal";
    mode = "Animated";
    enable_3d_depth = true;
    show_visualizer = true;
    visualizer_as_parallax_layer = true;
    visualizer_layer_index = 1;
    mouse.enabled = false;

    layers = import ./layers { layersDir = wallpaperLayers; };
  };
}
