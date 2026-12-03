# ClueCode

`ClueCode.sol` is the ERC-721 contract representing ownership of a **Provider Code**, the numeric prefix of every Clue ID (for example `27` in `27-1234567890`).

`ClueCode` is the whole `src/code` deployable contract. It inherits [`ClueTreasury.sol`](ClueTreasury.sol), so ownership, metadata, vault custody and code status live together. Organisation records, roles, sentinels and signers are the separate [`../entities/ClueEntities.sol`](../entities/ClueEntities.sol) contract; `ClueCode` queries it for vault and release authority.

Capacity, zones, links, partitions and versions live in `ClueRegistry`.

> Reference implementation, **not audited**.

## Token model

The ERC-721 `tokenId` is the Provider Code read as an integer. Grades are set by digit length, so the ranges never overlap and grade is read directly from the id.

| Grade | Enum | Digits | Range | Supply | Canonical width |
| --- | --- | --- | --- | --- | --- |
| S | 1 | 2 | 01–99 | 99 | 2 |
| A | 2 | 3 | 100–999 | 900 | 3 |
| B | 3 | 5 | 10000–99999 | 90,000 | 5 |

Total supply is **90,999**. Zero, `1000–9999` and anything above `99999` are invalid and can never be minted. Enum value `0` (`None`) marks an invalid code.

**Canonical form.** A code is written at the fixed width of its grade: `02` is valid, `2` is not. The Damm check digit is computed over the provider code plus the nine-digit serial, so a leading-zero ambiguity would give different results in different clients. `canonical()` is the single source of truth for Solidity, Go and TypeScript.

## Interface

`IClueCode.sol` declares the NFT surface and `IClueTreasury.sol` declares vault/status. `supportsInterface` reports `type(IClueCode).interfaceId`, `type(IClueTreasury).interfaceId` and ERC-4906 (`0x49064906`).

The old combined `IClueProviderCode` interface has been removed. New code imports `IClueCode`, `IClueOrganisation` or `IClueTreasury` directly.

| Function | Access | Purpose |
| --- | --- | --- |
| `gradeOf(code)` | public view | Grade, or reverts `InvalidProviderCode(code)` |
| `isValidCode(code)` | public view | True if the code is in a valid range |
| `canonical(code)` | public view | Zero-padded string, e.g. `"02"` |
| `isMinted(code)` | public view | True once the token exists |
| `mint`, `mintBatch`, `mintWithMetadata` | `MINTER_ROLE` | Mint codes, optionally with metadata |
| `totalMinted()`, `MAX_SUPPLY()` | public view | Supply counters |
| `setMetadata`, `setMetadataBatch`, `clearMetadata` | `METADATA_ROLE` | Change stored metadata of minted codes |
| `setBaseURI` | `METADATA_ROLE` | Change the fallback base URI |
| `freezeCode`, `freezeMetadata` | `METADATA_ROLE` | Permanently lock metadata (`freezeCode` requires a minted code) |
| `metadata`, `metadataOf`, `hasMetadata`, `tokenURI` | public view | Read metadata |
| `beginDefaultAdminTransfer`, `acceptDefaultAdminTransfer`, `grantRole`, `revokeRole`, `renounceRole` | admin / role admin | OpenZeppelin access control |
| Standard ERC-721 | public | `ownerOf`, `balanceOf`, `approve`, `setApprovalForAll`, `transferFrom`, `safeTransferFrom` |

Errors and events for the metadata surface are declared in `IClueCode`.

## Treasury

`ClueTreasury` adds custody and code lifecycle to the same contract:

| Function | Access | Purpose |
| --- | --- | --- |
| `vaultCode(code, orgId)` | token owner + active org + `ORG_UPDATER_ROLE` | Transfer an approved code into custody |
| `releaseVaultCode(code)` | `ORG_CONTROLLER_ROLE` in the holding org | Return a `Stateless` code to `msg.sender` |
| `setCodeStatus(code, status)` | constrict role for `IClueRegistry` | Move `Stateless → Active/Archived` or `Active → Archived` |
| `grantConstrictRole(interfaceId, account)` | `DEFAULT_ADMIN_ROLE` | Grant a sibling contract the code-status role |
| `revokeConstrictRole(interfaceId, account)` | `DEFAULT_ADMIN_ROLE` | Revoke a sibling contract's code-status role |
| `codeOrg(code)`, `codeStatus(code)`, `organisationVaultCodes(orgId)`, `allVaultCodes()` | public view | Custody and lifecycle state; `allVaultCodes` returns every vaulted code plus the total |

Vaulting uses standard ERC-721 approval: the owner approves `ClueCode`, then calls `vaultCode`. The receiver callback accepts the NFT only during that transfer. `Open → Stateless` happens on vault; `Stateless → Open` happens on release. `Archived` is terminal.

