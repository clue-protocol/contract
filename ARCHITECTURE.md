<p align="center">
  <img src="assets/architecture.png" alt="Clue Protocol contract architecture" width="662">
</p>

# Clue Protocol Architecture

This document describes how the deployable contracts fit together and where each piece of state lives. Contract APIs and internal state machines are documented in the individual module READMEs.

## Design boundaries

- **ClueCode** owns token identity only: ownership, grade, canonical form and metadata. It holds no custody or lifecycle state.
- **ClueTreasury** is the control plane: organisation ids, NFT custody, code status, approved networks, Route/Static links and executors.
- **ClueOrganisation** is the per-organisation facade: profile, roles, signers, upload commitments and the registration wrappers that call the treasury.
- **ClueRegistry** is the confirmed update store: current chain records and a bounded version history. It does not hold custody.
- **EXECUTOR** is an authorised off-chain operator, not a deployed contract in this repository.

## Contract map

| Contract | Responsibility | Documentation |
| --- | --- | --- |
| **ClueCode** | ERC-721 Provider Code NFT: ownership, grade, canonical form and metadata | [README](src/code/README.md) |
| **ClueTreasury** | Organisation ids, vault, code lifecycle, networks, links and executors | [README](src/treasury/README.md) |
| **ClueOrganisation** | One organisation's record, roles, signers, uploads and registration wrappers | [README](src/organisation/README.md) |
| **ClueRegistry** | Confirmed Provider Code updates and bounded version history | [README](src/registry/README.md) |

## State ownership

| State | Source of truth |
| --- | --- |
| Provider Code ownership, grade, canonical form and metadata | `ClueCode` |
| Organisation ids, custody, code status, links, networks and executors | `ClueTreasury` |
| Organisation profile, roles, signers and upload commitments | `ClueOrganisation` |
| Confirmed chain records and retained history | `ClueRegistry` |

## Interaction model

The diagram shows the main components and data flows. The table below lists the concrete call directions in the current contracts.

| Flow | Direction | Description |
| --- | --- | --- |
| Minting and custody | `ClueTreasury` → `ClueCode` | The treasury mints Provider Codes, reads ownership and grade, and moves NFTs into and out of custody. |
| Registration and links | `ClueOrganisation` → `ClueTreasury` | The organisation records human-readable details, then forwards checksums, networks and link requests to the treasury. |
| Authorisation | `ClueTreasury` → `ClueOrganisation` | The treasury checks ERC-165 support and organisation roles before accepting registration calls. |
| Confirmed updates | `EXECUTOR` → `ClueRegistry` | An authorised executor submits confirmed updates to the registry. |
| Code-state reads | `ClueRegistry` → `ClueTreasury` | The registry reads ownership, type, status, the organisation address and linked Statics, and activates a code on its first confirmed record. |
| Signer validation | `ClueRegistry` → `ClueOrganisation` | The registry verifies the organisation signer referenced by an update. |
| Archival | `ClueOrganisation` → `ClueTreasury` | An organisation admin archives a code through the treasury. Archiving a Route does not cascade to its linked Statics. |

> `ClueRegistry.updateStatic` and `updateRoute` are temporarily `onlyOwner`. The executor write gate is part of the deferred registry work described in the [registry README](src/registry/README.md).

## Deployment wiring

Deploy `ClueCode`, `ClueTreasury`, `ClueRegistry` and one `ClueOrganisation` per organisation. After deployment:

```solidity
clueCode.grantConstrictRole("Treasury", treasury);
treasury.grantRole(treasury.REGISTRY_ROLE(), registry);
```

See the [root README](README.md#deployment) for constructor arguments and deployment order.

## Related documentation

- [ClueCode](src/code/README.md) — token model, minting, metadata and deployment wiring.
- [ClueTreasury](src/treasury/README.md) — organisation ids, vault, code lifecycle, links, networks and executors.
- [ClueOrganisation](src/organisation/README.md) — organisation record, roles, signers and provider registration.
- [ClueRegistry](src/registry/README.md) — update types, validation, retained history and deferred work.
