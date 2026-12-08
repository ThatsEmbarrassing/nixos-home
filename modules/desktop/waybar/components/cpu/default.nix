# (import ../lib.nix).mkSensorModule {
#   name = "cpu";
#
#   defaultIcons = {
#     idle = builtins.fromJSON "\"\\uf186\""; # fa-moon
#     normal = builtins.fromJSON "\"\\uf2db\""; # fa-microchip
#     warning = builtins.fromJSON "\"\\uf071\""; # fa-exclamation-triangle
#     critical = builtins.fromJSON "\"\\uf06d\""; # fa-fire
#   };
#
#   defaultFormat = "{icon} {text}";
# }

{ lib, ... }:
let
  base = (import ../lib.nix).mkSensorModule {
    name = "cpu";

    defaultIcons = {
      idle = builtins.fromJSON "\"\\uf186\""; # fa-moon
      normal = builtins.fromJSON "\"\\uf2db\""; # fa-microchip
      warning = builtins.fromJSON "\"\\uf071\""; # fa-exclamation-triangle
      critical = builtins.fromJSON "\"\\uf06d\""; # fa-fire
    };

    defaultFormat = "{icon} {text}";

    mkExecArgs =
      c:
      lib.optionals (c.thresholds != null) [
        "-idle"
        (toString c.thresholds.idle)
        "-warning"
        (toString c.thresholds.warning)
        "-critical"
        (toString c.thresholds.critical)
      ];

  };
in
{
  imports = [ base ];

  options.waybar.components.cpu.thresholds = lib.mkOption {
    type = lib.types.nullOr (lib.types.attrsOf (lib.types.either lib.types.int lib.types.float));
    default = null;
    description = "Usage thresholds { idle, warning, critical }";
  };
}
