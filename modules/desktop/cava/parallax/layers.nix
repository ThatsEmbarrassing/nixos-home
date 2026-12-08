{ layersDir }:
let
  specification = builtins.fromJSON (builtins.readFile ./layers.json);

  toCavaLayer =
    layer:
    (builtins.removeAttrs layer [ "file" ])
    // {
      source = "${layersDir}/layers/${layer.file}";
    };
in
map toCavaLayer specification.layers
