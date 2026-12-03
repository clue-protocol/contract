# Directory Structure: `.`

> **Generated:** 2026-12-03 03:00:53 | **Directories:** 22 | **Files:** 55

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
|       |       |---- SerialMapper.sol
|       |---- zlibs/
|               |---- authorizers/
|               |       |---- ClueAuthorizer.sol
|               |---- constrict/
|                       |---- ClueConstrict.sol
|                       |---- IClueConstrict.sol
|---- tests/
|       |---- deploy_files/
|       |       |---- out_36f61166.json
|       |       |---- out_44c38759.json
|       |---- code_test.go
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
