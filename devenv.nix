{
  pkgs,
  inputs,
  ...
}:

{
  packages = [
    pkgs.git
    pkgs.gnumake
    pkgs.go-mockery
    # Packaged remedy, consumed from its own flake (see devenv.yaml).
    inputs.remedy.packages.${pkgs.stdenv.system}.default
  ];

  languages.go = {
    enable = true;
    enableHardeningWorkaround = true;
    lsp = {
      enable = true;
    };
    delve = {
      enable = true;
    };
  };

  enterShell = ''
    go version
    mockery version
  '';

  # https://devenv.sh/tests/
  enterTest = ''
    echo "Running tests"
    make test
  '';

  # https://devenv.sh/git-hooks/
  # git-hooks.hooks.shellcheck.enable = true;

  # See full reference at https://devenv.sh/reference/options/
}
