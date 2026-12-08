{ config, ... }:
let
  colors = config.myTheme.colors.semantic;

  colorDefinitions = ''
    @define-color success ${colors.success}
    @define-color idle ${colors.idle}
    @define-color warning ${colors.warning}
    @define-color critical ${colors.critical}
    @define-color info ${colors.info}
  '';
in
{
  imports = [
    ./components

    ./options.nix
  ];

  waybar.components = {
    cpu.enable = true;
  };

  programs.waybar = {
    enable = true;
    systemd = {
      enable = true;
      targets = [ "cosmic-session.target" ];
    };

    settings = {
      mainBar = {
        layer = "top";
        position = "top";
        height = 28;
        spacing = 8;
      };
    };

    style = ''
      ${colorDefinitions}

      ${builtins.readFile ./styles/style.css}

      ${config.waybar.styles}
    '';
  };
}
