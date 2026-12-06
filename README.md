# Clue Protocol: Contracts

Smart contracts for the **Clue Protocol** (Crypto Identification Secure Protocol, CISP): an identity layer for digital finance anchored on an EVM Layer 2.

The repository holds three layers: the deployable **ClueCode** provider NFT with vault custody and code status, the deployable **ClueEntities** contract for organisations, roles, signers and sentinels, and the registry building blocks assembled into **ClueRegistry**.

> Reference implementation. **Not audited.** Do not deploy to mainnet before an independent audit.

## Status

| Component | Location | Status |
| --- | --- | --- |
| **ClueCode** | `src/code/ClueCode.sol` | Implemented, deployable ERC-721 + treasury (custody and code status) |
| `IClueCode` | `src/code/IClueCode.sol` | NFT interface and types |
| `ClueTreasury` | `src/code/ClueTreasury.sol` | Implemented, abstract (inherited by `ClueCode`) |
| `IClueTreasury` | `src/code/IClueTreasury.sol` | Vault/status interface and types |
| **ClueEntities** | `src/entities/ClueEntities.sol` | Implemented, deployable (orgs, roles, signers, sentinels) |
| `ClueOrganisation` | `src/entities/ClueOrganisation.sol` | Implemented, abstract (organisation and role module) |
| `IClueOrganisation` | `src/entities/IClueOrganisation.sol` | Organisation interface, enums and roles |
| `ClueSigners` | `src/zmodules/signers/ClueSigners.sol` | Implemented, abstract (organisation signer module) |
| `IClueSigners` | `src/zmodules/signers/IClueSigners.sol` | Signer interface, enum, events and errors |
| `ClueSentinel` | `src/entities/ClueSentinel.sol` | Implemented, abstract (validator and events-manager registry) |
| `IClueSentinel` | `src/entities/IClueSentinel.sol` | Sentinel interface, types and kinds |
| `IClueEntities` | `src/entities/IClueEntities.sol` | Combined participant interface |
| `ClueProvider` | `src/registry/ClueProvider.sol` | Implemented, abstract (configuration, links, counts) |
| `ClueChainNetwork` | `src/registry/ClueChainNetwork.sol` | Implemented, abstract (name-keyed network registry) |
| `ClueAccounts` | `src/registry/ClueAccounts.sol` | Implemented, abstract (account registration) |
| **ClueRegistry** | `src/registry/ClueRegistry.sol` | Implemented resolver + validated confirmed updates; anchor quorum still pending |

The registry building blocks are `abstract` and inherited by `ClueRegistry`. `ClueCode`, `ClueEntities` and `ClueRegistry` are the deployable contracts.

## Repository layout

See [DIRECTORY.md](DIRECTORY.md) for the repository layout.

## Requirements

