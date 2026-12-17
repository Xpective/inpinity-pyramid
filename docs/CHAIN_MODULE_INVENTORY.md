# Chain module inventory

- **Status:** read-only architecture inventory
- **Reviewed:** 2026-12-17
- **Branch:** `main`
- **Scope:** `chain/app`, `chain/x/chain`, `chain/x/pyramid`
- **Rule:** this document records the current wiring. It does not authorize deleting or migrating a module.

## 1. Canonical application location

The Cosmos SDK application lives under `chain/`. Its Go module is `github.com/xpective/inpinity-pyramid/chain`, with Cosmos SDK v0.55.2, CometBFT v0.40.1, IBC-Go v11.2.0 and Go directive 1.26.11.

The application entry points and module wiring are in:

- `chain/app/app.go`
- `chain/app/app_config.go`
- `chain/cmd/chaind/`

Both custom modules currently live under `chain/x/`.

## 2. `x/pyramid` — domain module

Current source layout:

- `chain/x/pyramid/keeper/`
- `chain/x/pyramid/merkle/`
- `chain/x/pyramid/geometry/`
- `chain/x/pyramid/module/`
- `chain/x/pyramid/types/`

The keeper currently stores five canonical state items through Collections:

| Item | Stored type | Purpose |
|---|---|---|
| `PiDigits` | `[]byte` | Canonical Pi fractional digits |
| `PhiDigits` | `[]byte` | Canonical Phi fractional digits |
| `GenesisSlotRoot` | `[]byte` | Genesis Merkle root |
| `CompleteRows` | `uint64` | Number of complete rows |
| `SlotCount` | `uint64` | Number of slots |

The Genesis keeper validates the complete input before its first write, rejects re-initialization, stores uncompressed canonical digit bytes, and reconstructs and revalidates the transport Genesis during export.

The module is registered through Depinject and the app configuration. It is included in BeginBlockers, EndBlockers and InitGenesis ordering. In the current configuration, `x/pyramid` appears before `x/chain` in each of those custom-module lists.

The `GenesisInfo` protobuf definition and generated query Go types are present. The keeper now implements the read-only query from canonical stored state, computes SHA-256 over the stored uncompressed digit bytes, and returns the stored genesis root. The module registers the gRPC query service and the generated REST gateway route. Unit tests cover the canonical metadata, the uninitialized-state error and response-byte isolation. End-to-end RPC/REST execution against a running application is still an outstanding verification gate.

## 3. `x/chain` — generic scaffold still wired into the app

Current source layout:

- `chain/x/chain/keeper/`
- `chain/x/chain/module/`
- `chain/x/chain/types/`

The keeper is a generic parameter keeper. Its state currently consists of a single Collections item:

- `Params collections.Item[types.Params]`

The module includes generic Params and Msg/Query plumbing, including query handler registration and service registration. Its keeper constructor accepts store service, codec, address codec and authority.

This module is not merely an abandoned directory: it is still actively wired into the application.

### Confirmed application references

In `chain/app/app_config.go`:

- the `x/chain/module` package is imported for module registration;
- `chainmoduletypes.ModuleName` is included in BeginBlockers;
- it is included in EndBlockers;
- it is included in InitGenesis;
- its module configuration is composed in `appConfig`.

In `chain/app/app.go`:

- `chain/x/chain/keeper` is imported;
- `App` exposes a `ChainKeeper` field;
- Depinject populates `app.ChainKeeper`.

Therefore deleting `chain/x/chain` now would break the current app wiring or require a coordinated migration. No files have been deleted or moved as part of this inventory.

## 4. Decision and migration gate

The target domain architecture remains Pyramid-first: `x/pyramid` is the project-specific protocol module. The generic `x/chain` scaffold is not the target domain model, but its current app integration must be removed deliberately.

Before removing `x/chain`, all of the following must be completed and reviewed:

1. Decide whether its generic Params functionality is intentionally discarded or whether any required parameter belongs in a specified module.
2. Remove its app-config registration and module ordering references in a coordinated change.
3. Remove its keeper injection and `App.ChainKeeper` exposure in a coordinated change.
4. Search the complete repository for remaining imports, type references, tests, CLI dependencies, genesis entries and generated protobuf references.
5. Verify the app's module version map and genesis behavior after the migration.
6. Run Go tests, vet and build from a clean checkout; verify Genesis export/import and local chain startup.
7. Review the resulting diff before deleting the old module files.

Until these gates pass, retain `chain/x/chain` unchanged.

## 5. CI placement

GitHub Actions discovers workflows under the repository-root `.github/workflows/` directory. Workflow YAML files stored under `chain/.github/workflows/` are nested inside the application directory and are not discovered as repository workflows from that location.

The active root Python workflow remains at `.github/workflows/ci.yml`. A separate root Go workflow has now been added at `.github/workflows/go-ci.yml`. Its first GitHub Actions result must be checked before declaring Go CI green.

## 6. Next implementation order

1. Confirm the first run of the root Go CI workflow and fix only failures demonstrated by that run.
2. Complete `GenesisInfo` query server registration, gRPC Gateway registration and tests.
3. Reconcile status/architecture documentation with the actual generated query files and current app wiring.
4. Only then prepare a separately reviewed `x/chain` migration proposal.

This inventory is descriptive, not a consensus or state-layout change.
