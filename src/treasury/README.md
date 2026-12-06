# ClueTreasury

`ClueTreasury.sol` is the control plane for Provider Codes. It is the sole authority
for organisation ids, the vault for vaulted Provider Code NFTs, the owner of Provider
Code lifecycle status, and the registry of approved executors.

`ClueCode` registers `type(IClueTreasury).interfaceId` as the constrict type named
`"Treasury"`. The treasury reports support for that interface, so the `ClueCode` owner
grants it the `"Treasury"` constrict role and the treasury becomes the only address
allowed to mint Provider Codes.

## Roles

The treasury uses OpenZeppelin `AccessControl`, not `Ownable`:

| Role | Power |
| --- | --- |
| `DEFAULT_ADMIN_ROLE` | manages `DELEGATOR_ROLE` membership |
| `DELEGATOR_ROLE` | grants/revokes `MINTER_ROLE` and `EXECUTOR_MANAGER_ROLE` |
| `MINTER_ROLE` | `mint` / `mintBatch` |
| `EXECUTOR_MANAGER_ROLE` | `approveExecutor` / `revokeExecutor` |

`DELEGATOR_ROLE` is installed as the admin of `MINTER_ROLE` and
`EXECUTOR_MANAGER_ROLE`, so a delegator can assign those two roles and nothing else.
It cannot grant `DEFAULT_ADMIN_ROLE` or `DELEGATOR_ROLE`, mint, or manage executors.
`DEFAULT_ADMIN_ROLE` remains the admin of `DELEGATOR_ROLE`.

The constructor grants all four roles to `initialAdmin`.

## Organisation ids

Ids are generated on first registration and start at `1`:

- `organisationId(address organisation)` — the id, or `0` when unregistered
- `organisationAddress(uint64 orgId)` — the reverse lookup
- `organisationCount()` — the number of organisations registered; ids run `1..count`

`ClueOrganisation` stores no id of its own; this contract is the only place that maps an
address to an id. An id survives code withdrawal, so a later code can reuse it.

## Vaulting and registration

```solidity
function vaultCodeAndRegister(uint32 code, address organisation)
    external
    returns (uint64 orgId);
```

The caller must:

1. own `code` (and have approved the treasury for it), and
2. hold `ORG_CONTROLLER_ROLE` on `organisation`, which must be an `Active`
   `ClueOrganisation` that reports support for `IClueOrganisation` via ERC-165.

On the first successful call for an organisation the treasury assigns a new id, stores
it in both directions and emits `OrganisationRegistered`. Every call associates the code
with the organisation, indexes it in the vault, emits `CodeVaulted`, moves the code to
`Stateless` and pulls the NFT into treasury custody through a standard `safeTransferFrom`.

A code can be vaulted once: a second attempt reverts with `CodeAlreadyVaulted`.

Reads:

- `codeOrg(code)` — the id holding `code`, or `0`
- `codeStatus(code)` — the lifecycle status
- `organisationVaultCodes(orgId)` — every code vaulted for an organisation
- `allVaultCodes()` — every code vaulted, plus the total count

The treasury only accepts the NFT during the in-progress vault transfer. Any other
`onERC721Received` call reverts with `InvalidERC721Sender`.

## Withdraw

```solidity
function withdrawCode(uint32 code) external;
```

A controller of the organisation that holds `code` may withdraw it while it is
`Stateless`. The call deletes the vault entry, removes the code from both listings, sets
it back to `Open` and transfers the NFT to the caller. Archived organisations may still
withdraw, so they can be wound down. `Active` and `Archived` codes are not withdrawable.

## Code status

```solidity
enum CodeStatus { Open, Stateless, Active, Archived }
```

- `vaultCodeAndRegister`: `Open -> Stateless`
- `setCodeStatus` (approved executor only): `Stateless -> Active | Archived`, then
  `Active -> Archived`
- `withdrawCode`: `Stateless -> Open`
- `Archived` is terminal; `Open` is reachable only through vault/withdraw
- Writing the same status again is accepted and emits nothing
- `setCodeStatus` cannot target `Open` (`CannotSetOpenViaStatus`) or an unvaulted code
  (`CodeNotVaulted`)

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
  requires non-zero `account` and `ed25519Key` plus a globally unique key
- `revokeExecutor(address)` — `EXECUTOR_MANAGER_ROLE`; removes the record
- `executorOf(address)`, `executorByKey(bytes32)`, `isExecutor(address)` — reads

Only approved executors can call `setCodeStatus`. The Ed25519 key is not interpreted
on-chain; it is published for the Clue Authenticator and the future `ClueRegistry` to
verify executor-signed payloads. The ECDSA `account` is the on-chain caller.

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

`ClueCode` binds the `"Treasury"` name to `type(IClueTreasury).interfaceId` in its
constructor. Changing the `IClueTreasury` surface changes the id, so redeploy `ClueCode`
and re-grant the treasury whenever that interface changes.

## Files

| File | Purpose |
| --- | --- |
| `ClueTreasury.sol` | Organisation ids, vault, code status, executor registry and minting |
| `IClueTreasury.sol` | Interface, types, events and errors |
