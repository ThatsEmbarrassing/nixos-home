{ pkgs, ... }: {
  imports = [
    ./parallax

    ./audio.nix
    ./colors.nix
    ./display.nix
    ./general.nix
  ];

  programs.cava-bg = {
    enable = true;

    settings.wallpaper = {
      auto_detect_wallpaper = false;
      sync_interval_seconds = 3600.0;
    };

    settings.xray.enabled = false;

    systemd = {
      memoryMax = "500M";
    };

    settings.performance.idle_mode = {
      enabled = false;
    };
  };

  systemd.user.services.cava-bg.Service = {
    Environment = [ "RUST_LOG=error" ];
    ExecStartPre = [
      "${pkgs.coreutils}/bin/sleep 2"
      "-${pkgs.procps}/bin/pkill -STOP -f cosmic-bg"
    ];
    ExecStopPost = "-${pkgs.procps}/bin/pkill -CONT -f cosmic-bg";
  };
}
