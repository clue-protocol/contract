# Directory Structure: `.`

> **Generated:** 2026-12-07 00:17:41 | **Directories:** 34 | **Files:** 87

```txt
contract/
|---- examples/
|       |---- anchor/
|       |       |---- ClueMultiSig.sol
|       |       |---- ClueRegistry.sol
|       |       |---- ClueValidators.sol
|       |       |---- IClueAnchor.sol
|       |---- code/
|       |       |---- ClueCode.sol
|       |       |---- ClueTreasury.sol
|       |       |---- IClueCode.sol
|       |       |---- IClueTreasury.sol
|       |       |---- README.md
|       |---- entities/
|       |       |---- ClueEntities.sol
|       |       |---- ClueOrganisation.sol
|       |       |---- ClueSentinel.sol
|       |       |---- IClueEntities.sol
|       |       |---- IClueOrganisation.sol
|       |       |---- IClueSentinel.sol
|       |       |---- README.md
|       |---- multisig/
|       |       |---- main.go
|       |---- registry/
|               |---- ClueAccounts.sol
|               |---- ClueChainNetwork.sol
|               |---- ClueProvider.sol
|               |---- ClueRegistry.sol
|               |---- IClueRegistry.sol
|               |---- README.md
|               |---- SerialMapper.sol
|---- out/
|       |---- abi/
|       |       |---- ClueCode.abi
|       |       |---- ClueEntities.abi
|       |       |---- ClueOrganisation.abi
|       |       |---- ClueRegistry.abi
|       |       |---- ClueTreasury.abi
|       |---- bin/
|       |       |---- ClueCode.bin
|       |       |---- ClueEntities.bin
|       |       |---- ClueOrganisation.bin
|       |       |---- ClueRegistry.bin
|       |       |---- ClueTreasury.bin
|       |---- go/
|               |---- code/
|               |       |---- ClueCode.go
|               |---- entities/
|               |       |---- ClueEntities.go
|               |---- organisation/
|               |       |---- ClueOrganisation.go
|               |---- registry/
|               |       |---- ClueRegistry.go
|               |---- treasury/
|                       |---- ClueTreasury.go
|---- pkg/
|       |---- events/
|               |---- doc.go
|               |---- events.go
|               |---- events_test.go
|               |---- logger.go
|---- scripts/
|       |---- deploy.ts
|       |---- export-abi-bin.ts
|       |---- genesis.ts
|---- src/
|       |---- code/
|       |       |---- ClueCode.sol
|       |       |---- IClueCode.sol
|       |       |---- README.md
|       |---- organisation/
|       |       |---- ClueOrganisation.sol
|       |       |---- IClueOrganisation.sol
|       |       |---- README.md
|       |---- registry/
|       |       |---- ClueRegistry.sol
|       |       |---- IClueRegistry.sol
|       |       |---- README.md
|       |---- treasury/
|       |       |---- ClueTreasury.sol
|       |       |---- IClueTreasury.sol
|       |       |---- IClueTreasuryMinter.sol
|       |       |---- README.md
|       |---- zlibs/
|       |       |---- authorizers/
|       |       |       |---- ClueAuthorizer.sol
|       |       |---- constrict/
|       |       |       |---- ClueConstrict.sol
|       |       |       |---- IClueConstrict.sol
|       |       |---- SerialMapper.sol
|       |       |---- SMTVerifier.sol
|       |---- zmodules/
|               |---- authorizers/
|               |       |---- ClueAuthorizer.sol
|               |---- constrict/
|               |       |---- ClueConstrict.sol
|               |       |---- IClueConstrict.sol
|               |---- signers/
|                       |---- ClueSigners.sol
|                       |---- IClueSigners.sol
|                       |---- README.md
|---- tests/
|       |---- contracts/
|       |       |---- SMTVerifierHarness.sol
|       |---- smt/
|       |       |---- smt.go
|       |---- smt_verifier_test.go
|---- go.mod
|---- go.sum
|---- hardhat.config.ts
|---- LICENSE
|---- Makefile
|---- models.go
|---- package-lock.json
|---- package.json
|---- README.md
|---- tsconfig.json
|---- VERSION
```
