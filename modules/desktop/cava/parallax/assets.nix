{ pkgs, root }:
let
  assetsDir = builtins.path {
    path = "${root}/assets";
    name = "cava-bg-source-assets";
  };

  pythonEnv = pkgs.python3.withPackages (ps: [
    ps.opencv4
    ps.numpy
  ]);
in
pkgs.runCommand "cava-bg-parallax-assets"
  {
    nativeBuildInputs = [ pythonEnv ];
  }
  ''
    export PYTHONPATH="${./generator}"

    python3 ${./generator/main.py} \
      --wallpaper "${assetsDir}/wallpaper.jpg" \
      --sky "${assetsDir}/planet_sky.jpg" \
      --layers-config "${./layers.json}" \
      --output "$out"

  ''
