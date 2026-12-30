{
  lib,
  buildGoModule,
  version ? "1.2",
  src,
}:

buildGoModule {
  pname = "remedy";
  inherit version src;

  subPackages = [ "cmd/remedy" ];

  # `hack/tools.go` pulls mockery into the module graph, hence the vendor tree
  # covers more than what `cmd/remedy` strictly needs.
  vendorHash = "sha256-5Xakc3ou2xJWQKzpgHkv5xTihRtU+9pFD+Afbjoeiks=";

  ldflags = [
    "-s"
    "-w"
  ];

  # `subPackages` only covers the CLI, so run the whole test suite explicitly:
  # `make test` == `go test -v ./...` and the tests live in internal/.
  checkPhase = ''
    runHook preCheck
    go test ./...
    runHook postCheck
  '';

  meta = {
    description = "Opinionated license header updater for source files";
    longDescription = ''
      remedy keeps license headers in source files up to date, honouring
      per-file copyright years derived from the repository history and
      multiple owners as authorship changes over time.
    '';
    homepage = "https://github.com/elzorrorebelde/remedy";
    changelog = "https://github.com/elzorrorebelde/remedy/releases/tag/${version}";
    license = lib.licenses.asl20;
    mainProgram = "remedy";
    platforms = lib.platforms.unix;
  };
}
