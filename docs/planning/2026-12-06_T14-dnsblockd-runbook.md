# T14 runbook: go-htmx as a dependency of dnsblockd

**Created:** 2026-12-06 · Crush (a GLM-5.4 read-only scout) · backlog basis: plan task T14 in `docs/planning/2026-12-03_13-53_SUPERB-protocol-first-runtime-second-seams-third.md`. Nothing was built or evaluated for this file: every command is a proposal until the first build run proves it.

Read-only survey of /home/lars/projects/dnsblockd (HEAD 76741d2f; worktree dirty in internal/server, unrelated). Nothing was built or evaluated.
All paths below are relative to /home/lars/projects/dnsblockd unless absolute.

## 1. go.mod requires (go-datastar and sub-module), both `// indirect`

- go.mod:122 `github.com/larsartmann/go-datastar v0.6.2 // indirect`
- go.mod:123 `github.com/larsartmann/go-datastar/static v0.8.0 // indirect`
- go.mod:131 `github.com/larsartmann/templ-components/datastar v1.27.1 // indirect`
- No other larsartmann line mentions datastar (go.mod:15-39 direct block, :106-131 indirect block).

## 2. flake.nix input block and flake.lock entry

- flake.nix:163-166 `go-datastar = {` / `url = "github:LarsArtmann/go-datastar/v0.6.2";` / `flake = false;` / `};`
- flake.nix:167-170 `go-datastar-static = {` / `url = "github:LarsArtmann/go-datastar/static/v0.8.0";` / `flake = false;` / `};`
- Form is `github:Owner/repo/<tag>` (bare tag in the URL, no `type`, no `rev`), NOT the `git+ssh ... ?ref=refs/tags/..` form AGENTS.md:295 describes.
- Rationale comment flake.nix:156-162 ("go-datastar ships DIVERGENT trains ... postPatchExtra prunes the root tree's embedded static/ copy so auto-discovery cannot emit a second, conflicting replace").
- flake.lock:582-598 `"go-datastar": { "flake": false, "locked": { "rev": "76950ef5...", "owner": "LarsArtmann", "repo": "go-datastar", "type": "github" }, "original": { "owner": "LarsArtmann", "ref": "v0.6.2", "repo": "go-datastar", "type": "github" } }`
- flake.lock:599-615 `"go-datastar-static": { ... "locked": { "rev": "f909928e..." ... }, "original": { "owner": "LarsArtmann", "ref": "static/v0.8.0", "repo": "go-datastar", "type": "github" } }`
- flake.lock:884-885 root node input map: `"go-datastar": "go-datastar",` `"go-datastar-static": "go-datastar-static",` (written by nix, never by hand).

## 3. Every place go-datastar is named in flake.nix / nix/**/*.nix

