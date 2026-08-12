{
  pkgs,
  ...
}:

{
  packages = [
    pkgs.git
    pkgs.gnumake
    pkgs.go-mockery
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
