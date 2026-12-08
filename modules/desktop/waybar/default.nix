{ config, lib, ... }:
let
  colors = config.myTheme.colors.semantic;
  components = config.waybar.components;

  colorDefinitions = ''
    @define-color success ${colors.success};
    @define-color idle ${colors.idle};
    @define-color warning ${colors.warning};
    @define-color critical ${colors.critical};
    @define-color info ${colors.info};
  '';
in
{
  imports = [
    ./components

    ./options.nix
  ];

  waybar.components = {
    cpu = {
      enable = true;
      interval = 1;
      thresholds = {
        idle = 10;
        warning = 65;
        critical = 85;
      };
      extraArgs = [
        "-format"
        "{usage} ({temp})"
      ];
    };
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

        modules-left = lib.optional components.cpu.enable "custom/cpu";
        modules-center = [ ];
        modules-right = [ ];
      };
    };

    style = ''
      ${colorDefinitions}

      ${builtins.readFile ./styles/style.css}

      ${builtins.readFile ./components/styles/sensor.css}

      ${config.waybar.styles}
    '';
  };
}
