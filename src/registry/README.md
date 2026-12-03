# ClueRegistry

`ClueRegistry.sol` is the deployable on-chain registry for confirmed Provider Code anchors. It records:

- the current and recent confirmed chain records for each Provider Code;
- the append-only set of registered account leaves, with SMT proof validation;
- the Static/Route provider configuration and the links between them;
- the supported blockchain networks;
- the position-to-serial mapping for account slots.

Provider Code custody and code status live in [`../code/ClueCode.sol`](../code/ClueCode.sol). Organisation, role and signer state lives in [`../entities/ClueEntities.sol`](../entities/ClueEntities.sol). The registry reads both and never writes organisation state.

> Reference implementation, **not audited**.

## Files

| File | Purpose |
| --- | --- |
| `ClueRegistry.sol` | Deployable registry: chain records, update validation, retention, resolver and constrict admin |
| `IClueRegistry.sol` | Registry interface, `ChainRegistry`/`ChainRecord`/`ResolveResult`, errors and events |
| `ClueAccounts.sol` | Append-only leaf registry and SMT proof validation |
| `ClueProvider.sol` | Static/Route provider configuration, allocations and Route links |
| `ClueChainNetwork.sol` | Name-keyed registry of supported networks |
| `SerialMapper.sol` | Linear mapping between an SMT position and a nine-digit Clue serial |
| `../anchor/IClueAnchor.sol` | The constrict type the registry trusts to confirm updates |

## Assembly

```solidity
contract ClueRegistry is
    IClueRegistry,
    ClueAccounts,
    ClueChainNetwork,
    ClueProvider,
    ClueConstrict
```

```solidity
constructor(IClueCode clueCode_, IClueEntities clueEntities_)
```

- Stores `clueCode` and `clueEntities` as immutables (in `ClueProvider`).
- Registers `type(IClueAnchor).interfaceId` as a constrict type, named `"IClueAnchor"`.

`ClueAccounts` and `ClueChainNetwork` both inherit `ClueAuthorizer`. The diamond resolves to a **single** authorizer mapping and a single `Ownable` owner: any address allowed to register accounts can also register networks. The deployer is the initial owner and initial authorizer.

## Account model

An account leaf commits to both the account hash and its tree position:

```text
leaf = keccak256(abi.encodePacked(uint64 position, bytes32 accountHash))
```

That is 8 bytes of big-endian position followed by the 32-byte account hash. The same account hash at a different position is a different leaf. `accountHash` is computed off-chain.

The record is `leaf => Leaf { exists, leaf, position }` and is append-only: there is no removal path. Registration is restricted to an authorizer; every read is open.

| Function | Access | Purpose |
| --- | --- | --- |
| `computeLeafHash(position, accountHash)` | public pure | Derive the leaf hash |
| `isRegistered(leaf)`, `registeredLeaf(leaf)` | public view | Read the record |
| `areRegistered(leaves)` | public view | Record-only check; returns per-leaf results and `allRegistered` |
| `computeRoot(LeafProof)` | public pure | Hash a leaf and its siblings up to a root, without comparing it |
| `validateLeaf(root, LeafProof)`, `validateLeafProofs(root, proofs)` | public view | Registered + proof checked against `root` |
| `requireRegistered(leaf)` | public view | Revert unless the leaf is registered |
| `registerLeaf(leaf, position)` | authorizer | Register one leaf |
| `registerLeaves(LeafRegistration[])` | authorizer | Register leaves the authorizer already trusts; duplicates skipped |
| `registerAccounts(AccountLeaf[])` | authorizer | Derive and register leaves from `{accountHash, position}` |

`LeafProof` is `{accountHash, position, siblings[]}`. The default proof is at depth 64; sibling `i` is at level `i`, and bit `i` of `position` selects the side (`0` = node on the left). The default node hash is `keccak256(left || right)`. A proof is valid only when the account hash is non-zero, the leaf is registered, the depth is exactly 64, the position fits the depth, and the computed root equals the supplied non-zero root. `LeafCheck` reports the first failure: `None`, `Valid`, `EmptyLeaf`, `NotRegistered`, `InvalidDepth`, `InvalidPosition` or `RootMismatch`.

`AccountLeaf` is `{accountHash, position}` and is only used by the trusted `registerAccounts` path. The update path uses the stronger `Account` type below.

## Provider model

A vaulted code is configured **once**, as either `Static` or `Route` (never both). Configuration requires `ORG_CONTROLLER_ROLE` in the organisation that vaulted the code. Names are normalized for uniqueness: ASCII letters fold to lowercase, digits and single inner spaces are kept, length is 1–48 bytes, and leading, trailing or doubled spaces are rejected.

### Static

```solidity
struct StaticConfig {
    uint32 code;
    string baseName;      // e.g. "USDC Clue"
    string network;       // e.g. "ethereum"
    string tokenSymbol;   // empty when the code targets the network itself
    bytes  tokenAddress;  // empty iff tokenSymbol is empty
}
```

