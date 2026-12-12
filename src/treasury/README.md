# ClueTreasury

`ClueTreasury.sol` is the control plane for Provider Codes. It is the sole authority
for organisation ids, the vault for vaulted Provider Code NFTs, the owner of Provider
Code lifecycle status, the registry of approved executors, and the registry of approved
blockchain networks.

`ClueCode` registers `type(IClueTreasuryMinter).interfaceId` as the constrict type named
`"Treasury"`. That is the minimal minting surface, not the whole treasury, so later
treasury changes do not force a `ClueCode` redeploy. The treasury reports support for
both ids, so the `ClueCode` owner grants it the `"Treasury"` constrict role and the
treasury becomes the only address allowed to mint Provider Codes.

The treasury does not keep an organisation whitelist of its own. An organisation becomes
known through the organisation registration performed by the treasury's vaulting flow, which
first verifies the organisation address reports support for `IClueOrganisation` via ERC-165
before assigning its id.

## Constants

`ClueConstants` is an abstract base inherited by the treasury. It holds the public protocol
limits so contracts and off-chain clients read the same values:

| Constant | Value | Meaning |
| --- | --- | --- |
| `MAX_SERIAL_ALLOCATION_GRADE_S` | `500_000_000` | Serial allocation of a Grade S Provider Code |
| `MAX_SERIAL_ALLOCATION_GRADE_A` | `300_000_000` | Serial allocation of a Grade A Provider Code |
| `MAX_SERIAL_ALLOCATION_GRADE_B` | `150_000_000` | Serial allocation of a Grade B Provider Code |
| `MAX_LINKED_STATICS_GRADE_S` | `40` | Static Provider Codes a Grade S Route may link |
| `MAX_LINKED_STATICS_GRADE_A` | `15` | Static Provider Codes a Grade A Route may link |

Route link caps are enforced at registration. A Grade B (or unknown) Route may not link any
Static codes. The serial allocation constants are published for clients and are not enforced
by the treasury.

## Approved networks

`ClueConstants` also holds the approved-network registry:

```solidity
struct Network {
    string blockchain; // full name, the registry key (e.g. "Ethereum")
    string shortName;  // short name used by codes (e.g. "ETH")
}
mapping(bytes32 blockchainHash => Network record) private _networks;
```

The `ClueConstants` constructor seeds the major networks so a fresh deployment is usable
immediately: Ethereum/ETH, Binance/BNB, Polygon/POL, Arbitrum/ARB, Optimism/OP,
Base/BASE, Avalanche/AVAX, Solana/SOL, Tron/TRX and Bitcoin/BTC. Admins can add more.

- `addNetwork(blockchain, shortName)` — external entry point on `ClueTreasury`,
  `DEFAULT_ADMIN_ROLE`; calls the internal `addNetwork(Network)` in `ClueConstants`, which
  keys by `keccak256(bytes(blockchain))` and stores both names. Both strings must be non-empty
  (`InvalidNetwork`) and a blockchain can be added only once (`NetworkAlreadyAdded`);
  there is no update or removal path. Emits `NetworkAdded`.
- `isNetwork(blockchain)` — true when the full blockchain name is approved.
- `approvedNetwork(blockchain)` — alias of `isNetwork`.
- `networkOf(blockchain)` — returns the stored `Network`, or an empty struct when unknown.

Registration validates the network: `registerStaticCode` takes the network name and every
linked Static in `registerRouteCode` carries its own. A name that is not registered
reverts with `NetworkNotApproved`.

## Roles

The treasury uses OpenZeppelin `AccessControlEnumerable`, not `Ownable`, so role
membership can be enumerated:

| Role | Power |
| --- | --- |
| `DEFAULT_ADMIN_ROLE` | manages `DELEGATOR_ROLE`/`REGISTRY_ROLE` membership and adds approved networks |
| `DELEGATOR_ROLE` | grants/revokes `MINTER_ROLE` and `EXECUTOR_MANAGER_ROLE` |
| `MINTER_ROLE` | `mint` / `mintBatch` |
| `EXECUTOR_MANAGER_ROLE` | `approveExecutor` / `revokeExecutor` |
| `REGISTRY_ROLE` | `activateCode` on a registered code's first confirmed record |

