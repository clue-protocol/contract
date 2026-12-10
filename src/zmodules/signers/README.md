# ClueSigners

`ClueSigners.sol` is the signer module. It owns the append-only set of Ed25519
public keys registered for an organisation and the permanent breached flag per key.

It is an abstract base: one deployment owns one signer set, so the module is not keyed
by an organisation id. The inheriting organisation contract supplies status and role
checks through three internal hooks.

| Hook | Purpose |
| --- | --- |
| `_requireActiveOrg()` | Revert unless the organisation is `Active` |
| `_requireOrgAdminRole(account)` | Revert unless `account` is an organisation admin |
| `_requireOrgControllerRole(account)` | Revert unless `account` is an organisation controller |

The module is inherited by `ClueOrganisation`, which implements the hooks.
`IClueOrganisation` extends `IClueSigners`, so the signer surface is part of the
organisation interface while its code and declarations live here.

## Behaviour

Signers are `bytes32` Ed25519 public keys. They are append-only: a signer can be added and
permanently marked breached, but never removed.

| Function | Access | Purpose |
| --- | --- | --- |
| `addSigner(signer)` | organisation admin, active organisation | Append a non-zero signer |
| `markSignerBreached(signer)` | organisation admin | Permanently flag a registered signer as compromised |
| `signersOf()` | organisation controller | Return the full signer list |
| `signerCount()` | organisation controller | Return the number of signers |
| `signerAt(index)` | organisation controller | Return one signer by index |
| `signersPage(offset, limit)` | organisation controller | Return a page of signers |
| `signerExists(signer)` | anyone | Report `None`, `Active` or `Breached` |

The initial signer is passed to the `ClueOrganisation` constructor and stored without
emitting `SignerAdded`; the `OrganisationCreated` event already carries it.

## Files

| File | Purpose |
| --- | --- |
| `ClueSigners.sol` | Abstract signer storage, views and mutations |
| `IClueSigners.sol` | Signer interface, enum, events and errors |
