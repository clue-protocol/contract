# Directory Structure: `.`

> **Generated:** 2026-12-05 23:53:49 | **Directories:** 28 | **Files:** 68

```txt
contract/
|---- examples/
|       |---- multisig/
|               |---- main.go
|---- out/
|       |---- abi/
|       |       |---- ClueCode.abi
|       |       |---- ClueEntities.abi
|       |       |---- ClueRegistry.abi
|       |---- bin/
|       |       |---- ClueCode.bin
|       |       |---- ClueEntities.bin
|       |       |---- ClueRegistry.bin
|       |---- go/
|               |---- code/
|               |       |---- ClueCode.go
|               |---- entities/
|               |       |---- ClueEntities.go
|               |---- registry/
|                       |---- ClueRegistry.go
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
|       |---- registry/
|       |       |---- ClueAccounts.sol
|       |       |---- ClueChainNetwork.sol
|       |       |---- ClueProvider.sol
|       |       |---- ClueRegistry.sol
|       |       |---- IClueRegistry.sol
|       |       |---- README.md
|       |       |---- SerialMapper.sol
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
|       |---- deploy_files/
|       |       |---- out_36f61166.json
|       |       |---- out_44c38759.json
|       |---- smt/
|       |       |---- smt.go
|       |---- code_test.go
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
