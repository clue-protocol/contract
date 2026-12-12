# ClueOrganisation

`ClueOrganisation.sol` is a deployable, per-organisation contract. One deployment
represents exactly one organisation: its record, roles, Ed25519 signers and the
append-only hash commitments for its off-chain uploads.

It has **no organisation id**. The id is generated and owned by `ClueTreasury`
(`organisationId(address)`); this contract only knows about its own address.

Independent systems (validators and events managers) are **not registered on-chain**. The
organisation instead stores a sentinel registry URI; the off-chain Clue Authenticator
fetches it and applies whatever rules it serves. Organisation signatures use Ed25519
(the `ClueSigners` keys); independent systems authenticate with their ECDSA crypto
address.

Custody, provider-code status and the executor registry live in `ClueTreasury`;
capacity, zones and partitions will live in `ClueRegistry`.

## Roles

Roles use OpenZeppelin `AccessControlEnumerable`; there is no custom `Ownable` layer.

| Role | Value | Purpose |
| --- | --- | --- |
| `ORG_ADMIN_ROLE` | `bytes32(0)` (`DEFAULT_ADMIN_ROLE`) | Organisation administration and role management |
| `ORG_CONTROLLER_ROLE` | `keccak256("ORG_CONTROLLER_ROLE")` | Read signers, vault/release codes |
| `ORG_UPDATER_ROLE` | `keccak256("ORG_UPDATER_ROLE")` | Record off-chain upload hashes |
| `ORG_ARCHIVE_CONTROLLER_ROLE` | `keccak256("ORG_ARCHIVE_CONTROLLER_ROLE")` | Unarchive the organisation, nothing else |

The constructor grants all four roles to `initialOwner` and sets the controller, updater
and archive-controller role admins to `DEFAULT_ADMIN_ROLE`.

Role management uses the standard OpenZeppelin entry points:

- `grantRole` — active organisation only
- `revokeRole` / `renounceRole` — also allowed on archived organisations for wind-down
- `getRoleMember` / `getRoleMemberCount` — enumeration
- `CannotRemoveLastOrgAdmin` guards the last `DEFAULT_ADMIN_ROLE` member
- `CannotRemoveLastArchiveController` guards the last `ORG_ARCHIVE_CONTROLLER_ROLE` member,
  so an archived organisation can always be unarchived

`IClueOrganisation` does not re-declare the OpenZeppelin role functions (combining
`AccessControlEnumerable` and `IAccessControlEnumerable` in one inheritance graph is a
C3 conflict). Callers read/grant roles through `IAccessControl`, or through the concrete
contract ABI.

## Organisation record

```solidity
struct Organisation {
    string name;
    OrgStatus status;      // None, Active, Archived
    string website;
    bytes32 emailHash;     // keccak256(email), computed off-chain
    uint32 verificationFlag;
}
```

Reading:

- `organisation()` — the record

Writing:

- `updateOrganisation(website, emailHash)` — `ORG_ADMIN_ROLE`, active only (name is permanent)
- `archiveOrganisation()` — `ORG_ADMIN_ROLE`, `Active -> Archived` (idempotent)
- `unarchiveOrganisation()` — `ORG_ARCHIVE_CONTROLLER_ROLE` only, `Archived -> Active`;
  it reverts with `OrganisationNotArchived` when the organisation is not archived
- `setOrganisationVerificationFlag(flag)` — `ORG_ADMIN_ROLE`, active only

There is no admin path from `Archived` back to `Active`: only the archive controller can
unarchive. Assign `ORG_ARCHIVE_CONTROLLER_ROLE` before archiving; grants are blocked while
the organisation is archived.

Archiving is local to this contract. `ClueTreasury` and `ClueRegistry` do not read the
organisation status; they rely on this contract's `whenActive` checks on its own entry
points. An archived organisation can still have codes vaulted directly through the
treasury, but cannot register, upload against, or archive them here.

## Upload commitments

Off-chain uploads are committed per Provider Code and per explicit version:

```solidity
mapping(uint32 code => mapping(uint32 version => bytes32 hashedUpload)) private _hashedUploads;
```

- `setHashedUpload(code, version, hash)` — `ORG_UPDATER_ROLE`, active only; `code` must
  already be registered by this organisation as a Static or Route (`CodeNotRegistered`)
- Uploads are append-only and sequential per code: the first version is `1`, and every
  later version must be the previous one plus one (`InvalidUploadVersion` otherwise)