No `nix/**/*.nix` file names go-datastar (grep over nix/ hits only vendor-hash.nix's hash blob, no names). In flake.nix:

- flake.nix:438-442 comment: "A new private dep is declared in exactly two places: the inputs above and this map (module path → input)."
- flake.nix:458 `"github.com/larsartmann/go-datastar" = inputs.go-datastar;` (deps map, starts :443 `deps = {`)
- flake.nix:459 `"github.com/larsartmann/go-datastar-static" = inputs.go-datastar-static;` (train key: copy basename = third path segment, see :460-462 and :466-469)
- flake.nix:586 `keep_only go-datastar-static static` (inside `postPatchExtra = ''` at :516; helper defined :517-558, asserts exactly one go.mod remains at :557)
- flake.nix:593 `rm -rf _local_deps/go-datastar/static` (prune the root tree's embedded copy; comment :588-592)
- flake.nix:630 `replace github.com/larsartmann/go-datastar/static => ./_local_deps/go-datastar-static` (heredoc appended to go.mod, :602-633)
- No per-repo version constant exists anywhere: the version lives ONLY in the input URL (flake.nix:164,168). No sub-module list exists besides the deps map + keep_only + replace lines.
- flake.nix:388 `vendorHash = import ./nix/vendor-hash.nix;`, flake.nix:410-411 `enableVendorHashCheck = false;` (local check replaces the module's)
- flake.nix:412 `proxyVendor = false;` flake.nix:346 `vendorHash = import ./nix/templ-vendor-hash.nix;` (templ generator, unrelated)
- nix/vendor-hash.nix:1 `"sha256-W4IQAMcQrxR+cniClNKQU0uxTUI3CVGtXD7605TYUxE="`
- Comments also at flake.nix:81, 139, 150, 441, 549.

## 4. `scripts/check-lockstep.sh`

- scripts/check-lockstep.sh:12-17 pin model: "each tag-pinned flake input pins ONE version train of ONE GitHub repo ... a bare vX.Y.Z pins the root train. A pin covers every go.mod require whose module path starts with github.com/larsartmann/<repo>/<train> ... LONGEST train wins".
- :55-69 `emit_pins`: jq over `flake.lock` nodes, `(.value.original.ref? // "")`, strips `refs/tags/`, keeps tags matching `(^|/)v[0-9]`, repo = last URL/`repo` segment lowercased, train = tag minus last segment.
- :88-94 `requires_of`: `grep -iE "^[[:space:]]*github\.com/larsartmann/[^ ]+ v[0-9]"` (direct AND indirect).
- :125-126 `PUBLIC_MODULES="github.com/larsartmann/go-business-rules` / `github.com/larsartmann/go-finding"` (mirrors publicDeps by hand, :121-124).
- :183-187 no covering pin → exit 1; :189-194 winning pin version != require version → exit 1.
- :206-223 pass 2: "every pin must have WON at least one require" → an unused tag-pinned input FAILS (`✗ lockstep: flake input '...' is tag-pinned ... but owns no go.mod require`), exempt only `TOOLCHAIN_INPUTS="templ-src"` (:132, :213-215).
- Consequence: go-htmx input(s) must be added in the same commit as the go.mod require lines, or the gate fails.
- Run by: nix/checks/default.nix:479-505 `check-lockstep = ... pkgs.runCommand "check-lockstep"` with src = `../../scripts/check-lockstep.sh ../../flake.lock ../../go.mod` (:480-488), runs `bash scripts/check-lockstep.sh` + `--selftest` (:502-503). Imported via flake.nix:357 `./nix/checks`.

## 5. `scripts/check-vendor-hash.sh --fix`

- :12-16 "verifies the hash the only honest way: by building. When the stored vendorHash is correct, `nix build .` is a cache hit and the check finishes in seconds. When it is stale, the FOD fails with `hash mismatch ... got: sha256-...` and --fix can extract that hash".
- :34 `HASH_FILE="nix/vendor-hash.nix"`; :42 `grep -oE 'got:[[:space:]]+sha256-[A-Za-z0-9+/=]+' ... | head -n1`
- :178 `if nix build . -L >"$LOG" 2>&1; then echo "✓ vendor-hash.nix is in sync (nix build green)"; exit 0; fi` :184 `classify_failure "$LOG" || exit $?`
- :72 `printf '"%s"\n' "$got" >"$HASH_FILE"`; :74 "Re-run this script to confirm the build is green."
- No timeout in the script; a correct hash = seconds, a stale one = one failed go-modules FOD build (full `go mod vendor` download; UNVERIFIED duration, AGENTS.md elsewhere quotes ~15 min for a whole `nix flake check -L` cycle, scripts/check-pregate-sweep.sh:5-6).

## 6. Nix checks (nix/checks/default.nix) and blast radius

vendor-hash :150, go-vet :178(approx), check-dups :226, check-brandid :266, check-config-option :327, spec-sync :361, check-io-reverse :394, check-buildflow-policy :445, check-lockstep :479, check-templ-pairing :512, check-embedded-literals :546, check-templ-version :584, check-retired-refs :621, check-io-inventory :658, check-io-surface :698, check-stale-series :738, check-devshell-hook :776, check-archive-tooling :807, check-depguard-coverage :844, check-gen-library-classes :881, check-docs-truth :917, check-pregate-sweep :984, check-grafana :1021, go-mod-drift :1054, check-openapi :1147, check-sdns-families :1168, check-go-directive :1188, nixos-module-eval :1255, nixos-module-options-gate :1351, lib-selftest :1396; Go checks via `mkGoCheck`: goTest/goTestRace/goTestRaceRepeat (:21-45); VM: nix/checks/vm.nix:11 `nixos-vm-test = pkgs.testers.runNixOSTest`, nix/checks/vm-gateway.nix:17 `checks.nixos-vm-test-gateway`, plus vm-gateway-capture.nix (imported :4-6).

- Affected by a new dependency: `vendor-hash` (:150, realizes `dnsblockd.goModules` :173), `check-lockstep` (:479), `go-mod-drift` (:1054; scripts/check-go-mod-drift.sh:49 demands `"<path> <version>/go.mod h1:"` in go.sum), every `mkGoCheck` (compile), possibly `check-depguard-coverage`/`check-gen-library-classes`/`check-docs-truth` if the code or docs change.
- `nix build .` alone: builds only `packages.default` and realizes the vendor FOD with the new hash, it does NOT run check-lockstep, go-mod-drift or the vendor-hash check. Minimum honest gate: `nix build .` + `nix build .#checks.<system>.check-lockstep .#checks.<system>.go-mod-drift .#checks.<system>.vendor-hash`.
- `nix flake check` builds ALL checks incl. the heavy `nixos-vm-test` and `nixos-vm-test-gateway` (QEMU VMs). AGENTS.md:786: "`nix flake check -L` ... NixOS module eval + VM test on all systems" and "is the only gate".

## 7. AGENTS.md rules and devShell resolution

- AGENTS.md:272-276 `### Updating vendorHash (after go.mod changes)` → `scripts/check-vendor-hash.sh --fix` then `scripts/check-vendor-hash.sh` "verify the drift guard passes before committing".
- AGENTS.md:279 "**Version-pin sweep (bump-time reminder, T224):** any dependency bump must sweep the LIVING docs for now-stale version claims"; :282 `grep -nE 'v[0-9]+\.[0-9]+\.[0-9]+' AGENTS.md README.md FEATURES.md`; :285 "Fix every hit that claims a CURRENT version ... dated incident records and CHANGELOG entries are historical by charter and stay untouched."; :287 "`nix/vendor-hash.nix` is the single source of truth".
- AGENTS.md:289-291 toolchain rule: directive ≤ wired nixpkgs Go; `GOTOOLCHAIN=local` everywhere (go-htmx's go.mod files say `go 1.27`, fine against go_1_27 1.27.3).
- AGENTS.md:293 `### Private GitHub dependencies (hermetic builds)`; :295 "In all cases the Nix build must never reach `proxy.golang.org` to fetch them ... Inputs are `git+ssh`, pinned to the matching `go.sum` version tag via `?ref=refs/tags/vX.Y.Z` (NOT `?ref=vX.Y.Z` ... NOT `?ref=master`) ... `flake = false`" (actual flake uses the `github:` form, see §2).
- AGENTS.md:297 "Sub-modules (`templ-components/{...}`, `go-datastar/static`, ...) are wired through the same input, one input per top-level repo, not per sub-module." (NOTE: contradicted by the go-datastar reality of two inputs, flake.nix:163-170; go-htmx tags are lockstep so the templ-components single-input shape is available too, see §8.)
- AGENTS.md:303-305 local SSH setup: (1) SSH key; (2) `git config --global url."ssh://git@github.com/".insteadOf "https://github.com/"`; (3) "Set `GOPRIVATE=github.com/larsartmann/*,github.com/LarsArtmann/*` and `GOPROXY=off` in the local shell".
- AGENTS.md:307 "Without steps 2–3, `go mod tidy` will try to hit `proxy.golang.org` for `larsartmann/*` modules and fail with 410/403. **The Nix build itself is hermetic**, SSH is only needed at `flake.lock` refresh time and during local dev. The CI runner needs SSH only for the `flake update` step (or for `--update-input` of a single private dep)."
- AGENTS.md:311 "**When bumping a sub-module version:** the nine top-level repos in `flake.nix` and the templ-components / go-datastar sub-modules in `go.mod` MUST move in lockstep ... Hash mismatches in `vendorHash.nix` after only bumping `go.mod` are almost always a sign that `flake.nix` lags behind." Same line: Dependabot must never carry lockstep modules (`.github/dependabot.yml` `ignore:` excludes `github.com/larsartmann/*`); `go-business-rules/v2` is the public-proxy exception with no flake pin.
- AGENTS.md:778 whole-tree `nix flake update` riders are forbidden ("a foreign whole-tree lock bump rides the same restore ritual").
- devShell env (nix/devshell/default.nix): :32 `GOEXPERIMENT = "jsonv2";` :33 `CGO_ENABLED = "0";` :34 `GOPRIVATE = "github.com/larsartmann/*,github.com/LarsArtmann/*";` :74 `GOWORK = "off";` :75 `GOTOOLCHAIN = "local";`. GOPROXY / GOFLAGS / GONOSUMDB are NOT set in the devshell (flake.nix:634-636: "GOPRIVATE is auto-injected for all matching private repos via autoGoPrivate + privateGlobPattern"; "All listed repos are currently public on the Go module proxy, but the SSH fetches are the hermetic source of truth"). No insteadOf in the repo; insteadOf lives in the user's global git config (present on this machine: `url.git@github.com:.insteadof https://github.com/`). nix/checks/default.nix:95 `GOFLAGS = "-mod=vendor";` applies only inside the Nix checks.
- Resolution of a PUBLIC larsartmann module: devShell → GOPRIVATE matches `github.com/larsartmann/*`, so go-htmx is fetched by DIRECT git (ssh via the user's insteadOf), never through the proxy, even though it is public. Nix build → through the prepared source IF it is in the `deps` map; otherwise `mkPreparedSource` validation fails ("modules without local replace") because the default privateDepPattern `github\.com/[Ll]ars[Aa]rtmann/` matches it unless it is listed in `publicDeps` (flake.nix:504-507, currently go-business-rules + go-finding), go-nix-helpers@e0c4b700 mkPreparedSource.nix:77-80, 300-361.

## 8. Minimal edit list for go-htmx v0.1.0 + static v0.1.0

Upstream facts (git ls-remote in /home/lars/projects/go-htmx): `v0.1.0`, `static/v0.1.0`, `htmxtest/v0.1.0` are annotated tags that ALL peel to commit cc7f3f48, true lockstep. Root go.mod at the tag: `module github.com/larsartmann/go-htmx`, `go 1.27`, `replace github.com/larsartmann/go-htmx/static => ./static`, requires go-error-family v0.12.0 (= dnsblockd's pin, go.mod:124) and ginkgo/gomega/x-mod/x-tools (test-side; only fetched if tests are vendored, `go mod vendor` vendors test deps of the main module's packages only, so UNVERIFIED whether they enter go.sum). Root tree also carries `htmxtest/go.mod` (a second nested module, replaces `=> ..` and `../static`).
Recommended shape = exact mirror of go-datastar (two inputs). Files touched: 4 (+ go.mod/go.sum, + flake.lock by nix):

1. flake.nix, after line 170 (`};` closing `go-datastar-static`) insert:

```
# go-htmx + its static/ sub-module (tags v0.1.0 and static/v0.1.0 peel to
# the same upstream commit, lockstep; the go-datastar shape is kept so a
# future divergent static train needs no rewiring).
go-htmx = {
  url = "github:LarsArtmann/go-htmx/v0.1.0";
  flake = false;
};
go-htmx-static = {
  url = "github:LarsArtmann/go-htmx/static/v0.1.0";
  flake = false;
};
```

2. flake.nix, after line 459 insert:

```
"github.com/larsartmann/go-htmx" = inputs.go-htmx;
"github.com/larsartmann/go-htmx-static" = inputs.go-htmx-static;
```

(NEVER key the second entry `github.com/larsartmann/go-htmx/static`: repoName collapses both onto `go-htmx` and mkPreparedSource throws "duplicate `deps` entries share a repo basename", mkPreparedSource.nix:130-159.)
3. flake.nix, after line 586 add `keep_only go-htmx-static static` and after line 593 add `rm -rf _local_deps/go-htmx/static` and `rm -rf _local_deps/go-htmx/htmxtest` (the htmxtest prune is REQUIRED here: it is a third nested go.mod that auto-discovery, `find _local_deps/ -mindepth 3 -name go.mod`, would otherwise turn into a replace for a module dnsblockd never requires; mkPreparedSource.nix:262).
4. flake.nix, after line 630 add `replace github.com/larsartmann/go-htmx/static => ./_local_deps/go-htmx-static`.
5. go.mod/go.sum: `go get github.com/larsartmann/go-htmx@v0.1.0 github.com/larsartmann/go-htmx/static@v0.1.0` inside `nix develop` (needs AGENTS.md:303-305 SSH/insteadOf; `go get` writes both go.sum `h1:` lines that go-mod-drift demands), then `go mod tidy`. If dnsblockd does not import `.../static` itself, tidy leaves it `// indirect`, still covered by lockstep (script :33-35). No replace goes into the committed go.mod.
6. `nix flake lock` (no arguments), adds only the two NEW inputs and leaves every existing node's rev untouched; justified by AGENTS.md:778 (no whole-tree `nix flake update`) and scripts/check-lockstep.sh:191-192 which uses the single-input form `nix flake update <name>` only for bumps. Needs the `github:` fetch (https tarball, no SSH).
7. `scripts/check-vendor-hash.sh --fix` then `scripts/check-vendor-hash.sh` (AGENTS.md:275-276; adopts the FOD `got:` hash into nix/vendor-hash.nix).
8. `nix build .` (package + vendor FOD) and `nix build .#checks.$(nix eval --raw --impure --expr 'builtins.currentSystem').check-lockstep` plus `...go-mod-drift` and `...vendor-hash` (§6).
9. Living-docs sweep `grep -nE 'v[0-9]+\.[0-9]+\.[0-9]+' AGENTS.md README.md FEATURES.md` (AGENTS.md:282).
UNVERIFIED: that the steps 1-4 build first time (nothing was evaluated/built); that ginkgo/gomega enter dnsblockd's go.sum; `nix flake lock` adding only new inputs is standard Nix behaviour but was not run.
Lighter alternative (templ-components shape): ONE input `go-htmx` at v0.1.0 + ONE deps entry, no keep_only/replace, auto-discovery emits `.../static => ./_local_deps/go-htmx/static` and a harmless no-op replace for htmxtest (mkPreparedSource.nix:62-64 "Extra replaces are harmless no-ops"), and the root pin covers `go-htmx/*` for lockstep (script :12-17; selftest fixture 1 is exactly this case). Two files instead of four. Rejected as the recommendation only because it diverges from the go-datastar mirror asked for; UNVERIFIED by build.
Third alternative (no input): add `"github.com/LarsArtmann/go-htmx"` to `publicDeps` (flake.nix:504-507) and `github.com/larsartmann/go-htmx` to `PUBLIC_MODULES` (scripts/check-lockstep.sh:125-126), the sandbox would then fetch go-htmx from proxy.golang.org, violating AGENTS.md:295. Not recommended.

## 9. Living-docs version sweep, files that mention dependency versions

- AGENTS.md:295 ("nine lockstep-released private repos (`github.com/larsartmann/{...}`)") and AGENTS.md:311 ("the nine top-level repos"), count/list go stale when go-htmx is added (already stale in practice: flake.nix has far more than nine).
- AGENTS.md:506 quotes a current pin inline ("go-branded-id (v0.7.0, one of the nine lockstep repos"), precedent for inline pins; add a go-htmx v0.1.0 sentence only where a CURRENT-version claim is made.
- README.md, FEATURES.md: in the mandated sweep (AGENTS.md:282); neither mentions go-datastar today (grep: 0 hits; the 4 datastar hits live under docs/review/libs/, historical reports).
- CHANGELOG.md / docs/review/libs/*.html / dated docs: historical, untouched (AGENTS.md:285).
- flake.nix comments :441 and :150 name the sub-module lists ("go-datastar/static", "templ-components/{errorpage,htmx,icons,utils}"), add `go-htmx/static` there for accuracy.
