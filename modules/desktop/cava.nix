{ ... }: {
  programs.cava-bg = {
    enable = true;

    settings = {
      general = {
        framerate = 60;
        autosens = true;
      };

      audio.bar-count = 76;
      colors.use_gradient = true;
      xray.enabled = false;
    };

    systemd = {
      memoryMax = "500M";
    };
  };
}