- Writing an existing `code`+`version` reverts with `UploadAlreadyHashed`
- `code == 0` reverts with `InvalidCode`; `hash == 0` reverts with `InvalidUploadHash`
- `hashedUploadOf(code, version)` returns the stored hash, or zero
- `verifyUpload(code, version, hash)` is true only for a stored, non-zero hash

## Sentinel registry URI

Independent systems are validated off-chain. The organisation stores a single opaque
pointer:

- `sentinelRegistryURI()` — the URI, or the empty string when no registry is configured
- `setSentinelRegistryURI(uri)` — `ORG_ADMIN_ROLE`, active only; emits
  `SentinelRegistryURISet`

The Clue Authenticator fetches the URI and applies the rules it serves: which ECDSA
validator addresses are registered and what they may do. The contract does not interpret
the URI. An empty URI denies every independent system.

## Signers

Ed25519 signers are inherited from `ClueSigners`. One deployment owns one signer set,
so the module is not keyed by an organisation id:

- `addSigner` / `markSignerBreached` — `ORG_ADMIN_ROLE`
- `signersOf`, `signerCount`, `signerAt` and `signersPage` — `ORG_CONTROLLER_ROLE`
- `signerExists` — public

`signerCount` reports the set size, `signerAt(index)` reads one key and
`signersPage(offset, limit)` reads a page without copying the whole array.

Signers are append-only (add and permanently mark breached); they can never be removed.

## Deployment

```solidity
new ClueOrganisation(
    initialOwner,   // receives all three roles
    treasury,        // ClueTreasury this organisation registers provider codes with
    name,
    website,
    emailHash,
    signer          // initial Ed25519 key, non-zero
);
```

The constructor takes the `ClueTreasury` the organisation forwards registration calls to.
After deployment, `ClueTreasury` registers the address and assigns its id the first time
`vaultCodeAndRegister(code, organisation)` is called for this organisation.

## Provider registration

The user-facing wrappers call the treasury through the immutable treasury reference. The
organisation keeps the human-readable Static code details, while the treasury stores a
checksum plus the approved network name and becomes the source of truth for the registration:

```solidity
struct Static {
    uint32 Code;
    string Name;
    string Network;
}

struct Route {
    uint32 Code;
    string Name;   // no Network: a Route serves its linked Statics' networks
}

function registerStaticCode(Static calldata details)
    external
    whenActive
    onlyRole(ORG_CONTROLLER_ROLE);

function registerRouteCode(Route calldata details, Static[] calldata statics)
    external
    whenActive
    onlyRole(ORG_CONTROLLER_ROLE);

function registerStaticCodes(Static[] calldata statics)
    external
    whenActive
    onlyRole(ORG_CONTROLLER_ROLE);

function linkStaticCodes(uint32 routeCode, uint32[] calldata staticCodes)
    external
    whenActive
    onlyRole(ORG_CONTROLLER_ROLE);

function unlinkStaticCodes(uint32 routeCode, uint32[] calldata staticCodes)
    external
    whenActive
    onlyRole(ORG_CONTROLLER_ROLE);

function archiveCode(uint32 code)
    external
    whenActive
    onlyRole(ORG_ADMIN_ROLE);
```

Both registration entry points first read `treasury.codeStatus(code)`: the code must be
`Vault`. A `Stateless`, `Active` or `Archived` code reverts with `CodeAlreadyRegistered`,
and an `Open` code reverts with `CodeNotVaulted`. This makes the treasury the source of
truth for registration state and also rejects a code already registered as the other kind.

For a Static code the organisation:

1. stores the `Static` details in its own `code => Static` mapping (`staticCodeOf(code)`).
   The local `RouteCodeAlreadyRegistered` guard remains as a backstop, but an
   already-registered code is normally rejected earlier by the status check,
2. computes `checksum = keccak256(abi.encode(details))` over the full `Static` struct,
3. emits `StaticCodeRegistered(code, name, network, checksum, sender)`,
4. forwards `registerStaticCode(code, checksum, details.Network)` to the treasury, which
   rejects a network that is not in its approved registry (`NetworkNotApproved`).

`registerStaticCodes(statics)` is the batch form. Each entry follows the same checks and
storing steps as `registerStaticCode`, emits `StaticCodeRegistered`, and the whole batch is
forwarded to `treasury.registerStaticCodes(codes, networks, checksums)` in one call so the
codes share a registration block and the treasury emits one `StaticCodesRegistered`. A
batch holds at most 50 codes and repeating a code reverts with `DuplicateCodeInBatch`.