`configureStaticCode(cfg)` requires the code to be vaulted and not yet configured. It derives the resolved name as `baseName + " " + network`, rejects the reserved network `"global"`, and requires a token address exactly when a token symbol is present. The allocation limit is fixed by grade: **500M** (S), **300M** (A), **150M** (B).

### Route

```solidity
enum PartitionType { None, Domain, Alloc }

struct RouteConfig {
    uint32 code;
    string name;                  // resolved route name
    PartitionType partitionType;  // None, Domain or Alloc
    uint32 domainStart;           // Domain only; zero otherwise
    uint32 domainEnd;             // Domain only; zero otherwise
}
```

`configureRouteCode(cfg)` is limited to Grades **S** and **A** (a Grade B code reverts with `InvalidRouteGrade`). A `Domain` partition requires `domainEnd >= domainStart`; `None` and `Alloc` require both bounds to be zero. Route allocation is **300M** (S) and **150M** (A).

### Links

A Route serves one or more Static codes through a single link id. Link ids are allocated from `nextLinkId`, which starts at `1`; `0` means "no link".

| Function | Access | Purpose |
| --- | --- | --- |
| `linkStaticToRoute(routeCode, staticCode)` | org controller of both codes | Link a configured Static to a configured Route |
| `unlinkStaticFromRoute(staticCode)` | org controller of the Static | Remove the link; clears the Route's link id when its last Static leaves |
| `linkOfStatic(staticCode)` | public view | Link id of a Static, or `0` |
| `staticLinkOf(staticCode)` | public view | `LinkStatic { staticCode, d, capacity, linkedCount }` |
| `nextLinkId()` | public view | Next link id to be handed out |

Both codes must belong to the same organisation. A Static links to at most one Route, and a Route cannot serve two Static codes on the same normalized network. `d` records the Static's direct allocation at link time; `capacity` records the Route partition size (`domainEnd - domainStart + 1` for `Domain`, the Route allocation for `Alloc`, `0` for `None`).

Events: `ProviderConfigured`, `StaticLinked`, `StaticUnlinked`.

### Provider notes

- Static `network` is hashed after normalization but stored in its original casing. The resolved Static `name` (`baseName + " " + network`) and the Route `name` are stored as given, not normalized.
- Provider configuration is not cleared on code release or re-vaulting.
- The link `capacity` and `linkedCount` fields are recorded but not enforced by the update path yet.

## Network model

```solidity
struct Network {
    bool   registered;
    string name;    // display name
    string symbol;  // short symbol, e.g. "eth"
}
```

| Function | Access | Purpose |
| --- | --- | --- |
| `registerNetwork(name, symbol)` | authorizer | Register a network; the key is `keccak256(normalized name)` |
| `networkOf(name)` | public view | Stored network; reverts `NetworkNotFound` |
| `isNetworkRegistered(name)` | public view | Key existence |
| `networkCount()` | public view | Number registered |

Names use the same normalization as provider names and are capped at 64 bytes. Lookup is case-insensitive. `name` and `symbol` are stored exactly as supplied, so the stored display casing is not necessarily lowercase.

The network registry is currently advisory: `configureStaticCode` does not require its network to be registered.

## Chain records and updates

```solidity
enum CommitStatus { None, Success }

struct ChainRegistry {
    uint32 providerCode;
    string providerName;
    uint8  providerType;          // 0 = Static, 1 = Route
    bytes32 root;
    bytes32 prevRoot;
    bytes32 totalAccountHash;
    bytes32 organisationSigner;
    uint32 version;
    uint32 prevVersion;
    CommitStatus status;
    uint64 commitSequence;
    uint64 commitSequenceEnd;
    uint32 updatedSerialCount;
    uint64 serialCount;
    InfectedBy infectedBy;        // {routeCode, routeVersion}
    uint256[] validatorsID;
    uint32 approvalCount;
    uint32 required;
    uint64 blockNumber;
    uint64 timeStamp;
}
```

`chainOf(code)` returns the current record. `chainRecord(code, version)` returns an **archived** record only; the current version lives in `chainOf`.

### Gate

`update` and `updateBatch` require the caller to hold the constrict role for `type(IClueAnchor).interfaceId`. The registry does not collect validator signatures itself; the anchor does that and calls the registry only once a record is confirmed.

```solidity
function update(ChainRegistry calldata chain, ClueAccounts.Account[] calldata accounts) external;
function updateBatch(ChainRegistry[] calldata chains, ClueAccounts.Account[][] calldata accounts) external;
```

`updateBatch` rejects an empty batch, mismatched lengths, and the same `providerCode` appearing twice.

### Validation

For each record, in order:

1. `providerCode != 0`.
2. `status == Success` and `root != 0`.
3. The code is vaulted (`codeOrg(code) != 0`).
4. Lifecycle: `Stateless` on the first update, `Active` afterwards.
5. Continuity: on the first update `prevVersion == 0` and `prevRoot == 0`; afterwards `prevVersion == chainOf(code).version` and `prevRoot == chainOf(code).root`.
6. The owning organisation is `Active`.
7. `organisationSigner` is an `Active` (non-breached) signer of that organisation.
8. The code has a configured provider and its type matches `chain.providerType`.

