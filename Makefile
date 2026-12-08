# ============================================================
# ClueCode Smart Contracts — Makefile
# ============================================================
# Targets:
#   make help               – list all documented targets
#   make init               – install npm dependencies, create out/ dirs
#   make compile            – compile src/code, src/organisation, src/treasury, src/entities, src/anchor and src/registry
#   make compile-code       – compile only src/code (+ export ABI/bin)
#   make compile-organisation – compile only src/organisation (+ export ABI/bin)
#   make compile-treasury   – compile only src/treasury (+ export ABI/bin)
#   make compile-entities   – compile only src/entities (+ export ABI/bin)
#   make compile-anchor     – compile only src/anchor (+ export ABI/bin)
#   make compile-registry   – compile only src/registry (+ export ABI/bin)
#   make abi                – re-export ClueCode ABI/bin from existing artefacts
#   make abi-<group>        – export ABI/bin for code, organisation, treasury, entities, anchor or registry
#   make bindings           – generate Go bindings for code, organisation, treasury, entities and registry
#   make bindings-code      – generate out/go/code/ClueCode.go
#   make bindings-organisation – generate out/go/organisation/ClueOrganisation.go
#   make bindings-treasury  – generate out/go/treasury/ClueTreasury.go
#   make bindings-entities  – generate out/go/entities/ClueEntities.go
#   make bindings-registry  – generate out/go/registry/ClueRegistry.go
#   make go                 – alias for 'bindings'
#   make test               – alias for 'test-smt'
#   make test-smt           – run the SMT verifier parity suite (needs solc, no RPC)
#   make test-compile       – compile the Go test suite without running it
#   make clean              – remove generated build artefacts
#   make clean-abi          – remove out/abi
#   make clean-bin          – remove out/bin
#   make clean-bindings     – remove out/go
#   make clean-all          – clean + remove node_modules
#   make refresh            – go mod tidy and regenerate directory docs
#
# Set EVM_VERSION=<target> to override the Hardhat EVM version (default: paris).
# Per-group builds use temporary Hardhat configs derived from hardhat.config.ts;
# cache, artefacts and typechain output live in .hardhat-home/.
#
# NOTE: src/anchor is still incomplete (missing imports), so `make compile`
#       will fail at the anchor step until those sources are fixed.
# ============================================================

.DEFAULT_GOAL := help

.PHONY: help init compile compile-code compile-organisation compile-treasury compile-entities compile-anchor compile-registry \
        abi abi-code abi-organisation abi-treasury abi-entities abi-anchor abi-registry \
        go bindings bindings-code bindings-organisation bindings-treasury bindings-entities bindings-registry test test-smt test-compile \
        clean clean-abi clean-bin clean-bindings clean-all refresh

CONTRACT_DIR := $(patsubst %/,%,$(dir $(abspath $(lastword $(MAKEFILE_LIST)))))
SRC_DIR      := $(CONTRACT_DIR)/src
OUT_DIR      := $(CONTRACT_DIR)/out

# Writable cache dir for Hardhat (avoids EROFS errors on /home/.local in some envs)
HARDHAT_HOME := $(CONTRACT_DIR)/.hardhat-home

HARDHAT_ENV := HARDHAT_DISABLE_TELEMETRY_PROMPT=true \
               XDG_DATA_HOME=$(HARDHAT_HOME) \
               XDG_CONFIG_HOME=$(HARDHAT_HOME)

# Source groups to build from src/.
GROUPS := code organisation treasury entities anchor registry

# Deployable/primary contract per group and the file that declares it.
CONTRACT_code         := ClueCode
CONTRACT_organisation := ClueOrganisation
CONTRACT_treasury     := ClueTreasury
CONTRACT_entities     := ClueEntities
CONTRACT_anchor       := CluePendingUpdates
CONTRACT_registry     := ClueRegistry

SOURCEFILE_code         := ClueCode
SOURCEFILE_organisation := ClueOrganisation
SOURCEFILE_treasury     := ClueTreasury
SOURCEFILE_entities     := ClueEntities
SOURCEFILE_anchor       := ClueRegistry
SOURCEFILE_registry     := ClueRegistry

