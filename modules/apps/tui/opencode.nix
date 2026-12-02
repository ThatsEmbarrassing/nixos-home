{ unstable, ... }:
let
  opencodeConfig = {
    "$schema" = "https://opencode.ai/config.json";
    model = "ollama/qwen3.8:b";
    theme = "everforest";

    # TODO: Add gateways. For example:
    # providers = {
    #   "provider-name" = {
    #     settings.apiKey = "{file:${config.sops.secrets.provider_api_key.path}}";
    #   };

    # TODO: Add agents. For example:
    # agents = {
    #   build = {
    #     model = "...";
    #
    #     permissions = [
    #     {
    #       action = "subagent";
    #       resource = "*";
    #       effect = "deny";
    #     }
    #     ];
    #   };
    # };

    experimental = {
      todo = true;
      subagent_depth = 1;
    };
  };
in
{
  home.packages = [
    unstable.opencode
  ];

  # TODO: Add sops secrets for gateways. For example:
  # sops.secrets = {
  #   provider_api_key = {
  #     sopsFile = ../../../secrets/opencode.yaml;
  #     key = "provider_key";
  #   };
  # };

  xdg.configFile."opencode/opencode.json".text = builtins.toJSON opencodeConfig;
}