- Node.js 18+ and npm
- GNU Make
- Go 1.25+ for the integration tests
- Optional: [`abigen`](https://geth.ethereum.org/docs/tools/abigen) from go-ethereum, to generate Go bindings
- A JSON-RPC endpoint for the Go tests (`tests/.env` defaults to `http://127.0.0.1:8545`)

## Build

```sh
make init              # npm install, create out/ directories
make compile-code      # compile src/code (+ export ABI/bin)
make compile-entities  # compile src/entities (+ export ABI/bin)
make compile-registry  # compile src/registry (+ export ABI/bin)
make bindings          # generate Go bindings for code, entities and registry
make test              # smoke-test bindings (no RPC needed)
```

| Target | What it does |
| --- | --- |
| `make help` | Default target; lists the documented targets |
| `make init` | Installs npm dependencies and creates `out/abi` and `out/bin` |
| `make compile` | Compiles `src/code`, `src/entities`, `src/anchor` and `src/registry` |
| `make compile-code` | Compiles only `src/code` (+ exports ABI/bin) |
| `make compile-entities` | Compiles only `src/entities` (+ exports ABI/bin) |
| `make compile-anchor` | Compiles only `src/anchor` (+ exports ABI/bin) |
| `make compile-registry` | Compiles only `src/registry` (+ exports ABI/bin) |
| `make abi` / `make abi-<group>` | Re-exports ABI/bin from existing artifacts (`code`, `entities`, `anchor`, `registry`) |
| `make bindings` / `make go` | Alias covering `bindings-code`, `bindings-entities` and `bindings-registry` |
| `make bindings-code` | Generates `out/go/code/ClueCode.go` |
| `make bindings-entities` | Generates `out/go/entities/ClueEntities.go` |
| `make bindings-registry` | Generates `out/go/registry/ClueRegistry.go` |
| `make test` / `make test-code` | Smoke-tests the generated code + entities bindings |
| `make test-live` | Runs the full Go code suite (requires RPC + deployment) |
| `make clean` | Removes generated build artifacts |
| `make clean-abi` / `clean-bin` / `clean-bindings` | Removes `out/abi`, `out/bin`, or `out/go` |
| `make clean-all` | `clean` plus `node_modules` |
| `make refresh` | Runs `go mod tidy` and regenerates directory docs with `drag` |

Per-group builds use temporary Hardhat configs derived from `hardhat.config.ts`; cache, artifacts and typechain output live in `.hardhat-home/`. `make compile` does **not** run `abigen`; use `make bindings`. Set `EVM_VERSION` (default `paris`) to match the target L2, e.g. `EVM_VERSION=cancun make compile-code`.

> `src/anchor` is still incomplete (missing imports and old API calls), so `make compile` fails at the anchor step until those sources are fixed. `make compile-code`, `make compile-entities` and `make compile-registry` work independently.

## Testing

There are no Hardhat/TypeScript tests. `make test` (alias for `make test-code`) is a smoke test: it regenerates the ClueCode and ClueEntities ABI/bin and Go bindings, then runs `go test ./tests/... -run '^$'` to verify the bindings compile. No RPC node is needed.

The full suite is Go integration tests in `tests/`:

```sh
make test-live      # or: go test ./tests/...
```

`TestDeploy` needs a funded key and `DEPLOY_RPC_URL` in `tests/.env`; it skips when the variable is unset. The operational tests read the deployment JSON written by `TestDeploy`, so run `TestDeploy` first with `DEPLOY_OUT_FILE` set. `tests/.env` is gitignored and holds a local development key only — never commit a real private key.

## Go bindings

The generated packages live in `out/go/code` and `out/go/entities`. With the module path `github.com/clue-protocol/contract`:

```go
import "github.com/clue-protocol/contract/out/go/code"
import "github.com/clue-protocol/contract/out/go/entities"

c, err := code.NewClueCode(address, client) // client: *ethclient.Client
grade, err := c.GradeOf(nil, big.NewInt(27))
canon, err := c.Canonical(nil, big.NewInt(2)) // "02"

e, err := entities.NewClueEntities(entitiesAddress, client)
org, err := e.OrganisationOf(nil, big.NewInt(1))
```

Regenerate after a contract change with `make bindings`.

## Architecture

### ClueCode

ERC-721 ownership of a **Provider Code** — the numeric prefix of a Clue ID (for example `27` in `27-1234567890`). Grade is derived from digit length and the canonical form is the zero-padded decimal string shared by Solidity, Go and TypeScript.

| Grade | Digits | Range | Supply |
| --- | --- | --- | --- |
| S | 2 | 01–99 | 99 |
| A | 3 | 100–999 | 900 |
| B | 5 | 10000–99999 | 90,000 |

Total supply is **90,999**. Zero, four-digit codes and anything above `99999` are invalid.

Beyond standard ERC-721, ClueCode exposes:

- `gradeOf`, `isValidCode`, `canonical`, `isMinted`, `totalMinted`, `MAX_SUPPLY`
- `mint`, `mintBatch`, `mintWithMetadata` (`MINTER_ROLE`)
- `setMetadata`, `setMetadataBatch`, `clearMetadata`, `setBaseURI`, `freezeCode`, `freezeMetadata` (`METADATA_ROLE`; per-code writes require a minted code)
- `metadata`, `metadataOf`, `hasMetadata`, `tokenURI`, `supportsInterface` (includes ERC-4906)
- `vaultCode`, `releaseVaultCode`, `setCodeStatus`, `grantConstrictRole`, `revokeConstrictRole`, `codeOrg`, `codeStatus`, `organisationVaultCodes`, `allVaultCodes` (from `ClueTreasury`)

Constructor: `ClueCode(IClueEntities entities, address admin, uint48 adminDelay, address minter, string initialURI)`. Metadata is stored per token; `tokenURI` uses `baseURI + canonical(code)` for codes without stored metadata, otherwise an on-chain base64 JSON document. `METADATA_ROLE` is granted to the admin at deployment.

`ClueCode` inherits `ClueTreasury`, so it holds vaulted Provider Codes itself. Vaulting uses standard ERC-721 approval; the owner approves `ClueCode`, then calls `vaultCode(code, orgId)`. Vault and release authority is read from `ClueEntities`.

See [`src/code/README.md`](src/code/README.md) for the token and treasury model.

### ClueEntities

`ClueEntities` is the deployable participant contract. It aggregates the abstract `ClueOrganisation` module (organisation records and roles), the `ClueSigners` module (append-only Ed25519 signer sets inherited by `ClueOrganisation`) and the abstract `ClueSentinel` module (global registry of Validators and Blockchain Events Managers). Custody lives in `ClueCode`, which queries this contract for vault and release roles.

- `createOrganisation` creates an `Active` organisation and gives the creator the admin, controller and updater roles.
- `ORG_ADMIN_ROLE` manages signers and roles; `ORG_CONTROLLER_ROLE` releases vaulted codes; `ORG_UPDATER_ROLE` vaults codes. The last org admin cannot be revoked, and `ORG_ADMIN_ROLE` cannot be delegated or locked.
- `OrgStatus` is `None`, `Active` or `Archived`. Archived organisations reject new signers, role grants and sentinel-link requests, but still allow revocation, breach marking and code release.
- `updateOrganisation` lets an org admin refresh the profile of an active organisation.
- `registerSentinel` is open; the caller becomes the sentinel's account and authorizer. Each sentinel stores a non-zero, globally unique `signer` and a `kind` (`1` Validator, `2` Events Manager, `3` Both). The `kind` is fixed at registration and cannot be changed. `updateSentinel`, `setSentinelSigner`, `setSentinelActive` and `transferSentinelAccount` are account-only, and `resolveSentinel` is contract-authorizer only.
- Sentinels link to codes through a two-step handshake: an organisation admin calls `requestSentinelLink(code, orgId, sentinel, kind, message)` and the sentinel's account calls `acceptSentinelLink(code)`. `unlinkSentinel` removes a link, and the contract authorizer can call `clearCodeSentinelLinks(code)` when a code moves organisations. Sentinels can enumerate their links with `linkedCodesOf`/`myLinkedCodes`. The requested link kind must be covered by the sentinel's immutable `kind` and is fixed once accepted; unlink and request again to change it.
- `ClueCode.vaultCode` requires the organisation to be `Active` and the caller to hold `ORG_UPDATER_ROLE`.
- `ClueCode.releaseVaultCode` requires `ORG_CONTROLLER_ROLE` and returns the code to `msg.sender`.
- `ClueCode.setCodeStatus` is the only external code-status setter and remains gated by `ClueConstrict` using `type(IClueRegistry).interfaceId`.

Constructor: `ClueEntities(address admin, uint48 adminDelay)`. See [`src/entities/README.md`](src/entities/README.md).

### Registry building blocks

- **`ClueAccounts`** — append-only account leaf registration used by resolution.
- **`ClueProvider`** — per-code provider configuration and links. A vaulted code is configured once as `Static` (`configureStaticCode`) or `Route` (`configureRouteCode`); Route codes are limited to Grades S and A and carry an address-space partition. `linkStaticToRoute`/`unlinkStaticFromRoute` connect a Static to its Route, allocate the Route's link id from `nextLinkId` (starting at 1), and keep one Static per network per Route. It reads grades and vault state from `ClueCode` and role state from `ClueEntities`.
- **`ClueChainNetwork`** — lean, name-keyed registry of supported networks; `networkOf(name)` returns the stored network.
- **`SerialMapper`** — maps an SMT position to its nine-digit serial. `ClueRegistry.serialOfPosition` exposes it and updates reject positions outside `[1, 888,888,889]`.
- **`ClueRegistry`** — concrete resolver with ERC-165 support, so it can be granted the `ClueCode` constrict role. It inherits `ClueAccounts`, `ClueChainNetwork`, `ClueProvider` and `ClueConstrict`. Confirmed records arrive through `update`/`updateBatch`, gated by the `IClueAnchor` constrict role. An update:
  - requires the code to be vaulted and its organisation to be active;
  - requires a configured provider whose type matches the record;
  - requires an active, non-breached organisation signer;
  - enforces `Success`, non-zero root and `prevRoot`/`prevVersion` continuity;
  - activates a `Stateless` code on its first confirmed root;
  - takes `Account { accountHash, leaf, position }` for each account and rejects any account whose carried `leaf` is not `keccak256(abi.encodePacked(position, accountHash))`, whose position is out of range, that is already registered, or that repeats within the batch;
  - rejects duplicate codes in a batch;
  - retains the last 10 versions per code.

  See [`src/registry/README.md`](src/registry/README.md) for the full account, provider, network, update and serial model.

  Anchor quorum and validator-signature collection are still being assembled.

The legacy `src/anchor` modules are incomplete and not part of the current build.

## Deployment

The deployable contracts are, in order:

1. **ClueEntities** with `(admin, adminDelay)`.
2. **ClueCode** with `(entitiesAddress, admin, adminDelay, minter, initialURI)`.
3. **ClueRegistry** with `(clueCodeAddress, clueEntitiesAddress)`.

After deployment the registry must be wired before confirmed updates can land:

- `clueCode.grantConstrictRole(type(IClueRegistry).interfaceId, registry)` so the registry can activate codes.
- `registry.grantConstrictRole(type(IClueAnchor).interfaceId, anchor)` once the anchor contract exists.

```sh
ADMIN=0x… MINTER=0x… ADMIN_DELAY=86400 INITIAL_URI=https://… \
  npx hardhat run scripts/deploy.ts --network <network>
```

`scripts/deploy.ts` currently deploys ClueEntities and ClueCode; registry deployment and wiring are still manual.

Genesis minting is available once ClueCode is deployed:

```sh
CLUECODE=0x… BATCH=250 DISTRIBUTOR=0x… RENOUNCE_MINTER=1 \
  npx hardhat run scripts/genesis.ts --network <network>
```

`genesis.ts` mints all 90,999 codes, verifies `totalMinted()` and a few canonical forms, and optionally renounces `MINTER_ROLE`. Benchmark `BATCH` against the target L2's block gas limit. The admin lock-down (delayed default-admin renounce) remains a separate multisig step. Define networks and keys locally; never commit private keys.

## Design principles

- **Ownership is an on-chain asset.** A Provider Code is a token, not a permission granted by the Foundation.
- **Separate deployables.** `ClueCode` holds the NFT, treasury custody and code status; `ClueEntities` holds org records, roles, signers and the sentinel registry; `ClueRegistry` assembles provider configuration and sentinels.
- **Metadata is configurable but lockable.** Roles can set per-code metadata, then freeze a single code or all metadata permanently.
- **No silent key transfer.** Owning a code gives no signing authority; Profile Server and validator keys are registered in the registry modules.
- **One canonical form.** Every code has exactly one decimal representation shared by Solidity, Go and TypeScript.
- **No proxies.** Contracts are intended to be immutable once deployed.

## Known gaps

- The anchor quorum, validator-signature collection and EIP-712 approval flow are still being assembled; `update`/`updateBatch` exist and validate confirmed records, but nothing produces them yet.
- `src/anchor` still references removed APIs and is incomplete.
- No TypeScript/Hardhat tests are checked in; the Go suite needs a running node.
- The compact on-chain JSON metadata has no final image/SVG strategy yet.
- The full audit scope remains open.

## License

MIT. See [LICENSE](LICENSE).
