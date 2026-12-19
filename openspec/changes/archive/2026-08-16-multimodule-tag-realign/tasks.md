# Tasks — multimodule-tag-realign

- [x] Pick the next `<version>` (plain `v0.1.NN`, > current max 0.1.24). → **v0.1.25**.
- [x] Bump `grpc/go/go.mod`'s `github.com/kubedge/kubesim_base/config` require to `<version>`; `go mod tidy` in `grpc/go`. → done via `bin/release.sh` (commit `56d8e25`); `grpc/go` requires `config v0.1.25`.
- [x] Build/vet/test each consumed module (`config`, `connected`, `grpc/go`) green. → all green (grpc/go verified against `config@v0.1.25`).
- [x] Tag every consumed sub-module path together: `config/<version>`, `connected/<version>`, `grpc/go/<version>` (and `health/<version>` only if it is ever consumed). → tagged `config/v0.1.25`, `connected/v0.1.25`, `grpc/go/v0.1.25` (plus `arpscan/`, `health/`, and root `v0.1.25` for consistency with the existing scheme).
- [x] Push tags. Verify `go list -m github.com/kubedge/kubesim_base/config@<version>` resolves. → pushed; `go list -m config@v0.1.25` / `connected@v0.1.25` resolve.
- [ ] Hand off: consumers realign all three requires to `<version>` (their own realign change). → **downstream**: `kubedge-sim-*` / `kubesim_*` `go get …@v0.1.25 && go mod tidy` (needs go ≥ 1.26). Not this repo.

## Note

The procedure is now codified in `bin/release.sh` (dependency-ordered, chicken/egg-safe:
`config` is tagged+pushed before `grpc/go` runs `go get config@vNEW`). Re-run it for the
next `v0.1.NN`.
