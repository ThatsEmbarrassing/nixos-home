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
    targets.kitty.enable = true;

    fonts = {
      monospace = {
        package = pkgs.nerd-fonts.fira-code;
        name = "FiraCodeMono Nerd Font";
      };
      sizes.terminal = 12;
    };

    opacity.terminal = 0.85;

    override = {
      base08 = "e06c75";
      base09 = "d19a66";
      base0A = "e5c07b";
      base0B = "98c379";
      base0C = "56b6c2";
      base0D = "61afef";
      base0E = "c678dd";
      base0F = "be7890";
    };

  };
}
