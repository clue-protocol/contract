<p align="center">
  <img src="assets/logo.png" alt="Clue Protocol logo" width="220">
</p>

<h1 align="center">Clue Protocol Smart Contracts</h1>

<p align="center">
  <a href="https://github.com/clue-protocol/contract">
    <img src="https://img.shields.io/badge/GitHub-clue--protocol%2Fcontract-181717?logo=github&logoColor=white" alt="GitHub repository">
  </a>
<<<<<<< HEAD
  <img src="https://img.shields.io/badge/License-BSD--3--Clause-blue" alt="License: BSD 3-Clause">
=======
  <img src="https://img.shields.io/badge/License-BSD_3--Clause-blue" alt="License: BSD 3-Clause">
>>>>>>> 1609171 (contract: LICENSE BSD 3-Clause)
  <img src="https://img.shields.io/badge/Solidity-0.8.24-363636?logo=solidity&logoColor=white" alt="Solidity 0.8.24">
  <img src="https://img.shields.io/badge/Go-1.25.6-00ADD8?logo=go&logoColor=white" alt="Go 1.25.6">
  <img src="https://img.shields.io/badge/Version-1.3.0--beta-blue" alt="Version 1.3.0-beta">
  <img src="https://img.shields.io/badge/Audit-Not%20audited-critical" alt="Audit: not audited">
</p>

Smart contracts for the **Clue Protocol** (Crypto Identification Secure Protocol, CISP): an identity layer for digital finance anchored on an EVM Layer 2.

> Reference implementation. **Not audited.** Do not deploy to mainnet before an independent audit.

## Contracts

| Contract | Responsibility | Source | Docs |
| --- | --- | --- | --- |
| **ClueCode** | ERC-721 Provider Code NFT: ownership, grade, canonical form and metadata | `src/code/ClueCode.sol` | [README](src/code/README.md) |
| **ClueTreasury** | Control plane: organisation ids, custody, code status, executors and minting | `src/treasury/ClueTreasury.sol` | [README](src/treasury/README.md) |
| **ClueOrganisation** | Per-organisation record, roles, signers, upload commitments and registration wrappers | `src/organisation/ClueOrganisation.sol` | [README](src/organisation/README.md) |
| **ClueRegistry** | Confirmed Provider Code updates with bounded version history | `src/registry/ClueRegistry.sol` | [README](src/registry/README.md) |

`ClueCode` owns token identity only. `ClueTreasury` holds custody, organisation ids, lifecycle status and executors. Each `ClueOrganisation` is the organisation-facing facade that records details and forwards registration to the treasury. `ClueRegistry` stores confirmed updates produced from organisation-signed data.

See [ARCHITECTURE.md](ARCHITECTURE.md) for the system diagram, state ownership and contract interactions.

## Quick start

### Requirements

- Node.js 18+ and npm
- GNU Make
- Go 1.25+ for the test suite
- `solc` >= 0.8.20 for the SMT verifier tests
- Optional: [`abigen`](https://geth.ethereum.org/docs/tools/abigen) from go-ethereum, for Go bindings

### Build

```sh
make init

make compile-code
make compile-treasury
make compile-organisation
make compile-registry

make bindings-code
make bindings-treasury
make bindings-organisation
make bindings-registry

make test
```

Per-group builds use temporary Hardhat configs and keep cache, artifacts and typechain output under `.hardhat-home/`. Set `EVM_VERSION` (default `paris`) to match the target L2, for example `EVM_VERSION=cancun make compile-code`. The Go bindings targets recompile their group before generating output.

## Testing

The Go suite under `tests/` is the SMT verifier parity suite. It compiles `tests/contracts/SMTVerifierHarness.sol` with `solc` and compares `src/zlibs/SMTVerifier.sol` against the Go reference in `tests/smt` using a simulated backend. No RPC node or deployment is required.

```sh
make test           # run the suite
make test-compile   # compile the suite without running it
```

## Go bindings

Generated packages live under `out/go/` for the current contracts: `code`, `organisation`, `treasury` and `registry`. Regenerate them after a contract change with the matching `make bindings-<group>` target. The module path is `github.com/clue-protocol/contract`.

## Deployment

Deploy the contracts in this order:

1. **ClueCode** — `(initialOwner, initialURI)`.
2. **ClueTreasury** — `(initialAdmin, clueCodeAddress)`.
3. **ClueRegistry** — `(initialOwner, treasuryAddress)`.
4. **ClueOrganisation** — `(initialOwner, treasury, name, website, emailHash, signer)`, one per organisation.

After deployment, complete the wiring:

```solidity
clueCode.grantConstrictRole("Treasury", treasury);
treasury.grantRole(treasury.REGISTRY_ROLE(), registry);
```

Provider registration is performed through `ClueOrganisation`; see the [organisation](src/organisation/README.md) and [treasury](src/treasury/README.md) READMEs for the registration and linking rules. `scripts/deploy.ts` targets the legacy contract set and is not used for these deployments.

### Genesis minting

```sh
CLUECODE=0x… BATCH=250 DISTRIBUTOR=0x… RENOUNCE_MINTER=1 \
  npx hardhat run scripts/genesis.ts --network <network>
```

`genesis.ts` mints all 90,999 codes, verifies total supply and a few canonical forms, and optionally renounces `MINTER_ROLE`. Benchmark `BATCH` against the target L2's block gas limit, and keep deployment keys out of the repository.

## Design principles

- **Ownership is an on-chain asset.** A Provider Code is a token, not a permission granted by the Foundation.
- **Separate deployables.** Each contract owns one concern and exposes a narrow interface to the others.
- **Metadata is configurable but lockable.** Metadata can be updated by the owner and frozen permanently.
- **No silent key transfer.** Owning a code gives no signing authority.
- **One canonical form.** Every code has one decimal representation shared by Solidity, Go and TypeScript.
- **No proxies.** Contracts are intended to be immutable once deployed.

## Current limitations

- The contracts are not audited.
- `ClueRegistry.updateStatic` and `updateRoute` are temporarily `onlyOwner`; the executor write gate and other deferred registry features are tracked in the [registry README](src/registry/README.md).
- The checked-in test suite covers SMT parity, not full end-to-end contract integration.

## License

BSD 3-Clause. See [LICENSE](LICENSE).
