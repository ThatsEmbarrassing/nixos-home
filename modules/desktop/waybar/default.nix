{ ... }: {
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

        modules-left = [
          "cpu"
          "memory"
        ];

        modules-center = [
          "clock"
        ];

        modules-right = [
          "network"
          "pulseaudio"
          "tray"
        ];
      };
    };
  };
}