`DELEGATOR_ROLE` is installed as the admin of `MINTER_ROLE` and
`EXECUTOR_MANAGER_ROLE`, so a delegator can assign those two roles and nothing else.
It cannot grant `DEFAULT_ADMIN_ROLE` or `DELEGATOR_ROLE`, mint, or manage executors.
`DEFAULT_ADMIN_ROLE` remains the admin of `DELEGATOR_ROLE`.

The constructor grants all four roles to `initialAdmin`. The last `DEFAULT_ADMIN_ROLE`
cannot be revoked or renounced (`CannotRemoveLastTreasuryAdmin`), so the treasury cannot
be locked out of role administration.

## Organisations

Ids are generated on first registration and start at `1`. The treasury stores the
canonical organisation record:

```solidity
struct Organisation {
    uint64 id;
    string name;
    address contractAddress;
    uint8 verificationLevel;
}
```

- `organisationId(address organisation)` — the id, or `0` when unregistered
- `organisationAddress(uint64 orgId)` — the reverse lookup
- `organisationCount()` — the number of organisations registered; ids run `1..count`
- `organisationOf(uint64 orgId)` — the full record
- `setOrganisationVerificationLevel(orgId, verificationLevel)` — `DEFAULT_ADMIN_ROLE`;
  updates the verification level for a registered organisation

`ClueOrganisation` keeps the full profile, but this contract owns the canonical id and a
permanent name snapshot (captured on first registration). An id survives code withdrawal,
so a later code can reuse it.

## Vaulting and registration

```solidity
function vaultCodeAndRegister(uint32 code, address organisation)
    external
    returns (uint64 orgId);
```

The caller must:

1. own `code` (and have approved the treasury for it), and
2. hold `ORG_CONTROLLER_ROLE` on `organisation`, which must report support for
   `IClueOrganisation` via ERC-165.

Organisation status is not checked here: the `ClueOrganisation` contract gates its own
active-only entry points (registration, uploads, archive, org mutation). An archived
organisation can therefore still vault a code directly through this entry point, but it
cannot register or otherwise use it.

On the first successful call for an organisation the treasury assigns a new id, stores
it in both directions and emits `OrganisationRegistered`. Every call associates the code
with the organisation, indexes it in the vault, emits `CodeVaulted`, moves the code to
`Vault` and pulls the NFT into treasury custody through a standard `safeTransferFrom`.

A code can be vaulted once: a second attempt reverts with `CodeAlreadyVaulted`.

Reads:

- `codeOrg(code)` — the id holding `code`, or `0`
- `codeStatus(code)` — the lifecycle status
- `codeType(code)` — the provider type (`None`, `Static`, `Route`) of a registered code
- `codeData(code)` — the checksum and registration block of a registered code
- `organisationVaultCodes(orgId)` — every code vaulted for an organisation
- `allVaultCodes()` — every code vaulted, plus the total count
- `routeStaticCodes(code)` — the Static codes linked to a registered Route
- `staticRoute(staticCode)` — the Route a Static is linked to, or `0` when unlinked

The treasury only accepts the NFT during the in-progress vault transfer. Any other
`onERC721Received` call reverts with `InvalidERC721Sender`.

## Provider registration (organisation-gated)

```solidity
function registerStaticCode(uint32 code, bytes32 checksum, string calldata network)
    external
    returns (uint64 orgId);
function registerRouteCode(
    uint32 code,
    bytes32 routeChecksum,
    uint32[] calldata staticCodes,
    string[] calldata staticNetworks,
    bytes32[] calldata staticChecksums
) external returns (uint64 orgId);
function registerStaticCodes(
    uint32[] calldata codes,
    string[] calldata networks,
    bytes32[] calldata checksums
) external returns (uint64 orgId);
function linkStaticCodes(uint32 routeCode, uint32[] calldata staticCodes)
    external
    returns (uint64 orgId);
function unlinkStaticCodes(uint32 routeCode, uint32[] calldata staticCodes)
    external
    returns (uint64 orgId);
```

Registration is how provider codes bind to their provider type after they are vaulted. The
treasury is the source of truth for that type: the registry and other readers consult
`codeType(code)` rather than trusting a caller-supplied value.
Both entry points are callable only by a registered organisation that forwards the call
from a user holding `ORG_CONTROLLER_ROLE`:

```text
User -> (hasRole ORG_CONTROLLER_ROLE) -> ClueOrganisation -> ClueTreasury -> register*
```

The treasury expects `msg.sender` to be a registered organisation (the id assigned during
organisation registration) and the call then:

1. requires the code to be vaulted in the treasury (`_clueCode.ownerOf(code) == this`) and
   owned by the calling organisation (`codeOrg(code) == orgId`),
2. requires the code to be `Vault` and not registered yet,
3. sets the provider type (`Static` for `registerStaticCode`, `Route` for
   `registerRouteCode`) and moves the code to `Stateless`.

`registerStaticCode` and `registerRouteCode` additionally store the registration record
returned by `codeData(code)`:

```solidity
struct Data {
    bytes32 checksum;   // keccak256 of the organisation's Static or Route details
    uint64 blockNumber; // stamped by the treasury at registration (block.number)
    string network;     // approved blockchain name; empty for a Route
}
```

The treasury stamps the registration block itself; the organisation does not supply it.
The approved network name is stored alongside the checksum; the remaining human-readable
strings live in the organisation's `Static`/`Route` records and their registration events,
so a third party can verify the event data against the checksum.

`registerRouteCode` registers the Route and all linked Statics in the same transaction
(N+1 codes). The Route and every entry in `staticCodes` must be vaulted, owned by the
calling organisation and still `Vault`; each linked Static becomes type `Static` with its
own checksum from `staticChecksums[i]` and its approved network from `staticNetworks[i]`.
The Route's own `Data.network` is empty. All of them share the block number stamped by the
treasury, are stored in `routeStaticCodes`, and move to `Stateless`. Linked Statics remain
independent Provider Codes. The linked count is capped by the Route code's grade
(`TooManyLinkedStatics`); a Grade B Route may link none. The Route emits one
`RouteCodeRegistered` event; the linked Statics are registered and announced
collectively by a single `RegisterStaticCodesLinked` event carrying the full link set,
instead of one `CodeRegistered` per Static.

`registerStaticCodes(codes, networks, checksums)` is the batch form of
`registerStaticCode`: every code must be vaulted, owned by the calling organisation and
`Vault`, and each `networks[i]` must be approved. All codes share the registration block
number, become type `Static` and move to `Stateless`; the batch emits one
`StaticCodesRegistered` event. A batch holds at most `MAX_BATCH_SIZE` (50) codes, and
repeating a code in one batch reverts with `DuplicateCodeInBatch`.

`linkStaticCodes(routeCode, staticCodes)` attaches already-registered Statics to an
already-registered Route. Both the Route and every Static must belong to the calling
organisation and be `Stateless` in the treasury; the Route must be type `Route` and every
linked code type `Static`. A Static may be linked to one Route only, no two Statics on the
same Route may report the same network, and the total link count is capped by the Route's
grade. Linking does not change any code status and emits one `StaticCodesLinked` event.
The batch is bounded by `MAX_BATCH_SIZE` and must not repeat a code.

`unlinkStaticCodes(routeCode, staticCodes)` detaches linked Statics so they can serve
another Route. The Route must be `Stateless` or `Archived`, and every Static must be
`Stateless` and currently linked to that Route; an `Active` Route's links are immutable.
Unlinking does not change any code status, leaves the array order unspecified, and emits
one `StaticCodesUnlinked` event.

Reads:

- `codeType(code)` — the provider type of a registered code
- `codeData(code)` — the checksum and registration block of a Static or Route code
- `routeStaticCodes(code)` — the linked Static codes of a registered Route
- `routeStaticCount(code)` — the number of Statics linked to a Route, without copying the array
- `staticRoute(staticCode)` — the Route `staticCode` is linked to, or `0`

Events:

- `CodeRegistered(code, orgId, organisation, codeType, sender)` — emitted once for a
  code registered through `registerStaticCode`
- `RouteCodeRegistered(code, orgId, organisation, sender)` — emitted once by
  `registerRouteCode` for the Route it registers
- `RegisterStaticCodesLinked(routeCode, code, orgId, organisation, sender)` — emitted
  once by `registerRouteCode` for all Static codes it registers and links, in calldata
  order (the array is empty when the Route links none); no `CodeRegistered` is emitted
  per linked Static
- `StaticCodesRegistered(orgId, organisation, codes, sender)` — emitted once by
  `registerStaticCodes` for the whole batch
- `StaticCodesLinked(routeCode, code, orgId, organisation, sender)` — emitted once by
  `linkStaticCodes` for the Statics linked to the Route
