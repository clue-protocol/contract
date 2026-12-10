# ClueCode

`ClueCode.sol` is the Provider Code NFT. It owns token identity only: ownership,
grade, canonical form and lockable metadata.

Custody, organisation registration, provider-code status, the executor registry and
the vault live in `ClueTreasury`. `ClueCode` deliberately has no vault or status
logic and does not call into the Treasury.

## Minting

Minting is gated by the reusable `ClueConstrict` module rather than a role enum:

- The constructor registers the minimal Treasury minting interface under the constrict
  name `"Treasury"` (`type(IClueTreasuryMinter).interfaceId`).
- `mint` and `mintBatch` require the caller to hold that constrict role.
- The owner grants the role with `grantConstrictRole` and can revoke it with
  `revokeConstrictRole`.
- `lockConstrict` permanently disables both grant and revoke in one one-way step. It
  does not remove existing grants, so a Treasury wired in before the lock keeps minting.

`ClueConstrict` verifies ERC-165 support on grant, so the Treasury must report
`supportsInterface(type(IClueTreasuryMinter).interfaceId)`. Basing the binding on the
minimal minting surface lets the wider treasury interface evolve without redeploying
`ClueCode`.

### Deployment wiring

```txt
1. Deploy ClueCode(owner, initialBaseURI)
2. Deploy ClueTreasury(owner, clueCode)
3. code.grantConstrictRole("Treasury", treasury)
4. code.lockConstrict()        // optional, but makes the minter immutable
```

If the lock is engaged before step 3, the Treasury can never be granted the role.
There is no unlock.

## Administration

`ClueCode` uses OpenZeppelin `Ownable`. The owner is the only account that can:

- grant/revoke constrict roles and lock the constrict surface;
- batch-set metadata with `setCodesMeta`;
- set the fallback base URI, freeze one code and freeze all metadata.

Minting is not owner-gated: only the `"Treasury"` constrict role can mint.

## Metadata

Metadata is stored on-chain as a `Metadata` record:

```solidity
struct Metadata {
    string name;
    string description;
    string image;
    string externalUrl;
    Trait[] traits;
}
```

`setCodesMeta(uint32[] codes, Metadata[] meta)` is the only metadata writer. It
batch-sets one record per code: `codes[i]` receives `meta[i]`. The arrays must have
the same length, and every code must be minted and writable.

`metadataOf(code)` returns the raw record. There is no on-chain JSON builder.

`tokenURI(tokenId)` is a traditional token URI: `baseURI + canonical(code)`. It
returns an empty string when no base URI is configured.

## API

| Function | Access | Purpose |
| --- | --- | --- |
| `mint(to, code)` | `"Treasury"` constrict role | Mint one valid code |
| `mintBatch(to, codes)` | `"Treasury"` constrict role | Mint several valid codes |
| `gradeOf(code)` | anyone | Revert unless valid, otherwise return `S`, `A` or `B` |
| `canonical(code)` | anyone | Zero-padded canonical code string |
| `isValidCode(code)` | anyone | Grade lookup without reverting |
| `isMinted(code)` | anyone | True once the token exists |
| `setCodesMeta(codes, meta)` | owner | Batch-set one metadata record per code |
| `setBaseURI` / `freezeCode` / `freezeMetadata` | owner | Metadata administration |
| `metadataOf(code)` | anyone | Raw stored metadata struct |
| `hasMetadata(code)` | anyone | True once a metadata record has been stored |
| `tokenURI(code)` | anyone | `baseURI + canonical(code)` |
| `grantConstrictRole` / `revokeConstrictRole` | owner | Manage the minting role |
| `lockConstrict` | owner | Permanently disable grant and revoke |

## Files

| File | Purpose |
| --- | --- |
| `ClueCode.sol` | ERC-721 implementation with constrict-gated minting |
| `IClueCode.sol` | NFT interface, grade, metadata types, events and errors |

## Notes

- Codes are valid in `1..99` (grade `S`), `100..999` (grade `A`) and
  `10000..99999` (grade `B`).
- `MAX_SUPPLY` is exposed for clients and metadata range events; minting is bounded by
  the valid code ranges rather than a separate counter check.