`linkStaticCodes(routeCode, staticCodes)` attaches Statics that are already registered to a
Route that is already registered. Both the Route and every Static must be `Stateless` in
the treasury and belong to this organisation; each Static may be linked to one Route only,
no two Statics on the same Route may share a network, and the Route grade cap applies. The
organisation checks that the Route and Statics exist in its local records
(`CodeNotRegistered` otherwise), forwards to `treasury.linkStaticCodes`, and emits
`StaticCodesLinked(routeCode, staticCodes, sender)`. Links can be changed later with
`unlinkStaticCodes(routeCode, staticCodes)`, which requires the Route to be `Stateless` or
`Archived` and each Static to be `Stateless` and currently linked. Unlinking emits
`StaticCodesUnlinked(routeCode, staticCodes, sender)` and lets the Statics join another
Route; an `Active` Route's links cannot be changed.

For a Route code the organisation:

1. keeps local cross-kind guards for the Route code (`StaticCodeAlreadyRegistered`) and for
   every entry in `statics` (`StaticCodeAlreadyRegistered` / `RouteCodeAlreadyRegistered`)
   — a code is registered either standalone or as part of one Route, never both. These are
   backstops: in practice the status check above already rejects any registered code with
   `CodeAlreadyRegistered`. A standalone Static can still be linked later with
   `linkStaticCodes`, while both it and the Route remain `Stateless`,
2. rejects a linked Static that uses the Route's own code (`RouteLinkedToItself`),
3. rejects two linked codes with the same `Network` string (`RouteNetworkAlreadyLinked`),
   using an exact string comparison; the rule applies within this one Route, so different
   Routes may still serve the same blockchain,
4. stores each `Static` and emits `StaticCodeRegistered`, computing its checksum,
5. stores the `Route` details in its own `code => Route` mapping (`routeOf(code)`),
6. computes `checksum = keccak256(abi.encode(details))` over the full `Route` struct,
7. emits `RouteCodeRegistered(code, name, checksum, sender)`,
8. forwards
   `registerRouteCode(code, routeChecksum, staticCodes, staticNetworks, staticChecksums)`
   to the treasury, which registers the Route and all linked Statics in one transaction
   and rejects any network outside its approved registry (`NetworkNotApproved`).

`statics` may be empty, so a Route can be registered without linked Static codes. The linked
count is capped by the Route code's grade, enforced by the treasury (`TooManyLinkedStatics`):
`40` for Grade S, `15` for Grade A, and `0` for Grade B. A batch holds at most 50 codes and
repeating a code in `statics` reverts with `DuplicateCodeInBatch`.

The Route and its Statics all move `Vault -> Stateless` together and remain independent
Provider Codes. A third party can rebuild the details from the organisation event log and
verify them against the checksums the treasury holds. A code can be registered once: a
second attempt reverts with `CodeAlreadyRegistered` from the status check, while the local
`StaticCodeAlreadyRegistered` / `RouteCodeAlreadyRegistered` guards remain as backstops.

Once the registry confirms a code's first record it becomes `Active`. The organisation
admin can archive a registered code at any time — `Stateless` or `Active` — by calling
`archiveCode(code)`, which forwards to the treasury and moves it to `Archived` (terminal).
The treasury enforces that this organisation owns the code.

`archiveCode` is `whenActive`, so archive a code before archiving the organisation. Archiving
a Route does not archive its linked Statics: they remain independent Provider Codes. The
organisation status itself is not consulted by the treasury or the registry; only this
contract's own `whenActive` entry points enforce it.

The treasury expects the caller to be a registered organisation, requires the code to
already be vaulted, owned by that organisation and `Vault`, and stores the registration in
`codeData(code) = {checksum, blockNumber, network}` with the block number stamped by the treasury
and the approved network name (empty for a Route):

```text
User -> (hasRole ORG_CONTROLLER_ROLE) -> ClueOrganisation -> ClueTreasury -> register*
```

## Files

| File | Purpose |
| --- | --- |
| `ClueOrganisation.sol` | Per-organisation record, roles, signers and upload hashes |
| `IClueOrganisation.sol` | Interface, types, events, errors and `ClueOrgRoles` |