Versioning: the first version must be `1`; every later version must be `current.version + 1`.

### Accounts

```solidity
struct Account {
    bytes32 accountHash;
    bytes32 leaf;      // must equal keccak256(abi.encodePacked(position, accountHash))
    uint64  position;
}
```

Every account must carry a matching `leaf`, a position in `[1, 888,888,889]`, and must not already be registered. A leaf repeated within one update reverts with `DuplicateAccountLeaf`. The anchor is trusted for tree membership: the update path does not require SMT siblings or verify the accounts against `root`.

### Effects

On the first confirmed root, a `Stateless` code is moved to `Active` through the `ClueCode` constrict role. The previous current record is archived to `chainRecord`, and after version 10 the record outside the retention window is pruned.

`CHAIN_RECORD_WINDOW` is **10**, including the current record: versions `version-10` and older are deleted.

Events: `ChainUpdated`, `ChainRecordArchived`, `ChainRecordPruned`.

## Resolve

```solidity
function resolve(uint32 code, bytes calldata leaf) external view returns (ResolveResult memory);
```

`resolve` returns the current root, version, registered position, provider type and organisation signer. `leaf` is either a 32-byte leaf hash or the preimage bytes (hashed with `keccak256`). It reverts with `UnknownProviderCode` when no record exists, `NoConfirmedRoot` when there is no successful root, and `LeafNotRegistered` when the leaf is unknown.

It is a **lookup, not an inclusion proof**: it does not check the leaf against the returned root and does not verify the account data. Clients validate the account proof against `root` and verify the Ed25519 signer themselves.

## Serial mapping

Positions `1..888,888,889` map linearly to serials `111,111,111..999,999,999`:

```text
serial = position + 111,111,110
```

`serialOfPosition(uint64 position)` exposes this mapping and reverts with `InvalidAccountPosition` outside the range. `SerialMapper` also provides the reverse mapping internally. Updates reject out-of-range positions; the trusted `registerAccounts` path does not.

## Access control

| Capability | Holder | Can do |
| --- | --- | --- |
| `Ownable.owner()` | deployer / multisig | Manage authorizers; grant/revoke constrict roles |
| Authorizer set | owner-managed | Register leaves/accounts and networks |
| Constrict `IClueAnchor` role | granted anchor contract | `update`, `updateBatch` |
| Constrict `IClueRegistry` role on `ClueCode` | this registry | Activate a code on its first confirmed root |
| `ORG_CONTROLLER_ROLE` on `ClueEntities` | org controller | Configure a Static/Route and link them |

`grantConstrictRole(interfaceId, account)` and `revokeConstrictRole(interfaceId, account)` are `onlyOwner`. The grant checks that the account answers `supportsInterface(interfaceId)` and that the interface was registered at construction.

`supportsInterface` reports `type(IClueRegistry).interfaceId` and `type(IERC165).interfaceId` only. The inherited module interfaces are not advertised individually.

### Trust boundaries

- The anchor is fully trusted for the account batch and for most record fields. The registry checks lifecycle, continuity, organisation/signer validity, provider type and account leaf/position, but stores `providerName`, `totalAccountHash`, `commitSequenceEnd`, `updatedSerialCount`, `infectedBy`, validator arrays and timestamps as supplied.
- The authorizer-only registration functions bypass the update pipeline entirely; treat authorizers as fully trusted.
- `resolve` delegates proof and signature verification to the client.
- `ClueChainNetwork` is not enforced by provider configuration.

## Deployment wiring

1. Deploy `ClueEntities(admin, adminDelay)`.
2. Deploy `ClueCode(entities, admin, adminDelay, minter, initialURI)`.
3. Deploy `ClueRegistry(clueCode, clueEntities)`.
4. `clueCode.grantConstrictRole(type(IClueRegistry).interfaceId, registry)` so the registry can activate codes.
5. `registry.grantConstrictRole(type(IClueAnchor).interfaceId, anchor)` once the anchor exists; the anchor must support the interface.
6. Add any network registrars with `registry.addAuthorizer(account)`.
7. Vault a code, then configure it as Static or Route from an organisation controller.

The owner of `ClueRegistry` is the deployer of `ClueRegistry`; it is separate from the `ClueCode` and `ClueEntities` admins.

## Build outputs

`make compile-registry` writes `out/abi/ClueRegistry.abi` and `out/bin/ClueRegistry.bin` (hex, no `0x`). `make bindings-registry` generates Go bindings at `out/go/registry/ClueRegistry.go` (package `registry`, type `ClueRegistry`).

With `viaIR` and optimizer `runs: 50`, `ClueRegistry` deploys at about **22,410 bytes**, under the 24,576-byte EIP-170 limit.

## Open items

- Hardhat/Go coverage for route configuration, linking, account-leaf mismatch and batch deduplication.
- Anchor is still being assembled; `update`/`updateBatch` have no live caller until it exists.
- Enforce provider networks against `ClueChainNetwork`, and decide whether provider config should be cleared on release/re-vault.
- Decide whether link `capacity`/`linkedCount` should be enforced and updated on chain.
- Audit scope and timing.
