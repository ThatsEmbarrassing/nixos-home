# Generates a Waybar "sensor" component (cpu/gpu/ram/disk) from a small spec.
#
# This helper only wires the parts shared by the metric sensors: the exec line,
# the "custom/<id>" block and the state icons. Anything sensor-specific goes
# through extraArgs (freeform flags) or, if a component wants a first-class
# option (e.g. thresholds), through the mkExecArgs hook, which turns the
# component's own options into extra CLI arguments.
#
# The component owns its options and the "custom/<id>" module block. The bar
# layout (modules-left/center/right) is assembled centrally in waybar/default.nix,
# and the shared state CSS lives in components/styles/sensor.css.
{
  mkSensorModule =
    {
      name, # "cpu"
      binName ? "${name}_info",
      moduleId ? "custom/${name}",
      defaultIcons,
      defaultFormat,
      minLength ? 12,
      align ? "right",
      mkExecArgs ? (_: [ ]),
    }:
    {
      config,
      lib,
      pkgs,
      ...
    }:
    let
      cfg = config.waybar.components.${name};

      sensor = pkgs.buildGoModule {
        pname = "waybar-sensor-${name}";
        version = "0.1.0";
        src = ./sensors;
        vendorHash = null;
        subPackages = [ "cmd/${binName}" ];
        meta.mainProgram = binName;
      };
    in
    {
      options.waybar.components.${name} = {
        enable = lib.mkEnableOption "the ${name} sensor module for Waybar";

        package = lib.mkOption {
          type = lib.types.package;
          default = sensor;
          description = "Package providing the ${binName} binary.";
        };

        interval = lib.mkOption {
          type = lib.types.ints.positive;
          default = 2;
          description = "Seconds between updates.";
        };

        extraArgs = lib.mkOption {
          type = lib.types.listOf lib.types.str;
          default = [ ];
          description = "Extra command line arguments for ${binName}.";
        };

        format = lib.mkOption {
          type = lib.types.str;
          default = defaultFormat;
          description = "Waybar format string for the module.";
        };

        icons = lib.mkOption {
          type = lib.types.attrsOf lib.types.str;
          default = defaultIcons;
          description = "Icon glyphs keyed by load state (idle/normal/warning/critical).";
        };
      };

      config = lib.mkIf cfg.enable {
        programs.waybar.settings.mainBar.${moduleId} = {
          min-length = minLength;
          align = align;
          exec = lib.escapeShellArgs ([ (lib.getExe cfg.package) ] ++ mkExecArgs cfg ++ cfg.extraArgs);
          return-type = "json";
          interval = cfg.interval;
          format = cfg.format;
          format-icons = cfg.icons;
        };
      };
    };
}
