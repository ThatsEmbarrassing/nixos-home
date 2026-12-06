{ config, unstable, ... }:
let
  opencodeConfig = {
    "$schema" = "https://opencode.ai/config.json";
    model = "ollama/qwen3.8:b";
    theme = "everforest";

    providers = {
      "purpleschool-anthropic" = {
        name = "Purpleschool Anthropic Proxy";
        package = "@ai-sdk/anthropic";
        settings = {
          baseURL = "https://app.purpleschool.ru/api-v2/public/ai-proxy/anthropic/v1";
          apiKey = "{file:${config.sops.secrets.purpleschool_api_key.path}}";
        };

        models = {
          "claude-fable-5" = {
            name = "Claude Fable 5";
            modelID = "claude-fable-5";
          };
          "claude-fable-5-1" = {
            name = "Claude Fable 5.1";
            modelID = "claude-fable-5-1";
          };
          "claude-fable-5-2" = {
            name = "Claude Fable 5.2";
            modelID = "claude-fable-5-2";
          };
          "claude-haiku-4-5-20251001" = {
            name = "Claude Haiku 4.5";
            modelID = "claude-haiku-4-5-20251001";
          };
          "claude-haiku-5-5" = {
            name = "Claude Haiku 5.5";
            modelID = "claude-haiku-5-5";
          };
          "claude-opus-4-6" = {
            name = "Claude Opus 4.6";
            modelID = "claude-opus-4-6";
          };
          "claude-opus-4-7" = {
            name = "Claude Opus 4.7";
            modelID = "claude-opus-4-7";
          };
          "claude-opus-4-8" = {
            name = "Claude Opus 4.8";
            modelID = "claude-opus-4-8";
          };
          "claude-opus-5" = {
            name = "Claude Opus 5";
            modelID = "claude-opus-5";
          };
          "claude-opus-5-5" = {
            name = "Claude Opus 5.5";
            modelID = "claude-opus-5-5";
          };
          "claude-sonnet-4-6" = {
            name = "Claude Sonnet 4.6";
            modelID = "claude-sonnet-4-6";
          };
          "claude-sonnet-5" = {
            name = "Claude Sonnet 5";
            modelID = "claude-sonnet-5";
          };
          "claude-sonnet-5-5" = {
            name = "Claude Sonnet 5.5";
            modelID = "claude-sonnet-5-5";
          };
        };
      };

      "purpleschool-openai" = {
        name = "Purpleschool OpenAI Proxy";
        package = "@ai-sdk/openai";

        settings = {
          baseURL = "https://app.purpleschool.ru/api-v2/public/ai-proxy/openai/v1";
          apiKey = "{file:${config.sops.secrets.purpleschool_api_key.path}}";
        };

        models = {
          "gpt-5.6-luna" = {
            "name" = "GPT 5.6 Luna";
          };
          "gpt-5.6-sol" = {
            "name" = "GPT 5.6 Sol";
          };
          "gpt-5.6-terra" = {
            "name" = "GPT 5.6 Terra";
          };
          "gpt-6-astra" = {
            "name" = "GPT 6 Astra";
          };
          "gpt-6-luna" = {
            "name" = "GPT 6 Luna";
          };
          "gpt-6-sol" = {
            "name" = "GPT 6 Sol";
          };
          "gpt-6.1-sol" = {
            "name" = "GPT 6.1 Sol";
          };
          "gpt-6.1-terra" = {
            "name" = "GPT 6.1 Terra";
          };
          "gpt-6.2-astra" = {
            "name" = "GPT 6.2 Astra";
          };
          "gpt-6.2-sol" = {
            "name" = "GPT 6.2 Sol";
          };
          "qwen3.8-flash" = {
            "name" = "Qwen 3.8 Flash";
          };
          "qwen3.8-max" = {
            "name" = "Qwen 3.8 Max";
          };
        };
      };

      "purpleschool-openai-compatible" = {
        name = "PurpleSchool OpenAI-compatible Proxy";

        package = "@ai-sdk/openai-compatible";

        settings = {
          baseURL = "https://app.purpleschool.ru/api-v2/public/ai-proxy/openai/v1";
          apiKey = "{file:${config.sops.secrets.purpleschool_api_key.path}}";
        };

        models = {
          "deepseek-v4-pro" = {
            "name" = "DeepSeek V4 Pro";
          };
          "deepseek-v4.1-flash" = {
            "name" = "DeepSeek V4.1 Flash";
          };
          "gemini-3.8-flash" = {
            "name" = "Gemini 3.8 Flash";
          };
          "gemini-4-argon" = {
            "name" = "Gemini 4 Argon";
          };
        };
      };
    };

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

  sops.secrets = {
    purpleschool_api_key = {
      sopsFile = ../../../secrets/opencode.yaml;
      key = "purpleschool_api_key";
    };
  };

  xdg.configFile."opencode/opencode.json".text = builtins.toJSON opencodeConfig;
}
