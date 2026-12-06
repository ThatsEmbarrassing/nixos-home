{ ... }: {
  imports = [
    ./apps
    ./cli
    ./cosmic
    ./flatpak
    ./desktop

    ./packages.nix
    ./fonts.nix
    ./clipboard.nix
  ];
}
