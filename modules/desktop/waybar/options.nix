{ lib, ... }: with lib;
{
  options.waybar.styles = lib.mkOption {
    type = lib.types.lines;
    default = "";
    description = "Waybar CSS styles";
  };

  options.waybar.components = {
  };
}
