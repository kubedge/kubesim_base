# Tasks — test-coverage-uplift

- [x] `go test ./... -cover` per module; note 0% packages.
- [x] Test `config.Configdata` construction/round-trip.
- [x] Test `connected.Connecteddata` state handling.
- [x] Test the `grpc/go` client/server path against the protobuf messages (encode/decode).
- [x] Keep `go test ./... -race` green; record the coverage delta.

## Coverage delta (go test ./... -race -cover)

| package | before | after |
|---|---|---|
| config | 0.0% | 81.2% |
| connected | 0.0% | 75.0% |
| grpc/go (generated pb) | 0.0% | 12.1% |
| grpc/go/kubedge_client | 0.0% | 81.2% |
| grpc/go/kubedge_server | 0.0% | 86.8% |

Uncovered remainder is the `log.Fatalf` error paths and `Enable_log` file
logging to the hard-coded `/etc/kubedge/location_ue.txt`. health/, arpscan/
and root stay at 0% (internal-only, out of scope).