`allVaultCodes()` returns every code currently held by `ClueCode` regardless of status; `organisationVaultCodes(orgId)` narrows that to one organisation. Both use swap-and-pop on release, so their order is not stable.

## Metadata model

- Each code may have stored metadata: name, description, image, external URL and extra traits. Metadata can only be written for a minted code.
- `tokenURI` prefers the stored JSON when present. A code without stored metadata falls back to `baseURI + canonical(code)` when a base URI is set, otherwise to generated on-chain JSON.
- Grade and digits are derived from the token id. The generated JSON is compact: `{"name":…,"description":…,"image":…,"url":…,"attributes":{"grade":"S","digits":2,"traits":[["key","value"],…]}}`; optional fields are omitted when empty.
- `freezeCode(code)` locks one code; `freezeMetadata()` locks every code and the base URI. Both are permanent.
- `setBaseURI` emits `BatchMetadataUpdate(1, MAX_SUPPLY)` so indexers can refresh existing tokens.

## Access control

| Role / capability | Holder | Can do |
| --- | --- | --- |
| `DEFAULT_ADMIN_ROLE` | multisig | Grant/revoke roles. Two-step delayed admin transfer |
| `MINTER_ROLE` | genesis distributor | `mint`, `mintBatch`, `mintWithMetadata` |
| `METADATA_ROLE` | metadata operator | Set/clear metadata, set base URI, freeze metadata |
| Constrict role for `IClueRegistry` | granted sibling | `setCodeStatus` |

Organisation roles live on `ClueEntities`; `ClueCode` reads them when vaulting or releasing. See [`../entities/README.md`](../entities/README.md).

## Genesis and lock-down

1. Deploy `ClueEntities` with the multisig admin and admin delay.
2. Deploy `ClueCode` with the entities address, the same admin/delay, the distributor as minter and an initial base URI.
3. Mint all 99 + 900 + 90,000 codes in batches.
4. Verify `totalMinted() == 90999` and spot-check `ownerOf` and `canonical`.
5. Distribute codes with ordinary ERC-721 transfers, or hold them for sale.
6. Renounce roles when done:
   - minter: `renounceRole(MINTER_ROLE, minter)`;
   - metadata operator: `renounceRole(METADATA_ROLE, account)`;
   - admin: `beginDefaultAdminTransfer(address(0))`, wait out the delay, then `renounceRole(DEFAULT_ADMIN_ROLE, admin)`.
7. Confirm no role holder can mint or change metadata.

Renouncing `MINTER_ROLE` alone is not enough, because the admin could grant it again. `acceptDefaultAdminTransfer` cannot hand the admin role to the zero address; the delayed `renounceRole` above is the correct path.

## Interaction with ClueEntities

- Vaulting happens on `ClueCode.vaultCode(code, orgId)`. The token owner must approve `ClueCode`, hold `ORG_UPDATER_ROLE` in an active organisation, and still own the token.
- Releasing happens on `ClueCode.releaseVaultCode(code)`. The caller must hold `ORG_CONTROLLER_ROLE` in the organisation that holds the code, and the token is returned to `msg.sender`.
- Code status is written only by `ClueCode.setCodeStatus`, gated by `ClueConstrict`.
- `ClueCode` stores the `ClueEntities` address as an immutable and calls `organisationOf`/`hasOrgRole` for authority. It never writes organisation or validator state.

## Test vectors

These are shared with the Go backend and TypeScript clients and must give identical results everywhere.

| Input | Result |
| --- | --- |
| `2` | Valid, canonical `02`, Grade S |
| `"2"` as a string | Rejected: not canonical (off-chain clients) |
| `99` | Valid, `99`, Grade S |
| `100` / `999` | Valid, Grade A |
| `1000`–`9999` | Rejected: no four-digit grade |
| `10000` / `99999` | Valid, Grade B |
| `0` and `100000` | Rejected |

Hardhat tests are still to be added under `../../test/`. The Go integration suite in `../../tests/` covers deployment and the NFT flows.

## Build outputs

`make compile-code` writes the ABI to `out/abi/ClueCode.abi` and the bytecode to `out/bin/ClueCode.bin` (hex, no `0x`). `make bindings-code` generates Go bindings at `out/go/code/ClueCode.go` (package `code`, type `ClueCode`).

## Open items

- Hardhat tests for grade/canonical, metadata freeze and ERC-165.
- Final metadata image strategy. With `viaIR` and optimizer `runs: 50`, `ClueCode` deploys at about 20,550 bytes, `ClueEntities` at about 20,870 bytes and `ClueRegistry` at about 4,500 bytes, all under the 24,576-byte EIP-170 limit.
- Maximum batch size on the chosen L2.
- Royalties (ERC-2981). The default is none.
- Audit scope and timing.
