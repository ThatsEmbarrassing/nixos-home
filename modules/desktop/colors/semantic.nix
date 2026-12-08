{ lib, ... }: {
  options.myTheme.colors.semantic = lib.mkOption {
    type = lib.types.attrsOf lib.types.str;

    default = {
      success = "#9dbb9b";
      idle = "#8592a5";
      warning = "#d6bd82";
      critical = "#d47f88";
      info = "#8daacb";
    };

    description = "Semantic colors";
  };
}
