{ layersDir }: [
  (import ./mountains.nix {
    inherit layersDir;
  })

  (import ./sky.nix {
    inherit layersDir;
  })

  (import ./fog.nix {
    inherit layersDir;
  })
]
