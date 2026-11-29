{ config, pkgs, ... }:
let
  homeDirectory = config.home.homeDirectory;
  globalStorage = "${homeDirectory}/.npm-global";

  npm.packages.minReleaseDays = 7;
in
{
  home.packages = with pkgs; [
    prisma_7
    prisma-engines_7
  ];

  programs.npm = {
    enable = true;
    package = pkgs.nodejs_24;
    settings = {
      save-exact = true;
      min-release-age = npm.packages.minReleaseDays;
      prefix = globalStorage;
      fund = false;
    };
  };

  home.sessionPath = [
    "${globalStorage}/bin"
  ];

  home.sessionVariables = {
    PRISMA_QUERY_ENGINE_LIBRARY = "${pkgs.prisma-engines}/lib/libquery_engine.node";
    PRISMA_QUERY_ENGINE_BINARY = "${pkgs.prisma-engines}/bin/query-engine";
    PRISMA_SCHEMA_ENGINE_BINARY = "${pkgs.prisma-engines}/bin/schema-engine";
  };
}