# ── Help ─────────────────────────────────────────────────────

help: ## Show this help
	@echo "ClueCode Smart Contracts"
	@echo ""
	@echo "Usage: make <target>"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) \
		| sort \
		| awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

# ── Dependency installation ──────────────────────────────────

init: ## Install npm dependencies and create out/ dirs
	@echo "→ Installing npm dependencies..."
	cd $(CONTRACT_DIR) && npm install
	@echo "→ Setting up out/ directories..."
	mkdir -p $(HARDHAT_HOME) $(OUT_DIR)/abi $(OUT_DIR)/bin
	@echo "✓ Init complete. Run 'make compile' to build all source groups."

# ── Build ────────────────────────────────────────────────────

# Each group gets its own Hardhat config (generated from hardhat.config.ts) so
# that Hardhat only treats that src/<group> directory as the source root while
# still resolving imports from the other src/ directories and node_modules.
# Generated configs are removed as soon as the compile finishes.
compile: $(addprefix compile-,$(GROUPS)) ## Compile code, organisation, treasury, entities, anchor and registry

compile-code: ## Compile only src/code (deployable ClueCode)
compile-organisation: ## Compile only src/organisation (deployable ClueOrganisation)
compile-treasury: ## Compile only src/treasury (deployable ClueTreasury)
compile-entities: ## Compile only src/entities (deployable ClueEntities)
compile-anchor: ## Compile only src/anchor (incomplete)
compile-registry: ## Compile only src/registry
compile-code compile-organisation compile-treasury compile-entities compile-anchor compile-registry: compile-%: ## Compile src/<group> and export its ABI/bin
	@echo "→ Compiling src/$* ..."
	@mkdir -p $(HARDHAT_HOME) $(OUT_DIR)/abi $(OUT_DIR)/bin
	@printf '%s\n' \
	  'import base from "./hardhat.config";' \
	  'import type { HardhatUserConfig } from "hardhat/config";' \
	  '' \
	  'const config: HardhatUserConfig = {' \
	  '  ...base,' \
	  '  paths: {' \
	  '    ...base.paths,' \
	  '    sources: "$(SRC_DIR)/$*",' \
	  '    cache: "$(HARDHAT_HOME)/cache/$*",' \
	  '    artifacts: "$(HARDHAT_HOME)/artifacts/$*",' \
	  '    tests: "./test",' \
	  '  },' \
	  '  typechain: { outDir: "$(HARDHAT_HOME)/typechain/$*" },' \
	  '};' \
	  'export default config;' > $(CONTRACT_DIR)/.hardhat-$*.config.ts
	@trap 'rm -f $(CONTRACT_DIR)/.hardhat-$*.config.ts' EXIT; \
	  cd $(CONTRACT_DIR) && \
	  $(HARDHAT_ENV) npx hardhat --config .hardhat-$*.config.ts compile
	@$(MAKE) --no-print-directory abi-$*
	@echo "✓ src/$* compiled. ABI/bin exported to out/abi and out/bin."

# ── ABI / bytecode export ────────────────────────────────────

abi: abi-code ## Export ClueCode ABI/bin from existing artefacts (legacy alias)

abi-code: ## Export ClueCode ABI/bin from compiled artefacts
abi-organisation: ## Export ClueOrganisation ABI/bin from compiled artefacts
abi-treasury: ## Export ClueTreasury ABI/bin from compiled artefacts
abi-entities: ## Export ClueEntities ABI/bin from compiled artefacts
abi-anchor: ## Export CluePendingUpdates ABI/bin from compiled artefacts
abi-registry: ## Export ClueRegistry ABI/bin from compiled artefacts
abi-code abi-organisation abi-treasury abi-entities abi-anchor abi-registry: abi-%: ## Export ABI/bin for src/<group>
	@ARTIFACT="$(HARDHAT_HOME)/artifacts/$*/src/$*/$(SOURCEFILE_$*).sol/$(CONTRACT_$*).json"; \
	  test -f "$$ARTIFACT" || { echo "No $* artefact at $$ARTIFACT; run make compile-$* first"; exit 1; }; \
	  cd $(CONTRACT_DIR) && \
	  CONTRACT_NAME=$(CONTRACT_$*) \
	  EXPORT_OUT_DIR=$(OUT_DIR) \
	  CLUECODE_ARTIFACT="$$ARTIFACT" \
	  npx ts-node scripts/export-abi-bin.ts

