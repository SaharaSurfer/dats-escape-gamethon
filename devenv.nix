{
  pkgs,
  lib,
  config,
  ...
}: let
  swarmail = rec {
    package = pkgs.callPackage ./nix/swarmail.nix {};

    # Run the server here only when this machine is its own hub.
    url = config.env.SWARMAIL_URL;
    isLocal = lib.hasPrefix "http://127.0.0.1:" url;
  };

  devenvMcp = {
    command = "devenv";
    args = ["mcp"];
  };
in {
  env = {
    # Per-person override in devenv.local.nix, e.g.:
    #   { env.SWARMAIL_URL = "http://hub.tailnet-name.ts.net:18765/mcp/"; }
    SWARMAIL_URL = lib.mkDefault "http://127.0.0.1:18765/mcp/";
    SWARMAIL_TOKEN_FILE = "${config.devenv.root}/.swarmail-token";
  };

  packages = with pkgs; [gh jq poppler-utils swarmail.package];

  languages.go.enable = true;
  languages.javascript = {
    enable = true;
    lsp.enable = true;
    bun.enable = true;
  };

  # `devenv up` starts the hub.
  processes.swarmail = lib.mkIf swarmail.isLocal {
    exec = "${lib.getExe swarmail.package} serve";
  };

  # Read at runtime so it never lands in the Nix store.
  enterShell = ''
    if [ -r "$SWARMAIL_TOKEN_FILE" ]; then
      export SWARMAIL_TOKEN="$(<"$SWARMAIL_TOKEN_FILE")"
    fi
  '';

  git-hooks.hooks = {
    gofmt.enable = true;
    golangci-lint.enable = true;
  };

  # Claude Code
  files.".mcp.json".json = {
    mcpServers = {
      swarmail = {
        type = "http";
        inherit (swarmail) url;
        headers.Authorization = "Bearer \${SWARMAIL_TOKEN}";
      };
      devenv = {
        type = "stdio";
        inherit (devenvMcp) command args;
      };
    };
  };

  # Codex
  files.".codex/config.toml".toml = {
    mcp_servers = {
      swarmail = {
        inherit (swarmail) url;
        bearer_token_env_var = "SWARMAIL_TOKEN";
      };
      devenv = {
        inherit (devenvMcp) command args;
      };
    };
  };

  # OpenCode
  files.".opencode/opencode.json".json = {
    "$schema" = "https://opencode.ai/config.json";
    mcp.servers = {
      swarmail = {
        type = "remote";
        inherit (swarmail) url;
        oauth = false;
        headers.Authorization = "Bearer {env:SWARMAIL_TOKEN}";
      };
      devenv = {
        type = "local";
        command = [devenvMcp.command] ++ devenvMcp.args;
      };
    };
  };
}
