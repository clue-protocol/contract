<p align="center">
  <img src="assets/logo.png" alt="Clue Protocol logo" width="220">
</p>

# Clue Protocol: Contracts

Smart contracts for the **Clue Protocol** (Crypto Identification Secure Protocol, CISP): an identity layer for digital finance anchored on an EVM Layer 2.

The redesign is built outward from four contracts: the deployable **ClueCode** provider NFT, the deployable **ClueTreasury** control plane (organisation ids, NFT vault, code status and executor registry), one deployable **ClueOrganisation** per organisation (record, roles, signers and upload commitments), and the executor-only **ClueRegistry**. The legacy **ClueEntities** and registry building blocks remain in the tree and are being replaced.

> Reference implementation. **Not audited.** Do not deploy to mainnet before an independent audit.

## Status

| Component | Location | Status |
| --- | --- | --- |
| **ClueCode** | `src/code/ClueCode.sol` | Implemented, deployable ERC-721 (ownership, grade and metadata) |
| `IClueCode` | `src/code/IClueCode.sol` | NFT interface and types |
| **ClueTreasury** | `src/treasury/ClueTreasury.sol` | Implemented, deployable control plane (org ids, vault, code status, executor registry) |
| `IClueTreasury` | `src/treasury/IClueTreasury.sol` | Treasury interface (registry, vault, status, executors) |
| `IClueTreasuryMinter` | `src/treasury/IClueTreasuryMinter.sol` | Minimal minting interface bound by `ClueCode` |
| **ClueEntities** | `src/entities/ClueEntities.sol` | Legacy deployable (orgs, roles, signers, sentinels); being replaced |
| **ClueOrganisation** | `src/organisation/ClueOrganisation.sol` | Implemented, deployable per-organisation (id-less record, roles, signers, uploads, sentinel URI) |
| `IClueOrganisation` | `src/organisation/IClueOrganisation.sol` | Organisation interface, enums and role constants |
| `ClueSigners` | `src/zmodules/signers/ClueSigners.sol` | Implemented, abstract (organisation signer module) |
| `IClueSigners` | `src/zmodules/signers/IClueSigners.sol` | Signer interface, enum, events and errors |
| `ClueSentinel` | `src/entities/ClueSentinel.sol` | Implemented, abstract (validator and events-manager registry) |
| `IClueSentinel` | `src/entities/IClueSentinel.sol` | Sentinel interface, types and kinds |
| `IClueEntities` | `src/entities/IClueEntities.sol` | Combined participant interface |
| `ClueProvider` | `src/registry/ClueProvider.sol` | Implemented, abstract (configuration, links, counts) |
| `ClueChainNetwork` | `src/registry/ClueChainNetwork.sol` | Implemented, abstract (name-keyed network registry) |
| `ClueAccounts` | `src/registry/ClueAccounts.sol` | Implemented, abstract (account registration) |
| **ClueRegistry** | `src/registry/ClueRegistry.sol` | Implemented executor-stored update store (current + bounded version history) |

The current deployable set is `ClueCode`, `ClueTreasury` and one `ClueOrganisation` per organisation; `ClueRegistry` holds the confirmed update store. `ClueEntities` and the legacy registry building blocks are being replaced.

## Repository layout

See [DIRECTORY.md](DIRECTORY.md) for the repository layout.

## Requirements

