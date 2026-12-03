# ClueEntities

`ClueEntities.sol` is the deployable participant contract for the Clue Protocol. It aggregates two abstract modules:

- [`ClueOrganisation.sol`](ClueOrganisation.sol) — organisation records, roles and Ed25519 signers.
- [`ClueSentinel.sol`](ClueSentinel.sol) — global registry of independent systems (Validators and Blockchain Events Managers).

Provider Code custody and code status live in [`../code/ClueCode.sol`](../code/ClueCode.sol), which inherits `ClueTreasury` and queries this contract for vault and release authority.

> Reference implementation, **not audited**.

## Files

| File | Purpose |
| --- | --- |
| `ClueEntities.sol` | Deployable aggregate of organisation and sentinel modules |
| `IClueEntities.sol` | Combined interface extending `IClueOrganisation` and `IClueSentinel` |
| `ClueOrganisation.sol` | Abstract organisation, role and signer module |
| `IClueOrganisation.sol` | Organisation/role interface, enums and `ClueOrgRoles` |
| `ClueSentinel.sol` | Abstract global sentinel registry module |
| `IClueSentinel.sol` | Sentinel interface, types, errors, events and `ClueSentinelKinds` |
| `../code/ClueCode.sol` | Provider NFT, treasury custody and code status |

## Constructor

```solidity
constructor(address admin, uint48 adminDelay)
```

- `admin` gets `DEFAULT_ADMIN_ROLE` through `AccessControlDefaultAdminRules` and becomes the sentinel module's `authorizer`.
- `adminDelay` applies to default-admin changes.
- `ClueEntities` is deployed before `ClueCode`; `ClueCode` stores its address as `clueEntities`.

## Organisation model

`createOrganisation(name, website, emailHash, signer)` creates an organisation in `OrgStatus.Active` and gives `msg.sender` all three org roles: admin, controller and updater. `emailHash` is the off-chain hash of the organisation's email and is stored as-is.

| Role | Can do |
| --- | --- |
| `ORG_ADMIN_ROLE` (`0x00`) | Manage signers, grant/revoke roles, delegate/lock role admins |
| `ORG_CONTROLLER_ROLE` | Release vaulted codes, read the signer list |
| `ORG_UPDATER_ROLE` | Vault codes into the organisation |

Role admins default to `ORG_ADMIN_ROLE`. An org admin may delegate a role's admin with `setOrgRoleAdmin`, lock it with `lockOrgRole` and restore it with `unlockOrgRole`. While locked (`NO_ROLE_ADMIN`), grants and revokes of that role revert. `ORG_ADMIN_ROLE` itself cannot be delegated or locked, and the last remaining org admin cannot be revoked, so an organisation can never lock itself out of role management.

`updateOrganisation(orgId, name, website, emailHash)` lets an org admin refresh the profile of an active organisation.

Signers are Ed25519 public keys stored as `bytes32`. They are append-only: `addOrganisationSigner` adds one, `markOrgSignerBreached` flags a compromised key permanently, and `organisationSignersOf` returns the full list to controllers only. `orgSignerExists` reports `None`, `Active` or `Breached`.

## Organisation status

`OrgStatus` is `None`, `Active` or `Archived`.

- `None` is never a valid target.
- `setOrganisationStatus(orgId, Active|Archived)` is `DEFAULT_ADMIN_ROLE` only.
- `archiveOrganisation(orgId)` is a convenience wrapper for setting `Archived`.
- An archived organisation can be reactivated by setting it back to `Active`.

Archived organisations are read-only for growth: no new signers or role grants. Revocation, breach marking and role unlocking remain available so an organisation can be wound down. Code release also stays available.

`setOrganisationVerificationFlag` is also `DEFAULT_ADMIN_ROLE` only.

## Sentinel model

The system design has two independent systems outside the organisation and the Clue Core: the **Validators** (check and validate code roots) and the **Blockchain Event Manager** (receives blockchain event messages and publishes them). Both are registered in one record type, the **Sentinel**, told apart by a `uint8 kind`.

| `kind` | Value | Independent system |
| --- | --- | --- |
| `ClueSentinelKinds.VALIDATOR` | `1` | Validator |
| `ClueSentinelKinds.EVENTS_MANAGER` | `2` | Blockchain Event Manager |
| `ClueSentinelKinds.BOTH` | `3` | Both |

`kind` is a two-bit mask (bit 0 Validator, bit 1 Events Manager, `BOTH = 1 | 2`), so a check is `kind & 1` or `kind & 2`. `0` and values above `3` are rejected with `InvalidSentinelKind`. The `ClueSentinelKinds` library provides `isValid`, `isValidator` and `isEventsManager`. The kind is fixed when the sentinel registers and cannot be changed afterwards; to change it, resolve the sentinel and register a new one.

Registration is open and the caller becomes the sentinel's account and authorizer. Each sentinel stores a `signer` (`bytes32`, e.g. an Ed25519 public key), an off-chain `emailHash` and its immutable `kind`.

| Function | Access | Purpose |
| --- | --- | --- |
| `registerSentinel(name, description, kind, signer, emailHash, account)` | anyone, `account == msg.sender` | Register a sentinel; ids are incremental |
| `updateSentinel(sentinelId, name, description, signer, emailHash)` | sentinel account | Update the profile, signer and email hash |
| `setSentinelSigner(sentinelId, signer)` | sentinel account | Rotate the signing key |
| `setSentinelActive(sentinelId, active)` | sentinel account | Enable or disable a sentinel |
| `transferSentinelAccount(sentinelId, newAccount)` | sentinel account | Move ownership to another account |
| `resolveSentinel(sentinelId)` | contract `authorizer` | Permanently remove a sentinel with no links or pending requests |
| `transferAuthorizer(newAuthorizer)` | contract `authorizer` | Transfer the deletion authority |

