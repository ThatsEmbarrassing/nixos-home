{ pkgs, root, ... }:
let
  parallaxAssets = import ./cava/parallax/assets.nix {
    inherit pkgs root;
  };
in
{
  stylix = {
    enable = true;
    image = "${parallaxAssets}/previews/palette.png";
    polarity = "dark";

    autoEnable = false;
  };
}