- Node.js 18+ and npm
- GNU Make
- Go 1.25+ for the test suite
- `solc` >= 0.8.20 for the SMT verifier tests
- Optional: [`abigen`](https://geth.ethereum.org/docs/tools/abigen) from go-ethereum, to generate Go bindings

## Build

```sh
make init              # npm install, create out/ directories
make compile-code      # compile src/code (+ export ABI/bin)
make compile-organisation # compile src/organisation (+ export ABI/bin)
make compile-treasury  # compile src/treasury (+ export ABI/bin)
make compile-entities  # compile src/entities (legacy)
make compile-registry  # compile src/registry (+ export ABI/bin)
make bindings          # generate Go bindings
make test              # run the SMT verifier suite (no RPC needed)
```

| Target | What it does |
| --- | --- |
| `make help` | Default target; lists the documented targets |
| `make init` | Installs npm dependencies and creates `out/abi` and `out/bin` |
| `make compile` | Compiles `src/code`, `src/organisation`, `src/treasury`, `src/entities`, `src/anchor` and `src/registry` |
| `make compile-code` | Compiles only `src/code` (+ exports ABI/bin) |
| `make compile-organisation` | Compiles only `src/organisation` (+ exports ABI/bin) |
| `make compile-treasury` | Compiles only `src/treasury` (+ exports ABI/bin) |
| `make compile-entities` | Compiles only `src/entities` (+ exports ABI/bin) |
| `make compile-anchor` | Compiles only `src/anchor` (+ exports ABI/bin) |
| `make compile-registry` | Compiles only `src/registry` (+ exports ABI/bin) |
| `make abi` / `make abi-<group>` | Re-exports ABI/bin from existing artifacts (`code`, `organisation`, `treasury`, `entities`, `anchor`, `registry`) |
| `make bindings` / `make go` | Alias covering the per-group bindings targets |
| `make bindings-code` | Generates `out/go/code/ClueCode.go` |
| `make bindings-organisation` | Generates `out/go/organisation/ClueOrganisation.go` |
| `make bindings-treasury` | Generates `out/go/treasury/ClueTreasury.go` |
| `make bindings-entities` | Generates `out/go/entities/ClueEntities.go` |
| `make bindings-registry` | Generates `out/go/registry/ClueRegistry.go` |
| `make test` / `make test-smt` | Runs the SMT verifier parity suite (needs `solc`, no RPC) |
| `make test-compile` | Compiles the Go test suite without running it |
| `make clean` | Removes generated build artifacts |
| `make clean-abi` / `clean-bin` / `clean-bindings` | Removes `out/abi`, `out/bin`, or `out/go` |
| `make clean-all` | `clean` plus `node_modules` |
| `make refresh` | Runs `go mod tidy` and regenerates directory docs with `drag` |

Per-group builds use temporary Hardhat configs derived from `hardhat.config.ts`; cache, artifacts and typechain output live in `.hardhat-home/`. `make compile` does **not** run `abigen`; use `make bindings`. Set `EVM_VERSION` (default `paris`) to match the target L2, e.g. `EVM_VERSION=cancun make compile-code`.

> `src/anchor` is still incomplete (missing imports and old API calls), so `make compile` fails at the anchor step until those sources are fixed. `make compile-code`, `make compile-entities` and `make compile-registry` work independently.

## Testing

There are no Hardhat/TypeScript tests. The Go suite in `tests/` is the SMT verifier parity suite: it compiles `tests/contracts/SMTVerifierHarness.sol` with `solc` and compares `src/zlibs/SMTVerifier.sol` against the Go reference in `tests/smt`, using a simulated backend. No RPC node or deployment record is needed.

```sh
make test           # runs the SMT suite (alias for make test-smt)
make test-compile   # compiles the suite without running it
```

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
- `mint`, `mintBatch` (constrict `"Treasury"` role)
- `setCodesMeta`, `setBaseURI`, `freezeCode`, `freezeMetadata` (owner only; per-code writes require a minted code)
- `metadataOf`, `hasMetadata`, `tokenURI`, `supportsInterface` (includes ERC-4906)
- `grantConstrictRole`, `revokeConstrictRole`, `lockConstrict` (owner only)

Constructor: `ClueCode(address initialOwner, string initialURI)`. `Metadata` is stored on-chain as a struct and returned raw by `metadataOf`; `setCodesMeta(uint32[] codes, Metadata[] meta)` is the only metadata writer and batch-sets one record per code. `tokenURI` is a traditional URI: `baseURI + canonical(code)`.

ClueCode owns only the NFT, grade, canonical form and metadata. Custody, organisation registration, code status, the executor registry and the vault live in `ClueTreasury`.

See [`src/code/README.md`](src/code/README.md) for the token model.

### ClueTreasury

`ClueTreasury` is the control plane and the sole authority for organisation ids. It is the address granted the `ClueCode` constrict type `"Treasury"`, so it is the only contract that can mint Provider Codes. That binding uses the minimal `IClueTreasuryMinter` id, so the wider treasury surface can evolve without redeploying `ClueCode`. The treasury uses OpenZeppelin `AccessControlEnumerable`, not `Ownable`.

- Roles: `DEFAULT_ADMIN_ROLE` manages `DELEGATOR_ROLE` and `REGISTRY_ROLE` and adds approved networks; `DELEGATOR_ROLE` grants/revokes `MINTER_ROLE` and `EXECUTOR_MANAGER_ROLE`; `MINTER_ROLE` mints; `EXECUTOR_MANAGER_ROLE` approves and revokes executors; `REGISTRY_ROLE` activates a registered code on its first confirmed record. Role membership is enumerable, and the last `DEFAULT_ADMIN_ROLE` cannot be removed.
- The inherited `ClueConstants` base publishes the grade limits: serial allocation of `500M` (S), `300M` (A), `150M` (B), and a maximum of `40` (S) or `15` (A) linked Static codes per Route. The route link cap is enforced at registration and linking; a Grade B Route may link none. Batch registration, linking and unlinking accept at most `MAX_BATCH_SIZE` (50) codes per call.
- The same base holds the approved-network registry: the internal `addNetwork(Network)` keys by the full blockchain name and stores its short name; `ClueTreasury.addNetwork(blockchain, shortName)` is the `DEFAULT_ADMIN_ROLE`-guarded external wrapper, `approvedNetwork(blockchain)` validates a name, and `networkOf(blockchain)` returns the record. Adds are create-only and both strings must be non-empty. Registration and linking reject a network that is not in the registry.
- `organisationId(address)` returns the id assigned to an organisation (`0` when unregistered); `organisationAddress(uint64)` is the reverse lookup; `organisationCount()` is the number registered. Ids start at `1`.
- `vaultCodeAndRegister(code, organisation)` pulls the caller's owned Provider Code into treasury custody and registers the organisation on first use. The caller must own `code` and hold `ORG_CONTROLLER_ROLE` on an organisation that supports `IClueOrganisation` via ERC-165. The code becomes `Vault`. Organisation status is not consulted here; the organisation contract gates its own active-only entry points.
- `registerStaticCode(code, checksum, network)` / `registerRouteCode(code, routeChecksum, staticCodes, staticNetworks, staticChecksums)` register already-vaulted, same-organisation `Vault` codes and move them to `Stateless` (the caller must be a registered organisation). The human-readable details are kept by the organisation; the treasury stores each checksum, the approved network name and the current block number via `codeData(code)`. A network that is not in the approved registry reverts `NetworkNotApproved`; a Route stores an empty network and each linked Static stores its own. `registerRouteCode` registers the Route and every linked Static in one transaction; linked codes stay independent Statics, must use distinct networks, and the count is capped by the Route's grade.
- `registerStaticCodes(codes, networks, checksums)` is the batch form of `registerStaticCode`: one transaction registers many vaulted Statics, all sharing the registration block, and emits a single `StaticCodesRegistered`. The batch holds at most 50 codes and rejects duplicates (`DuplicateCodeInBatch`).
- `linkStaticCodes(routeCode, staticCodes)` links already-registered codes: the Route and every Static must belong to the same organisation and be `Stateless`. A Static may be linked to one Route only, no two Statics on one Route may share a network, and the Route grade cap still applies. Linking emits one `StaticCodesLinked` and does not change any status. `routeStaticCount(routeCode)` returns the link count and `staticRoute(staticCode)` the Route a Static serves (`0` when unlinked).
- `unlinkStaticCodes(routeCode, staticCodes)` detaches linked Statics so they can serve another Route. The Route must be `Stateless` or `Archived` and every Static `Stateless` and currently linked; an `Active` Route's links are immutable. Unlinking emits one `StaticCodesUnlinked` and does not change any status.
- `withdrawCode(code)` lets a controller withdraw a `Vault` code back to itself. Registered (`Stateless` or later) codes cannot be withdrawn.
- `codeStatus(code)` is `Open`, `Vault`, `Stateless`, `Active` or `Archived`. Vaulting moves `Open -> Vault`, registration moves `Vault -> Stateless`, the registry's first confirmed record moves `Stateless -> Active` (`activateCode`, `REGISTRY_ROLE`), and only the owning organisation can move `Stateless | Active -> Archived` (`archiveCode`). Linking and unlinking do not change status. Archiving never cascades: archiving a Route leaves its linked Statics and their links untouched, though an Archived Route's links can be detached with `unlinkStaticCodes`. `Archived` is terminal and `Open` is reachable only through vault/withdraw.
- Executors live in a mapping keyed by ECDSA address: `approveExecutor(Executor)`, `revokeExecutor(address)`, `executorOf`, `executorByKey`, `isExecutor`, `executorCount` and `executorAt`. The struct carries a non-empty `name`, `account` and `ed25519Key`; the key is published for off-chain verification.
- `mint` / `mintBatch` are `MINTER_ROLE` passthroughs to `ClueCode`; users normally receive codes from a minter, then approve and vault them.

The treasury accepts an NFT only through the in-progress vault transfer; direct `onERC721Received` calls revert.

### ClueOrganisation

One deployed `ClueOrganisation` represents exactly one organisation. It has no organisation id of its own: the id lives in `ClueTreasury`.

- `organisation()` returns the record (`name`, `status`, `website`, `emailHash`, `verificationFlag`); the status starts `Active`.
- Roles are OpenZeppelin `AccessControlEnumerable`: `ORG_ADMIN_ROLE` (`DEFAULT_ADMIN_ROLE`), `ORG_CONTROLLER_ROLE`, `ORG_UPDATER_ROLE` and `ORG_ARCHIVE_CONTROLLER_ROLE`, all granted to the initial owner.
- `updateOrganisation`, `archiveOrganisation` and `setOrganisationVerificationFlag` are `ORG_ADMIN_ROLE`; grants require an active organisation while revokes/renounces also work when archived. `unarchiveOrganisation` is `ORG_ARCHIVE_CONTROLLER_ROLE` only: there is no admin path from `Archived` back to `Active`. The last admin and the last archive controller cannot be removed.
- `setSentinelRegistryURI(uri)` (`ORG_ADMIN_ROLE`, active only) stores the off-chain rules endpoint read by the Clue Authenticator. Independent systems authenticate with their ECDSA crypto address and are not registered on-chain; an empty URI denies them. Organisation signatures use the Ed25519 signer keys.
- Off-chain uploads are committed per code and explicit version: `setHashedUpload(code, version, hash)` (`ORG_UPDATER_ROLE`, active only) is append-only and sequential per code, starting at version `1`, with `hashedUploadOf` and `verifyUpload` for reads.
- Ed25519 signers come from `ClueSigners`: `addSigner`/`markSignerBreached` are admin-only; `signersOf`, `signerCount`, `signerAt` and `signersPage` are controller-only; and signers are append-only.

See [`src/organisation/README.md`](src/organisation/README.md) for the full model.

### ClueEntities

`ClueEntities` is the deployable participant contract. It aggregates the abstract `ClueOrganisation` module (organisation records and roles), the `ClueSigners` module (append-only Ed25519 signer sets inherited by `ClueOrganisation`) and the abstract `ClueSentinel` module (global registry of Validators and Blockchain Events Managers). Custody lives in `ClueCode`, which queries this contract for vault and release roles.

- `createOrganisation` creates an `Active` organisation and gives the creator the admin, controller and updater roles.
- `ORG_ADMIN_ROLE` manages signers and roles; `ORG_CONTROLLER_ROLE` releases vaulted codes; `ORG_UPDATER_ROLE` vaults codes. The last org admin cannot be revoked, and `ORG_ADMIN_ROLE` cannot be delegated or locked.
- `OrgStatus` is `None`, `Active` or `Archived`. Archived organisations reject new signers, role grants and sentinel-link requests, but still allow revocation, breach marking and code release.
- `updateOrganisation` lets an org admin refresh the profile of an active organisation.
- `registerSentinel` is open; the caller becomes the sentinel's account and authorizer. Each sentinel stores a non-zero, globally unique `signer` and a `kind` (`1` Validator, `2` Events Manager, `3` Both). The `kind` is fixed at registration and cannot be changed. `updateSentinel`, `setSentinelSigner`, `setSentinelActive` and `transferSentinelAccount` are account-only, and `resolveSentinel` is contract-authorizer only.
- Sentinels link to codes through a two-step handshake: an organisation admin calls `requestSentinelLink(code, orgId, sentinel, kind, message)` and the sentinel's account calls `acceptSentinelLink(code)`. `unlinkSentinel` removes a link, and the contract authorizer can call `clearCodeSentinelLinks(code)` when a code moves organisations. Sentinels can enumerate their links with `linkedCodesOf`/`myLinkedCodes`. The requested link kind must be covered by the sentinel's immutable `kind` and is fixed once accepted; unlink and request again to change it.
- `ClueCode.vaultCode` requires the organisation to be `Active` and the caller to hold `ORG_UPDATER_ROLE`.
- `ClueTreasury.withdrawCode` requires `ORG_CONTROLLER_ROLE` and returns the code to `msg.sender`.
- `ClueTreasury.activateCode` (`REGISTRY_ROLE`) and `archiveCode` (owning organisation) are the only code-status setters after registration.

Constructor: `ClueEntities(address admin, uint48 adminDelay)`. See [`src/entities/README.md`](src/entities/README.md).

### Registry update store

- **`ClueRegistry`** — deployable store of confirmed Provider Code updates. It keeps the current confirmed `ChainRegistry` per code and a bounded version history (`CHAIN_RECORD_WINDOW = 10`). Confirmed records arrive through `updateStatic(StaticUpdate calldata)` / `updateRoute(RouteUpdate calldata)`; an update:
  - requires the code to be vaulted (`treasury.codeOrg(code) != 0`);
  - rejects a code whose treasury status is `Archived` (terminal) or not yet registered (`Vault`); organisation archive status is not consulted, because the organisation contract gates its own entry points;
  - requires the entry point to match the treasury-registered type (`treasury.codeType(code)`): `Static` for `updateStatic`, `Route` for `updateRoute`;
  - requires the organisation signer to be `Active`;
  - enforces `Success`, non-zero root and `prevRoot`/`prevVersion` continuity;
  - stores `blockNumber` and `timeStamp` from the block itself;
  - archives the previous record and prunes records outside the retention window.
  - `updateRoute` also applies the same confirmation to the Static codes linked to the confirmed Route (through `treasury.routeStaticCodes`); each linked static continues its own version chain from the confirmed Route root, and archived linked Statics are skipped.

  See [`src/registry/README.md`](src/registry/README.md) for the full type, storage and update model.

  The write path is temporarily `onlyOwner` while the executor-authorisation decision is open; the write surface is `updateStatic(StaticUpdate calldata)` / `updateRoute(RouteUpdate calldata)`. The first confirmed record activates the code (`Stateless -> Active`); the account-leaf resolver and upload commitment binding are still pending.

## Deployment

The deployable contracts are, in order:

1. **ClueCode** with `(initialOwner, initialURI)`.
2. **ClueTreasury** with `(initialAdmin, clueCodeAddress)`. The initial admin receives `DEFAULT_ADMIN_ROLE`, `DELEGATOR_ROLE`, `MINTER_ROLE` and `EXECUTOR_MANAGER_ROLE`.
3. **ClueRegistry** with `(initialOwner, treasuryAddress)`. The registry reads vault state from the treasury and organisation state through it.
4. **ClueOrganisation** with `(initialOwner, treasury, name, website, emailHash, signer)`, one per organisation. The immutable treasury reference is used by the provider registration wrappers.

After deployment:

- `clueCode.grantConstrictRole("Treasury", treasury)` so the treasury can mint.
- Deploy `ClueRegistry(initialOwner, treasury)` so confirmed provider-code updates have a store to write to.
- `treasury.grantRole(treasury.REGISTRY_ROLE(), registry)` so the registry can activate a code on its first confirmed record.
- A user calls their `ClueOrganisation` to register vaulted codes: `organisation.registerStaticCode(details)` (a `Static` struct), `organisation.registerStaticCodes(statics)` for a batch, `organisation.registerRouteCode(details, statics)` (a `Route` struct without a network plus the `Static[]` it serves, which must use distinct networks), `organisation.linkStaticCodes(routeCode, staticCodes)` to attach already-registered Statics to an already-registered Route, or `organisation.unlinkStaticCodes(routeCode, staticCodes)` to detach them again before the Route is `Active` or after it is `Archived`, holding `ORG_CONTROLLER_ROLE`. Registration entry points require every code to be `Vault` according to `treasury.codeStatus` (`CodeAlreadyRegistered` / `CodeNotVaulted` otherwise); linking requires the Route and Statics to be `Stateless`. The organisation forwards to the treasury, which registers a Route and all its Statics in one transaction or links/unlinks already-registered codes. A user can also call `treasury.vaultCodeAndRegister(code, organisation)` directly, after approving the treasury for the code.

Because `ClueCode` registers `type(IClueTreasuryMinter).interfaceId`, only a change to the mint functions requires redeploying `ClueCode` and re-granting the treasury; the wider `IClueTreasury` surface can change independently.

Legacy wiring for `ClueEntities` is still described below for the code that remains in the tree; the new `ClueRegistry` wiring is covered under [Registry update store](#registry-update-store).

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
- **Separate deployables.** `ClueCode` holds only the NFT, grade and metadata; `ClueTreasury` holds organisation ids, NFT custody, code status and approved executors; one `ClueOrganisation` per organisation holds its record, roles, signers and uploads; `ClueRegistry` holds the executor-stored confirmed updates.
- **Metadata is configurable but lockable.** Roles can set per-code metadata, then freeze a single code or all metadata permanently.
- **No silent key transfer.** Owning a code gives no signing authority; Profile Server and validator keys are registered in the registry modules.
- **One canonical form.** Every code has exactly one decimal representation shared by Solidity, Go and TypeScript.
- **No proxies.** Contracts are intended to be immutable once deployed.

## Known gaps

- The anchor quorum, validator-signature collection and EIP-712 approval flow are still being assembled; `updateStatic`/`updateRoute` exist and validate confirmed records, but nothing produces them yet.
- The executor write gate (`treasury.isExecutor`) is not finalised; the write surface is `updateStatic` / `updateRoute`, temporarily `onlyOwner`. The first confirmed record now activates the code via `treasury.activateCode` (`REGISTRY_ROLE`).
- The account-leaf resolver and the upload commitment binding are still open.
- `src/anchor` still references removed APIs and is incomplete.
- No TypeScript/Hardhat tests are checked in; the Go suite needs a running node.
- The compact on-chain JSON metadata has no final image/SVG strategy yet.
- The full audit scope remains open.

## License

MIT. See [LICENSE](LICENSE).