# ── Go bindings (abigen) ─────────────────────────────────────

go: bindings ## Alias for 'bindings'

bindings: bindings-code bindings-organisation bindings-treasury bindings-entities bindings-registry ## Generate Go bindings for code, organisation, treasury, entities and registry

bindings-code: ## Generate Go bindings for ClueCode (out/go/code)
bindings-organisation: ## Generate Go bindings for ClueOrganisation (out/go/organisation)
bindings-treasury: ## Generate Go bindings for ClueTreasury (out/go/treasury)
bindings-entities: ## Generate Go bindings for ClueEntities (out/go/entities)
bindings-registry: ## Generate Go bindings for ClueRegistry (out/go/registry)
bindings-code bindings-organisation bindings-treasury bindings-entities bindings-registry: bindings-%: compile-% ## Generate Go bindings for src/<group>
	@command -v abigen >/dev/null 2>&1 || (echo "abigen not found: install go-ethereum's abigen"; exit 1)
	mkdir -p $(OUT_DIR)/go/$*
	abigen --abi $(OUT_DIR)/abi/$(CONTRACT_$*).abi \
	       --bin $(OUT_DIR)/bin/$(CONTRACT_$*).bin \
	       --pkg $* --type $(CONTRACT_$*) \
	       --out $(OUT_DIR)/go/$*/$(CONTRACT_$*).go
	@echo "✓ Bindings written to out/go/$*/$(CONTRACT_$*).go"

# ── Test (SMT verifier parity — the other groups are still incomplete) ─

test: test-smt ## Alias for 'test-smt'

# The SMT suite compiles tests/contracts/SMTVerifierHarness.sol with solc and
# runs against a simulated backend: no RPC node or deployment is needed.
test-smt: ## Run the SMT verifier parity suite (solc >= 0.8.20)
	@echo "→ Running SMT verifier tests..."
	cd $(CONTRACT_DIR) && go test ./tests/...

test-compile: ## Compile the Go test suite without running it
	@echo "→ Compiling test suite..."
	cd $(CONTRACT_DIR) && go test ./tests/... -run '^$$'
	@echo "✓ Test suite compiles."

# ── Clean ────────────────────────────────────────────────────

clean: ## Remove generated build artefacts
	@echo "→ Removing generated build artefacts..."
	rm -rf $(HARDHAT_HOME) $(OUT_DIR)/abi $(OUT_DIR)/bin $(OUT_DIR)/go $(OUT_DIR)/typechain
	rm -f $(CONTRACT_DIR)/.hardhat-*.config.ts
	@echo "✓ Clean done."

clean-abi: ## Remove exported ABI (out/abi)
	rm -rf $(OUT_DIR)/abi

clean-bin: ## Remove exported bytecode (out/bin)
	rm -rf $(OUT_DIR)/bin

clean-bindings: ## Remove generated Go bindings (out/go)
	rm -rf $(OUT_DIR)/go

clean-all: clean ## Remove generated artefacts + node_modules
	@echo "→ Removing node_modules..."
	rm -rf $(CONTRACT_DIR)/node_modules
	@echo "✓ Full clean done."

refresh: ## Refresh the Project after Update
	go mod tidy
	drag  -exclude node_modules -exclude vendor -e artifacts -e cache -e typechain-types \
	      -exclude tests/contracts/artifacts -exclude tests/contracts/cache \
	      -exclude tests/contracts/typechain-types -exclude tests/contracts/out .
	@echo "Refresh Done ✓ "
