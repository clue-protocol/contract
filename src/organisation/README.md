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

The constructor grants all three roles to `initialOwner` and sets the controller and
updater role admins to `DEFAULT_ADMIN_ROLE`.

Role management uses the standard OpenZeppelin entry points:

- `grantRole` — active organisation only
- `revokeRole` / `renounceRole` — also allowed on archived organisations for wind-down
- `getRoleMember` / `getRoleMemberCount` — enumeration
- `CannotRemoveLastOrgAdmin` guards the last `DEFAULT_ADMIN_ROLE` member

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

Writing, all `DEFAULT_ADMIN_ROLE`:

- `updateOrganisation(name, website, emailHash)` — active only
- `setOrganisationStatus(status)` — `None` is not a valid target
- `archiveOrganisation()`
- `setOrganisationVerificationFlag(flag)` — active only

## Upload commitments

Off-chain uploads are committed per Provider Code and per explicit version:

```solidity
mapping(uint32 code => mapping(uint32 version => bytes32 hashedUpload)) private _hashedUploads;
```

- `setHashedUpload(code, version, hash)` — `ORG_UPDATER_ROLE`, active only
- The history is append-only: writing an existing `code`+`version` reverts with
  `UploadAlreadyHashed`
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
- `signersOf` — `ORG_CONTROLLER_ROLE`
- `signerExists` — public

Signers are append-only (add and permanently mark breached); they can never be removed.

## Deployment

```solidity
new ClueOrganisation(
    initialOwner,   // receives all three roles
    name,
    website,
    emailHash,
    signer          // initial Ed25519 key, non-zero
);
```

After deployment, `ClueTreasury` registers the address and assigns its id the first time
`vaultCodeAndRegister(code, organisation)` is called for this organisation.

## Files

| File | Purpose |
| --- | --- |
| `ClueOrganisation.sol` | Per-organisation record, roles, signers and upload hashes |
| `IClueOrganisation.sol` | Interface, types, events, errors and `ClueOrgRoles` |
