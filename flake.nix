{
  description = "HTMX protocol vocabulary for Go servers: the vocabulary, the embedded runtime and the test kit";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-parts = {
      url = "github:hercules-ci/flake-parts";
      inputs.nixpkgs-lib.follows = "nixpkgs";
    };
    treefmt-nix = {
      url = "github:numtide/treefmt-nix";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs =
    inputs@{
      self,
      flake-parts,
      treefmt-nix,
      ...
    }:
    flake-parts.lib.mkFlake { inherit inputs; } {
      # Inline systems: nixpkgs 26.11 dropped x86_64-darwin, which github:nix-systems/default still lists.
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];

      imports = [
        treefmt-nix.flakeModule
      ];

      perSystem =
        {
          config,
          lib,
          pkgs,
          ...
        }:
        let
          # One exact Go toolchain for everything this flake runs (the
          # hermetic builds, the apps, the devShell), the same version CI
          # pins: a green local run and a green CI run then mean the same
          # compiler and the same stdlib. The go.mod files deliberately stay
          # on the minor form (`go 1.27`) so consumers' module graphs are not
          # forced onto a patch release; the exactness lives here and in CI.
          # nixpkgs' go_1_27 IS this version at the locked nixpkgs rev. The
          # check turns a lock bump that would silently move it into an
          # explicit error, so this pin and the CI pin can only move together.
          toolchainVersion = "1.27.4";
          goPkg =
            let
              candidate = pkgs.go_1_27;
            in
            if candidate.version != toolchainVersion then
              throw "go-htmx flake: nixpkgs go_1_27 is ${candidate.version}, but this flake and the CI workflow pin Go ${toolchainVersion}; move both pins together"
            else
              candidate;
          buildGoModule = pkgs.buildGoModule.override { go = goPkg; };
          version = self.rev or self.dirtyRev or "dev";

          # Both hashes are refreshed by `buildflow -s nix-hash-fix --fix`,
          # never pasted by hand. Keep them as SRI string literals with
          # distinct values: the step only recognizes SRI hash attributes and
          # pairs each nix mismatch with its attribute through the hash nix
          # reports as `specified`.
          #
          # Root dependencies come from the module proxy (proxyVendor below),
          # so vendorHash moves only when go.mod/go.sum change or when the
          # toolchain changes the format of its vendor metadata.
          vendorHash = "sha256-/nzJYBkb1WO7ahlyAqMv4yXpzGaqCC691mqTdqE3OZY=";
          # htmxtest reaches the root module through a directory replace, and
          # `go mod vendor` copies every package directory it needs from a
          # replaced module wholesale (all files except _test.go, go.mod and
          # go.sum), so htmxtestVendorHash also moves on any edit to the root
          # module's non-test sources once htmxtest imports it (plus requires
          # and toolchain changes). The attribute is named after the module
          # directory on purpose: buildflow's nix-hash-fix maps
          # `<module>VendorHash` to that module's go.sum when it looks for
          # stale hashes.
          htmxtestVendorHash = "sha256-UwIZoIzcvNZSY98u/0+hzzIwe2+gc17/TAjL0pRNkDQ=";

          maintainer = {
            name = "Lars Artmann";
            github = "LarsArtmann";
          };

          # One hermetic buildGoModule derivation per Go module, the Nix twin
          # of CI's per-module GOWORK=off legs. All three run in module mode
          # (GOWORK=off) with go.work left out of the source: inside the
          # workspace, go.work would resolve the sibling modules and paper
          # over a broken replace directive or a missing require, while a
          # consumer of the published module gets neither.
          hermeticCheck = buildGoModule {
            pname = "go-htmx";
            inherit version vendorHash;
            src = lib.fileset.toSource {
              root = ./.;
              # Every tracked file, minus go.work whenever it is part of the
              # source (see the module-mode note above).
              fileset = lib.fileset.difference (lib.fileset.gitTracked ./.) (
                lib.fileset.unions (lib.optional (builtins.pathExists ./go.work) ./go.work)
              );
            };
            subPackages = [ "." ];
            proxyVendor = true;
            doCheck = true;
            env.GOWORK = "off";

            meta = {
              description = "HTMX protocol vocabulary for Go servers";
              homepage = "https://github.com/larsartmann/go-htmx";
              license = lib.licenses.mit;
              maintainers = [ maintainer ];
              mainProgram = "go-htmx";
              platforms = lib.platforms.all;
            };
          };

          # static module: stdlib-only, nothing to vendor.
          hermeticCheckStatic = buildGoModule {
            pname = "go-htmx-static";
            inherit version;
            src = lib.fileset.toSource {
              root = ./static;
              fileset = lib.fileset.gitTracked ./static;
            };
            vendorHash = null;
            subPackages = [ "." ];
            doCheck = true;
            env.GOWORK = "off";

            meta = {
              description = "Embedded HTMX runtime and extension bundles (sha256-pinned upstream releases)";
              homepage = "https://github.com/larsartmann/go-htmx";
              license = lib.licenses.mit;
              maintainers = [ maintainer ];
              mainProgram = "go-htmx-static";
              platforms = lib.platforms.all;
            };
          };

          # htmxtest module: modRoot points into the repo source so the
          # directory replace (go-htmx => ..) resolves inside the sandbox.
          # The src fileset is deliberately MINIMAL (htmxtest/, static/, the
          # root *.go files and go.mod). Once htmxtest imports the root
          # package, `go mod vendor` copies that package directory (the repo
          # root) wholesale, so anything else from the repo root that went in
          # here would move htmxtestVendorHash on every edit; and flake.nix
          # itself would put the hash constant inside its own fixed-output
          # input, a hash that can never converge.
          hermeticCheckHtmxtest = buildGoModule {
            pname = "go-htmx-htmxtest";
            inherit version;
            vendorHash = htmxtestVendorHash;
            src = lib.fileset.toSource {
              root = ./.;
              fileset = lib.fileset.unions [
                (lib.fileset.gitTracked ./htmxtest)
                (lib.fileset.gitTracked ./static)
                ./go.mod
                (lib.fileset.fileFilter (file: lib.hasSuffix ".go" file.name) ./.)
              ];
            };
            modRoot = "htmxtest";
            subPackages = [ "." ];
            doCheck = true;
            env.GOWORK = "off";

            meta = {
              description = "Test kit for HTMX handlers built on go-htmx";
              homepage = "https://github.com/larsartmann/go-htmx";
              license = lib.licenses.mit;
              maintainers = [ maintainer ];
              mainProgram = "go-htmx-htmxtest";
              platforms = lib.platforms.all;
            };
          };

          mkApp =
            name: runtimeInputs: text:
            let
              script = pkgs.writeShellApplication {
                inherit name runtimeInputs text;
              };
            in
            {
              type = "app";
              program = lib.getExe script;
              meta.description = "go-htmx: ${name}";
            };

          # The lint pin, the same golangci-lint version the CI lint job
          # runs. It is go-run at that exact version instead of taken from
          # nixpkgs, whose golangci-lint moves between releases and caused
          # "green locally, red in CI" masters elsewhere. The first call
          # resolves and compiles it through the Go module cache (network
          # needed once, build cache afterwards).
          golangciLintVersion = "v2.14.0";
          golangciLint = pkgs.writeShellApplication {
            name = "golangci-lint";
            runtimeInputs = [ goPkg ];
            text = ''
              exec go run "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@${golangciLintVersion}" "$@"
            '';
          };

          # erraudit is NOT hermetically buildable (its dependency tree holds
          # private modules), so like the lint pin it is go-run at a pinned
          # version, which needs local GitHub credentials for its first run.
          errauditVersion = "v0.8.0";
          erraudit = pkgs.writeShellApplication {
            name = "erraudit";
            runtimeInputs = [ goPkg ];
            text = ''
              exec go run "github.com/larsartmann/erraudit/cmd/erraudit@${errauditVersion}" "$@"
            '';
          };

          # The Go modules of this workspace, in the order every loop uses.
          modules = ". ./static ./htmxtest";
        in
        {
          treefmt = {
            projectRootFile = "go.mod";
            # treefmt-nix's built-in flakeCheck would add an UNGUARDED
            # checks.treefmt without go on PATH; goimports shells out to
            # `go env` per file and the sandbox would try a toolchain
            # download (no network). checks.format below is the guarded
            # equivalent.
            flakeCheck = false;
            programs = {
              gofumpt.enable = true;
              goimports.enable = true;
              golines.enable = true;
              nixfmt.enable = true;
            };
          };

          checks = {
            # goimports shells out to `go env` per file; the `go` on its PATH
            # must satisfy the go.mod directive or the sandbox tries a
            # toolchain download (no network). The gotools wrapper only
            # APPENDS its build-time go, so a goPkg first on PATH wins.
            format = (config.treefmt.build.check self).overrideAttrs (old: {
              buildInputs = old.buildInputs ++ [ goPkg ];
            });
            build = hermeticCheck;
            buildStatic = hermeticCheckStatic;
            buildHtmxtest = hermeticCheckHtmxtest;
          };

          devShells.default = pkgs.mkShellNoCC {
            packages = [
              goPkg
              golangciLint
              erraudit
              pkgs.actionlint
              pkgs.go-licenses
              pkgs.gopls
              pkgs.govulncheck
              pkgs.codespell
            ];

            # The shell's own Go is the pinned one; never let the go command
            # swap in a different toolchain behind the pin.
            GOTOOLCHAIN = "local";

            shellHook = ''
              echo "go-htmx dev shell: $(go version)"
            '';
          };

          apps = {
            # The CI test matrix, runnable locally: every module alone in
            # module mode (build, vet, race tests, tidy check), then the whole
            # workspace, then the go work sync idempotency and the
            # replace-directive checks CI also enforces.
            test = mkApp "test" [ goPkg ] ''
              mods=(${modules})

              # 1. Module mode (GOWORK=off), one module at a time: build, vet,
              #    race tests and the tidy check. A consumer of a published
              #    module gets exactly this view, without the workspace.
              for mod in "''${mods[@]}"; do
                echo "== test: module mode $mod"
                (
                  cd "$mod" || exit 1
                  export GOWORK=off
                  go build ./... || exit 1
                  go vet ./... || exit 1
                  go test ./... -race -count=1 "$@" || exit 1
                  go mod tidy -diff || exit 1
                ) || exit 1
              done

              # 2. Workspace mode (go.work): all modules in one build.
              echo "== test: workspace"
              go build ./... ./static/... ./htmxtest/...
              go vet ./... ./static/... ./htmxtest/...
              go test ./... ./static/... ./htmxtest/... -race -count=1 "$@"

              # 3. `go work sync` must be a no-op. It rewrites the modules'
              #    go.mod/go.sum files, so it runs on a scratch copy of just
              #    those files and the result is diffed against the copy
              #    taken before: the checkout itself is never touched.
              echo "== test: go work sync idempotency"
              scratch="$(mktemp -d)"
              trap 'rm -rf -- "''${scratch:?}"' EXIT
              for mod in "''${mods[@]}"; do
                mkdir -p "$scratch/before/$mod" "$scratch/after/$mod"
                for name in go.mod go.sum; do
                  if [ -f "$mod/$name" ]; then
                    cp "$mod/$name" "$scratch/before/$mod/$name"
                    cp "$mod/$name" "$scratch/after/$mod/$name"
                  fi
                done
              done
              for name in go.work go.work.sum; do
                if [ -f "$name" ]; then
                  cp "$name" "$scratch/before/$name"
                  cp "$name" "$scratch/after/$name"
                fi
              done
              (cd "$scratch/after" && go work sync) || exit 1
              if ! diff -r "$scratch/before" "$scratch/after" > /dev/null; then
                diff -r "$scratch/before" "$scratch/after" || true
                echo "go work sync would change the files above; run it and commit the result" >&2
                exit 1
              fi

              # 4. Replace directives must be relative: an absolute path
              #    breaks every other checkout and every sandbox. And a
              #    require of a module of this repository must name a
              #    release version: a consumer ignores the replace
              #    directives and resolves it from the module proxy.
              #    Third-party requires may legitimately use pseudo-versions.
              echo "== test: replace directive audit"
              if grep -n 'replace.*=>/' go.mod static/go.mod htmxtest/go.mod; then
                echo "absolute path in a replace directive; use relative paths only" >&2
                exit 1
              fi
              if grep -nE 'larsartmann/go-htmx(/static|/htmxtest)? v(0[.]0[.]0([[:space:]]|$)|[0-9.]+-)' \
                go.mod static/go.mod htmxtest/go.mod; then
                echo "a require of a module of this repository names a placeholder or pseudo-version; name the release version" >&2
                exit 1
              fi
            '';

            # Formats the tree with the same formatters as checks.format
            # (gofumpt, goimports, golines, nixfmt); `nix fmt` runs the same
            # treefmt without the pinned go on PATH, hence the app.
            fmt = mkApp "fmt" [
              goPkg
              config.treefmt.build.wrapper
            ] ''treefmt "$@"'';

            # EXACT CI parity: the pinned golangci-lint (see golangciLint).
            # Per-module loop: the sibling modules are separate Go modules, so
            # one root-level `golangci-lint run ./static/...` typechecks
            # against the wrong module graph under GOWORK=off.
            lint-ci = mkApp "lint-ci" [ golangciLint ] ''
              for mod in ${modules}; do
                echo "== lint-ci: $mod"
                (cd "$mod" && GOWORK=off golangci-lint run ./... --timeout 5m) || exit 1
              done
            '';

            # erraudit takes ONE directory per run (it rejects package
            # patterns), hence one invocation per module. These are the CI
            # gate's flags.
            erraudit = mkApp "erraudit" [ erraudit ] ''
              for mod in ${modules}; do
                echo "== erraudit $mod"
                (cd "$mod" && erraudit . --type-aware --enforce-go-error-family --severity-threshold error) || exit 1
              done
            '';
          };
        };
    };
}
