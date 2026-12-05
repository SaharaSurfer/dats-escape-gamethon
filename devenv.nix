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

  processes = lib.mkIf (!config.devenv.isTesting) {
    swarmail = lib.mkIf swarmail.isLocal {
      exec = "${lib.getExe swarmail.package} serve";
    };

    # Both run prebuilt binaries, so a restart is instant and a failed build
    # never stops a live bot; see deploy and promotion in ZONES.md.
    # Kickoff: confirm the game server URLs (these are past events').
    bot-test.exec = ''
      exec bin/bot-test -server test \
        -base https://games-test.datsteam.dev -addr :8081
    '';
    bot-final.exec = ''
      exec bin/bot-final -server final \
        -base https://games.datsteam.dev -addr :8082
    '';

    # Set VITE_BOT_HOST in devenv.local.nix to the bot machine's Tailscale
    # name; without it, browsers look for the bots on the viewer's host.
    viewer.exec = ''
      cd viewer
      bun install
      exec bun run dev
    '';
  };

  # Read at runtime so it never lands in the Nix store.
  enterShell = ''
    if [ -r "$SWARMAIL_TOKEN_FILE" ]; then
      export SWARMAIL_TOKEN="$(<"$SWARMAIL_TOKEN_FILE")"
    fi
  '';

  git-hooks.hooks = let
    # Written by tools; hand edits are overwritten on the next run.
    untouched = [
      "\\.gen\\.(go|ts)$"
      "\\.lock$"
    ];
  in {
    gofmt.enable = true;
    golangci-lint.enable = true;
    alejandra.enable = true;
    prettier = {
      enable = true;
      excludes = untouched;
    };

    trim-trailing-whitespace = {
      enable = true;
      excludes = untouched;
    };
    end-of-file-fixer = {
      enable = true;
      excludes = untouched;
    };
    check-merge-conflicts.enable = true;
    check-added-large-files.enable = true;

    viewer-typecheck = {
      enable = true;
      name = "viewer typecheck";
      entry = lib.getExe (pkgs.writeShellApplication {
        name = "viewer-typecheck";
        runtimeInputs = [config.languages.javascript.bun.package];
        text = ''
          cd viewer
          bun install --frozen-lockfile
          bun run check
        '';
      });
      files = "^viewer/";
      pass_filenames = false;
    };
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
