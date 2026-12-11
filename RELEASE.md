# IRISHub v5.1.0

Security dependency refresh on top of `v5.0.0`. Every validator must switch to
this binary at the agreed upgrade height.

## Dependencies

* Cosmos-SDK `v0.53.8` -> `v0.53.9`
* CometBFT `v0.38.23` -> `v0.38.27`
* gRPC `v1.75.0` -> `v1.83.2`, protobuf `v1.36.10` -> `v1.36.11`
* `golang.org/x/crypto` `v0.41.0` -> `v0.55.0`, Sonic `v1.15.4` -> `v1.15.5`
* Plus the transitive dependency upgrades those require.
* Minimum Go version raised to `1.25.0`; CI, Dockerfile and migration docs aligned.

## Fixes

* `types/chain_id.go`: correct the malformed `invalid chain-id` error message.
* `app/rpc/auth.go`: use `status.Error` instead of `status.Errorf` with a
  non-constant format string (caught by Go 1.25 vet).

## Notes

* The `v5.1.0` upgrade handler only runs registered module migrations; it declares
  no store changes and does not repeat the `v5.0.0` capability or LSM state rewrites.
* CosmWasm changes in Gaia do not apply because this project does not integrate CosmWasm.
* Migration guidance: `docs/migration/cosmos-sdk-v0.53.8.md` (v5.0.0 and v5.1.0 sections separated).

## Validation

* `go vet ./...`
* `make test-unit`
* `make build`

**Full Changelog**: https://github.com/irisnet/irishub/compare/v5.0.0...v5.1.0
