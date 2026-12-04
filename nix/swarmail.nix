# swarmail: mail between coding-agent sessions (MCP server + CLI).
{
  lib,
  stdenvNoCC,
  fetchFromGitHub,
  bun,
}:
stdenvNoCC.mkDerivation {
  pname = "swarmail";
  version = "0.11.0-unstable-2026-12-03";

  src = fetchFromGitHub {
    owner = "bompus";
    repo = "swarmail";
    rev = "eace5ef451e2e628fc4e25919dfb7cb3ec158311";
    hash = "sha256-RW4hHgm0Z5G1Y1k5IhWzo8sQ7itF6KIyeS5A7kO+pIc=";
  };

  nativeBuildInputs = [bun];

  buildPhase = ''
    runHook preBuild
    export HOME="$TMPDIR"
    mkdir -p "$out/bin"
    bun scripts/build.ts --out "$out/bin/swarmail"
    runHook postBuild
  '';

  # `bun build --compile` appends the program to a copy of the bun binary;
  # stripping or patching the ELF would cut that payload off.
  dontStrip = true;
  dontPatchELF = true;

  meta = {
    description = "Mail, roster and file reservations for coding agents";
    homepage = "https://github.com/bompus/swarmail";
    license = lib.licenses.mit;
    mainProgram = "swarmail";
    platforms = lib.platforms.linux;
  };
}
