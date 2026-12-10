# ClueRegistry

`ClueRegistry.sol` is the deployable on-chain registry for confirmed Provider Code updates. It stores:

- the current confirmed chain record for each Provider Code (`_chains`);
- a bounded version history of the last `CHAIN_RECORD_WINDOW` versions per code (`_pastChains`).

Provider Code custody and code status live in [`../treasury/ClueTreasury.sol`](../treasury/ClueTreasury.sol). Organisation, role and signer state lives in [`../organisation/ClueOrganisation.sol`](../organisation/ClueOrganisation.sol). The registry reads the treasury and the organisation and never writes organisation state.

> Reference implementation, **not audited**.

## Files

| File | Purpose |
| --- | --- |
| `ClueRegistry.sol` | Deployable registry: chain records, version history, update validation |
| `IClueRegistry.sol` | Interface, `ChainRegistry`, `StaticUpdate`, `RouteUpdate`, `ChainRecord`, `ResolveResult`, errors and events |

## Types

```solidity
enum CommitStatus { None, Success }

struct InfectedBy {
    uint32 routeCode;    // zero when not infected
    uint32 routeVersion; // zero when not infected
}

struct ChainRegistry {
    uint32 providerCode;
    string providerName;
    uint8 providerType;          // ProviderType: Static or Route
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
    InfectedBy infectedBy;
    uint256[] validatorsID;
    uint32 approvalCount;
    uint32 required;
    uint64 blockNumber;
    uint64 timeStamp;
}

struct ChainRecord {
    bytes32 root;
    uint32 version;
    uint32 providerCode;
    uint64 commitSequence;
    uint64 serialCount;
    bytes32 organisationSigner;
}

struct ResolveResult {
    bytes32 root;
    uint64 version;
    uint64 position;
    uint8 providerType;
    bytes32 organisationSigner;
}

/// @notice Confirmed Static Provider Code update.
struct StaticUpdate {
    uint32 providerCode;
    string providerName;
    bytes32 root;
    bytes32 prevRoot;
    bytes32 totalAccountHash;
    bytes32 organisationSigner;
    uint32 version;
    uint32 prevVersion;
    uint64 commitSequence;
    uint64 commitSequenceEnd;
    uint32 updatedSerialCount;
    uint64 serialCount;
    uint64 blockNumber;
    uint64 timeStamp;
}

/// @notice Confirmed Provider (Route) update.
struct RouteUpdate {
    uint32 providerCode;
    string providerName;
    bytes32 root;
    bytes32 prevRoot;
    bytes32 totalAccountHash;
    bytes32 organisationSigner;
    uint32 version;
    uint32 prevVersion;
    uint64 commitSequence;
    uint64 commitSequenceEnd;
    uint32 updatedSerialCount;
    uint64 serialCount;
    uint64 blockNumber;
    uint64 timeStamp;
}
```

## Storage

```solidity
uint32 public constant CHAIN_RECORD_WINDOW = 10;

mapping(uint32 => ChainRegistry) private _chains;
mapping(uint32 => mapping(uint32 => ChainRecord)) private _pastChains;
```

Route→Static links are not stored here; they are read from the treasury via
`treasury.routeStaticCodes(routeCode)`.

`CHAIN_RECORD_WINDOW` is the number of versions retained per Provider Code, including the current one. `version - CHAIN_RECORD_WINDOW` and older are pruned.

## Functions

### Views

| Function | Purpose |
| --- | --- |
| `treasury()` | The `ClueTreasury` controlled by this registry |
| `chainOf(code)` | Current confirmed record; zero-valued when none |
| `chainRecord(code, version)` | Archived record; zero-valued when out of window |

### Writes

```solidity
function updateStatic(StaticUpdate calldata update) external;
function updateRoute(RouteUpdate calldata update) external;
```

`updateStatic` stores one confirmed Static Provider Code record and emits `ChainUpdated`. `updateRoute`
stores one confirmed Provider (Route) record and emits `ChainUpdated`, and then updates every Static
code linked to the confirmed Route through `treasury.routeStaticCodes(routeCode)`; each linked static
continues its own version chain from the confirmed Route root.

On the first confirmed record for a code, the registry calls
`treasury.activateCode(code)`, moving it `Stateless -> Active`. Later records leave the
status untouched. The treasury requires the registry to hold `REGISTRY_ROLE`.

## Validation

For each record, in order:

1. The update is converted into a `ChainRegistry` with `status = Success`; the `providerType` of the stored record comes from the entry point (`Static` for `updateStatic`, `Route` for `updateRoute`).
2. `providerCode != 0` and `root != 0`.
3. The code is vaulted (`treasury.codeOrg(code) != 0`).
4. The code is not `Archived` (`treasury.codeStatus(code)`). Archived is terminal.
5. The code is registered: its treasury status is `Stateless` or `Active` (`RegistryCodeNotRegistered` otherwise).
6. The entry point matches the treasury-registered type (`treasury.codeType(code)`): `Static` for `updateStatic`, `Route` for `updateRoute` (`RegistryCodeTypeMismatch` otherwise). The treasury is the source of truth for the type.
7. The organisation signer is `Active`.
8. Continuity: on the first update the version must be `1` with zero `prevVersion` and `prevRoot`; afterwards the version must be `current.version + 1` and the previous root/version must match the stored record.

Organisation archive status is not consulted: the `ClueOrganisation` contract gates its own
active-only entry points. `updateRoute` skips linked Statics that are archived instead of
failing the whole Route update.

Versioning: the first version must be `1`; every later version must be `current.version + 1`.

`blockNumber` and `timeStamp` are written by the contract (`uint64(block.number)`, `uint64(block.timestamp)`), not supplied by the caller.

`providerName`, `totalAccountHash`, `commitSequence*`, `updatedSerialCount`, `serialCount`, `infectedBy` and the validator fields are stored as supplied by the caller for now; provider-level validation and account-level resolution are still open.

## Events

- `ChainUpdated(code, version, root)`
- `ChainRecordArchived(code, version, root)`
- `ChainRecordPruned(code, version)`

## Access control

- `updateStatic` and `updateRoute` are temporarily `onlyOwner`. The write surface must move to the treasury executor check (`treasury.isExecutor(msg.sender)`) before deployment. `updateRoute` applies the full validation to the Route record and then to each linked Static.

## Deferred

- Executor write gate (`treasury.isExecutor`), replacing the temporary owner gate.
- Upload commitment binding (`hashedUploadOf` / `verifyUpload`).
- Account-leaf resolution and the `ResolveResult.position` source.
- Provider configuration, account-leaf/SMT registry, network registry and serial mapping.
- Constrict role surface.

## Deployment wiring

```solidity
new ClueRegistry(initialOwner, treasuryAddress)
```

1. Deploy `ClueTreasury` and wire the minter as before.
2. Deploy `ClueRegistry(initialOwner, treasury)`; the registry reads vault state from the treasury and organisation state from the treasury's organisation address.

## Build outputs

`make compile-registry` writes `out/abi/ClueRegistry.abi` and `out/bin/ClueRegistry.bin` (hex, no `0x`). `make bindings-registry` generates Go bindings at `out/go/registry/ClueRegistry.go` (package `registry`, type `ClueRegistry`).

With `viaIR` and optimizer `runs: 50`, `ClueRegistry` compiles at roughly **6,700 bytes** of runtime bytecode, under the 24,576-byte EIP-170 limit.
