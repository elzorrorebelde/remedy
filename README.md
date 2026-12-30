# Header management without headaches

`remedy` is an opinionated license header updater (see the "Approach" section below).
It allows to consistently insert and update license headers in source files or even change licenses completely!

## Quick start

By default, `remedy` looks for a configuration file named `remedy.json` in the directory in which it is invoked:

```json
{
  "headerFile": "./license-header.txt",
  "style": "SlashStar",
  "includes": ["**/*.go"],
  "excludes": ["vendor/**/*"],
  "owners": [
    {
      "identifier": "The original author",
      "emails": ["the-original-author@example.com"],
      "since": "0123abc"
    }
  ]
}
```

`license-header.txt` (note the absence of any copyright year in the configuration file):

```text
{{range .Owners}}Copyright {{.YearRange}} {{.Owner}}
{{end}}

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    https://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
```

### Run

All you have to do then is:

```shell
 go install github.com/elzorrorebelde/remedy/cmd/remedy@latest
 ${GOBIN:-`go env GOPATH`/bin}/remedy
```

As a result, source files will be changed and `.remedy-run` will be generated to keep track of `remedy` last execution.
This file must be versioned along with the source file changes.

### Run with custom configuration

Alternatively, the configuration file can be explicitly provided:

```shell
 go install github.com/elzorrorebelde/remedy/cmd/remedy@latest
 ${GOBIN:-`go env GOPATH`/bin}/remedy --configuration /path/to/configuration.json
```

### Run with custom execution tracker

The execution tracker file, which records the last processed configuration and
header so that subsequent runs only touch changed files, defaults to
`.remedy-run` at the repository root. Its file name can be changed with the
`--tracker` option:

```shell
 ${GOBIN:-`go env GOPATH`/bin}/remedy --tracker .remedy-custom-run
```

Only a file name is accepted: the tracker is always created at the repository
root, regardless of the directory `remedy` is invoked from. Names containing a
directory (e.g. `ci/remedy-run`) are rejected. When the option is omitted,
`.remedy-run` is used.

### Run with Nix

Flakes are supported on `x86_64-linux`, `aarch64-linux`, `x86_64-darwin` and
`aarch64-darwin`:

```shell
# run it straight from the flake
nix run github:elzorrorebelde/remedy

# or build it and install it into a profile
nix profile install github:elzorrorebelde/remedy
```

NixOS users can add the flake as an input and pick up the provided overlay so
that `pkgs.remedy` becomes available:

```nix
{
  inputs.remedy.url = "github:elzorrorebelde/remedy";

  outputs = { nixpkgs, remedy, ... }:
  let
    pkgs = import nixpkgs {
      system = "x86_64-linux";
      overlays = [ remedy.overlays.default ];
    };
  in
  {
    # e.g. environment.systemPackages = [ pkgs.remedy ];
  };
}
```

`nix develop` provides a shell with Go and `mockery`, and `nix fmt` formats the
Nix sources with `nixfmt`.

## Reference documentation

### Approach

`remedy` approach to copyright is well explained in [this stackoverflow answer](https://stackoverflow.com/a/2391555/277128),
read it first!

Now that you read this, here are two important points:

- Copyright years have to be updated when a significant change occurs.

There is, to the author knowledge, no automatic solution to distinguish a trivial change from a significant one.

Based on this premise, `remedy` will process all files matching the configuration and that have been changed since its last execution.
`remedy` will then compute the copyright year, file by file, from their available versioning information (typically by retrieving the relevant dates from Git commits).

Files that have been deleted from the working tree are skipped automatically. A missing execution tracker (`.remedy-run`) is handled gracefully: `remedy` simply treats it as a first run and triggers a full scan.

**It is up to the project maintainer to discard the generated changes if they are not relevant.**

- > The [first] date on the [copyright] notice establishes how far back the claim is made.

This claim could predate any commit associated to the file (imagine a file copied from project to project for years).

`remedy` will never overwrite the start date of the copyright year if it finds one, if and only if that date occurs earlier than the first commit date of the file.

### Configuration

`remedy` relies on the emerging [JSON Schema standard](https://json-schema.org/) to validate its configuration.
`remedy` schema is defined [here](https://raw.githubusercontent.com/elzorrorebelde/remedy/master/docs/schema.json).

In layman's terms, here are all the possible settings:

| Setting      | Type                    | Definition                                                                                                                                                                                                                                                                                                           |
|--------------|-------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `headerFile` | string                  | **[required]** Path to the parameterized license header. Parameters are referenced with the following syntax: {{.PARAMETER-NAME}}                                                                                                                                                                                    |
| `style`      | string                  | **[required]** Comment style to apply. Supported values (case-insensitive): `SlashStar`, `SlashSlash`, `Hash`, `DashDash`, `SemiColon`, `Rem`, `SlashStarStar`, `Xml`, `SingleQuote`. The complete list is defined in the [schema](https://raw.githubusercontent.com/elzorrorebelde/remedy/master/docs/schema.json). |
| `includes`   | array of strings        | **[required, min size=1]** File globs to include (`*` and `**` are supported)                                                                                                                                                                                                                                        |
| `excludes`   | array of strings        | File globs to exclude (`*` and `**` are supported)                                                                                                                                                                                                                                                                   |
| `owners`     | array of objects        | **[required, min size=1]** Who has owned the project and when, in order. Every owner has an `identifier` (printed in the header), the `emails` they commit with (used to attribute commits, never printed) and the `since` revision from which they own the project.                                                                                                                  |
| `data`       | array of objects        | Read-only: `remedy` fills it in from `owners` and the commit history. The header gets one entry per owner with commits in the file, and the ones without commits are omitted.                                                                                                                                          |

#### Header parameters

The template is rendered with `.Owners`, one entry per owner that has commits in the file with `.Owner` (the `identifier`),
`.YearStart`, `.YearEnd` and `.YearRange` (a single year when both bounds are the same):

```text
{{range .Owners}}Copyright {{.YearRange}} {{.Owner}}
{{end}}
```

An owner without commits in a file does not hold any copyright on it, so their line is omitted.

#### Reserved parameters

At the root of the template (outside the `.Owners` loop), these are the years of the whole file:

- `{{.YearRange}}` (formerly `{{.Year}}`) is automatically substituted with either:
  - a single year if both years in the range are the same
  - a year range with the earliest commit's year (or earlier) and latest commit's year
- `{{.StartYear}}` is substituted with the earliest commit's year (or earlier)
- `{{.EndYear}}` is substituted with the latest commit's year

As explained earlier, if a file specifies a start date in its header that is earlier than any commit's year, then that
date is preserved.

If you want to avoid copyright dates like `2019-2019`, then rely on `{{.YearRange}}` instead of `{{.StartYear}}-{{.EndYear}}`.
If you need something like `2018-present`, then use `{{.StartYear}}-present` instead.

## Alternatives

- [addlicense](https://github.com/google/addlicense) - written in Golang as well