Names are 3–32 bytes, start with a letter and contain only lowercase `a-z`, `0-9`, `.`, `_` and `-`. They are globally unique; the caller must normalize before submitting. `signer` must be non-zero and globally unique, so one signing key identifies one sentinel. `emailHash` is the off-chain hash of the sentinel's email and is stored as-is.

Views: `totalSentinel`, `sentinelOf`, `sentinelIdByAccount`, `sentinelIdByName`, `sentinelIdBySigner`, `isSentinelActive` and `listSentinels`.

### Code links

Every Provider Code keeps its own set of linked sentinels. Linking is a two-step handshake:

| Function | Access | Purpose |
| --- | --- | --- |
| `requestSentinelLink(code, orgId, sentinel, kind, message)` | organisation admin (`ORG_ADMIN_ROLE`) | Ask `sentinel` (an address) to serve `code` as `kind` (1 Validator, 2 Events Manager, 3 Both); `message` is capped at 256 bytes |
| `acceptSentinelLink(code)` | the sentinel account (`msg.sender`) | Accept its pending request for `code` |
| `deleteSentinelLinkRequest(code)` | the sentinel account | Decline its pending request for `code` |
| `unlinkSentinel(code, sentinelId)` | sentinel account, linked org admin or contract `authorizer` | Remove an existing link |
| `clearCodeSentinelLinks(code)` | contract `authorizer` | Remove every link and pending request for `code` |

The request records the requesting organisation, so a link can be traced back to the organisation that asked for it. A sentinel can be linked to many codes; a code can have several sentinels. A sentinel cannot be resolved while it is still linked or has pending requests. The code-to-organisation binding itself lives in `ClueCode`, so the sentinel should verify it before accepting. Requests can only be created by an `Active` organisation.

The request carries a `kind` saying in which capacity the organisation wants the sentinel to serve that code. `kind` must be 1, 2 or 3 and must be covered by the sentinel's kind: a Validator-only sentinel (1) can be asked for 1 but not for 2 or 3 (`SentinelKindMismatch`). The sentinel's kind is fixed at registration, and acceptance re-checks the request against it. The accepted kind is stored with the link and cannot be changed in place; unlink and request again to change it. A code can therefore use a `BOTH` sentinel as a Validator only, as an Events Manager only, or as both.

Views for links: `sentinelLinkCount`, `linkedSentinelsOf(code)`, `linkedCodesOf(sentinelId)`, `isCodeSentinel(code, sentinelId)`, `isSentinelLinked(code)` (uses `msg.sender`), `sentinelLinkRequestsOf(sentinel)` and `mySentinelLinkRequests()` (uses `msg.sender`). Both request views have a paginated overload taking `(offset, limit)`. `myLinkedCodes()` lists the accepted codes of the caller's sentinel.

`clearCodeSentinelLinks` is the cleanup path when a code is released or re-vaulted into a different organisation; the contract authorizer can also `unlinkSentinel` a single link.

### Authorizing NATS subjects

The Clue Authenticator issues NATS JWTs. A link is what entitles a sentinel to subjects for a code, and `kind` selects which subjects. Two views serve the authenticator:

| View | Returns |
| --- | --- |
| `sentinelKindOnCode(code, sentinelId)` | The effective kind on `code`: `0` unless the sentinel is linked to `code` **and** active, otherwise the kind the link was accepted with, which is always a subset of the sentinel's immutable kind |
| `activeLinkedSentinelsOf(code, kindMask)` | Ids of the active sentinels linked to `code` whose effective kind includes any bit of `kindMask` (`1` validators, `2` events managers, `3` either) |

A non-zero `sentinelKindOnCode` means the authenticator may issue permissions for that code; checks on the result (`& 1`, `& 2`) pick the validator and events-manager subjects. A sentinel's kind is fixed at registration, so existing links cannot gain or lose capabilities through a kind change; unlink and request again to change a link's kind. To resolve a connecting client, look up its key with `sentinelIdBySigner` first. `linkedSentinelsOf(code)` still returns every linked sentinel regardless of status or kind, so use the `active` view for anything that gates access or counts a quorum.

Deactivating a sentinel or unlinking it changes these views immediately. Already-issued JWTs are not revoked by the chain, so the authenticator should use short JWT lifetimes and re-check before refresh.

EIP-712 validator approvals are still assembled separately.

## Authority used by ClueCode

`ClueCode` stores this contract's address and calls two views when codes are vaulted or released:

| Operation | Checks |
| --- | --- |
| `ClueCode.vaultCode(code, orgId)` | organisation exists and is `Active`; caller holds `ORG_UPDATER_ROLE` |
| `ClueCode.releaseVaultCode(code)` | caller holds `ORG_CONTROLLER_ROLE` in the holding organisation |

Vaulting additionally requires the caller to own the Provider Code and to have approved `ClueCode` with standard ERC-721 approval. `ClueEntities` never holds the NFT and has no treasury functions of its own.

## ERC-165

`supportsInterface` reports:

- `type(IClueOrganisation).interfaceId`
- `type(IClueSentinel).interfaceId`
- the OpenZeppelin access-control interfaces via `AccessControlDefaultAdminRules`

`IClueEntities` declares no functions of its own, so its own ERC-165 id is zero. Check the two parent interfaces individually.

## Build outputs

`make compile-entities` writes the ABI to `out/abi/ClueEntities.abi` and the bytecode to `out/bin/ClueEntities.bin`. `make bindings-entities` generates Go bindings at `out/go/entities/ClueEntities.go` (package `entities`, type `ClueEntities`).