- `StaticCodesUnlinked(routeCode, code, orgId, organisation, sender)` — emitted once by
  `unlinkStaticCodes` for the Statics detached from the Route


## Withdraw

```solidity
function withdrawCode(uint32 code) external;
```

A controller of the organisation that holds `code` may withdraw it while it is
`Vault`. The call deletes the vault entry, removes the code from both listings, sets
it back to `Open` and transfers the NFT to the caller. Registered (`Stateless` or later)
codes are not withdrawable.

The call also clears any stored `routeStaticCodes(code)` and `staticRoute(code)` entries.
This is defensive: links are only created by `registerRouteCode` or `linkStaticCodes`,
which move both the Route and the linked Statics out of `Vault` in the same transaction,
so a code with links is never `Vault` and cannot be withdrawn. Links stay readable until
explicitly removed with `unlinkStaticCodes`; an `Active` Route's links are immutable, so
indexers should still treat `RegisterStaticCodesLinked`, `StaticCodesLinked` and
`StaticCodesUnlinked` as the complete link history. `CodeReleased` ends the history of a
withdrawn code (which never had links).

## Code status

```solidity
enum CodeStatus { Open, Vault, Stateless, Active, Archived }
```

- `vaultCodeAndRegister`: `Open -> Vault`
- `registerStaticCode` / `registerStaticCodes` / `registerRouteCode`: `Vault -> Stateless`
- `linkStaticCodes`: no status change (Route and Statics must already be `Stateless`)
- `unlinkStaticCodes`: no status change (Route `Stateless` or `Archived`, Statics `Stateless`)
- `activateCode` (`REGISTRY_ROLE`, on the first confirmed record): `Stateless -> Active`
- `archiveCode` (owning organisation only): `Stateless | Active -> Archived`
- `withdrawCode`: `Vault -> Open`
- `Archived` is terminal; `Open` is reachable only through vault/withdraw
- Registered (`Stateless` or later) codes cannot be withdrawn

Archiving is per code and never cascades. Archiving a Route leaves its linked Statics,
their statuses and the `routeStaticCodes`/`staticRoute` entries untouched. Because an
`Archived` Route can still be unlinked, the owning organisation may detach those Statics
with `unlinkStaticCodes` and link them to another Route; the Statics must remain
`Stateless`. An `Active` Route's links stay immutable.

## Executor registry

Executors are stored in a mapping keyed by their ECDSA address:

```solidity
struct Executor {
    string name;
    address account;
    bytes32 ed25519Key;
}
```

- `approveExecutor(Executor)` — `EXECUTOR_MANAGER_ROLE`; adds or updates the record and
  requires a non-empty `name`, a non-zero `account` and `ed25519Key`, plus a globally
  unique key
- `revokeExecutor(address)` — `EXECUTOR_MANAGER_ROLE`; removes the record
- `executorOf(address)`, `executorByKey(bytes32)`, `isExecutor(address)` — reads
- `executorCount()`, `executorAt(index)` — enumerate the approved executors

The Ed25519 key is not interpreted on-chain; it is published for the Clue Authenticator
and the future `ClueRegistry` to verify executor-signed payloads. The ECDSA `account` is
the on-chain caller.

## Minting

Only the treasury holds the `"Treasury"` constrict role, so minting goes through it:

- `mint(address to, uint32 code)` — `MINTER_ROLE`
- `mintBatch(address to, uint32[] codes)` — `MINTER_ROLE`

Users normally receive a code from a minter, approve the treasury, then vault it.

## Deployment

```solidity
new ClueTreasury(initialAdmin, clueCodeAddress);
```

Then, as the `ClueCode` owner:

```solidity
clueCode.grantConstrictRole("Treasury", address(treasury));
```

`ClueCode` binds the `"Treasury"` name to `type(IClueTreasuryMinter).interfaceId` in its
constructor. The wider `IClueTreasury` surface can change without touching that binding;
only a change to the mint functions requires redeploying `ClueCode` and re-granting the
treasury.

## Files

| File | Purpose |
| --- | --- |
| `ClueConstants.sol` | Shared public protocol constants (serial allocations, Route link caps, batch size) |
| `ClueTreasury.sol` | Organisation ids, vault, code status, executor registry and minting |
| `IClueTreasury.sol` | Interface, types, events and errors |
| `IClueTreasuryMinter.sol` | Minimal minting interface bound by `ClueCode` |
