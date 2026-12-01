{ ... }: {
  programs.zellij = {
    enable = true;
    exitShellOnExit = false;

    settings = {
      theme = "dracula";
    };
  };
}
