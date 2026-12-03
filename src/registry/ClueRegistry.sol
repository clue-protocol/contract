// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {IERC165} from "@openzeppelin/contracts/utils/introspection/IERC165.sol";
import {ClueAccounts} from "./ClueAccounts.sol";
import {ClueChainNetwork} from "./ClueChainNetwork.sol";
import {ClueProvider} from "./ClueProvider.sol";
import {SerialMapper} from "./SerialMapper.sol";
import {IClueRegistry} from "./IClueRegistry.sol";
import {ClueConstrict} from "../zlibs/constrict/ClueConstrict.sol";
import {IClueAnchor} from "../anchor/IClueAnchor.sol";
import {IClueCode} from "../code/IClueCode.sol";
import {IClueTreasury} from "../code/IClueTreasury.sol";
import {IClueEntities} from "../entities/IClueEntities.sol";
import {IClueOrganisation} from "../entities/IClueOrganisation.sol";

/**
 * @title ClueRegistry
 * @notice On-chain registry of confirmed Provider Code anchors. Inherits {ClueAccounts}
 *         so the leaf a client resolves against is checked against the same append-only
 *         record the registry registers into.
 * @dev Types and the external API are declared in {IClueRegistry}. Confirmed records are
 *      written through {update} and {updateBatch}, which only an {IClueAnchor} holding the
 *      matching constrict role can call. The current record per code is kept in {_chains};
 *      superseded records are kept in {_pastChains} for a bounded version window.
 *
 *      NOTE: reference implementation, not audited.
 */
contract ClueRegistry is IClueRegistry, ClueAccounts, ClueChainNetwork, ClueProvider, ClueConstrict {
    /// @notice Number of versions retained per Provider Code, including the current one.
    uint32 public constant CHAIN_RECORD_WINDOW = 10;

    /// @dev Provider Code => last confirmed chain record.
    mapping(uint32 code => ChainRegistry record) private _chains;

    /// @dev Provider Code => version => confirmed chain record from a past version.
    ///      Holds the history of the last {CHAIN_RECORD_WINDOW} versions including the
    ///      current one in {_chains}.
    mapping(uint32 code => mapping(uint32 version => ChainRecord record)) private _pastChains;

    constructor(IClueCode clueCode_, IClueEntities clueEntities_)
        ClueProvider(clueCode_, clueEntities_)
    {
        registerContractInterface("IClueAnchor", type(IClueAnchor).interfaceId);
    }

    // Views: current and archived chains

    /// @inheritdoc IClueRegistry
    function chainOf(uint32 code) external view override returns (ChainRegistry memory) {
        return _chains[code];
    }

    /// @inheritdoc IClueRegistry
    function chainRecord(uint32 code, uint32 version)
        external
        view
        override
        returns (ChainRecord memory)
    {
        return _pastChains[code][version];
    }

    /// @inheritdoc IClueRegistry
    function serialOfPosition(uint64 position) external pure override returns (uint32) {
        if (!SerialMapper.isValidPosition(position)) revert InvalidAccountPosition(position);
        return SerialMapper.positionToSerial(position);
    }

    // Views: resolve

    /// @inheritdoc IClueRegistry
    function resolve(uint32 code, bytes calldata leaf)
        external
        view
        override
        returns (ResolveResult memory)
    {
        ChainRegistry storage chain = _chains[code];
        if (chain.providerCode == 0) revert UnknownProviderCode(code);
        if (
            chain.status != CommitStatus.Success
                || chain.version == 0
                || chain.root == bytes32(0)
        ) revert NoConfirmedRoot(code);

        _requireRegistered(_leafHash(leaf));

        return ResolveResult({
            root: chain.root,
            version: uint64(chain.version),
            position: _registered[_leafHash(leaf)].position,
            providerType: chain.providerType,
            organisationSigner: chain.organisationSigner
        });
    }

    // External: confirmations (IClueAnchor only)

    /// @inheritdoc IClueRegistry
    function update(ChainRegistry calldata chain, Account[] calldata accounts)
        external
        override
        hasConstrictRole(type(IClueAnchor).interfaceId, msg.sender)
    {
        _update(chain, accounts);
    }

    /// @inheritdoc IClueRegistry
    function updateBatch(ChainRegistry[] calldata chains, Account[][] calldata accounts)
        external
        override
        hasConstrictRole(type(IClueAnchor).interfaceId, msg.sender)
    {
        uint256 n = chains.length;
        if (n == 0) revert EmptyUpdateBatch();
        if (n != accounts.length) revert UpdateBatchLengthMismatch();

        for (uint256 i; i < n; ++i) {
            for (uint256 j; j < i; ++j) {
                if (chains[j].providerCode == chains[i].providerCode) {
                    revert RegistryDuplicateProviderCode(chains[i].providerCode);
                }
            }
            _update(chains[i], accounts[i]);
        }
    }

    // Internal: confirmation

    /// @dev Archives the current record, checks the accounts, registers them and stores the
    ///      new current record. The version must continue from the stored one; the oldest
    ///      record is pruned once the new version leaves the retention window.
    function _update(ChainRegistry calldata chain, Account[] calldata accounts) internal {
        uint32 code = chain.providerCode;
        if (code == 0) revert UnknownProviderCode(code);

        _validateUpdate(chain);

        ChainRegistry storage current = _chains[code];
        if (current.providerCode == 0) {
            if (chain.version != 1) revert InvalidChainVersion(code, 1, chain.version);
        } else {
            uint32 expected = current.version + 1;
            if (chain.version != expected) {
                revert InvalidChainVersion(code, expected, chain.version);
            }

            _archive(code, current);

            if (chain.version > CHAIN_RECORD_WINDOW) {
                uint32 expired = chain.version - CHAIN_RECORD_WINDOW;
                delete _pastChains[code][expired];
                emit ChainRecordPruned(code, expired);
            }
        }

        _requireAccountsUnregistered(accounts);
        if (accounts.length != 0) _registerVerifiedAccounts(accounts);

        // A first confirmed root moves the vaulted code from Stateless to Active.
        if (current.providerCode == 0) {
            IClueTreasury(address(clueCode)).setCodeStatus(code, IClueTreasury.CodeStatus.Active);
        }

        _setChain(code, chain);
        emit ChainUpdated(code, chain.version, chain.root);
    }

    /// @dev Validates an incoming chain record against code, org, provider and continuity rules.
    function _validateUpdate(ChainRegistry calldata chain) private view {
        uint32 code = chain.providerCode;

        if (chain.status != CommitStatus.Success || chain.root == bytes32(0)) {
            revert RegistryInvalidChainRecord(code);
        }

        IClueTreasury treasury = IClueTreasury(address(clueCode));
        uint256 orgId = treasury.codeOrg(code);
        if (orgId == 0) revert RegistryCodeNotVaulted(code);

        IClueTreasury.CodeStatus status = treasury.codeStatus(code);
        ChainRegistry storage current = _chains[code];
        if (current.providerCode == 0) {
            if (status != IClueTreasury.CodeStatus.Stateless) {
                revert RegistryInvalidCodeStatus(code, uint8(status));
            }
            if (chain.prevVersion != 0 || chain.prevRoot != bytes32(0)) {
                revert RegistryInvalidChainRecord(code);
            }
        } else {
            if (status != IClueTreasury.CodeStatus.Active) {
                revert RegistryInvalidCodeStatus(code, uint8(status));
            }
            if (chain.prevVersion != current.version || chain.prevRoot != current.root) {
                revert RegistryInvalidChainRecord(code);
            }
        }

        IClueOrganisation.Organisation memory org = clueEntities.organisationOf(orgId);
        if (org.status != IClueOrganisation.OrgStatus.Active) {
            revert RegistryOrganisationNotActive(orgId);
        }

        if (
            clueEntities.orgSignerExists(orgId, chain.organisationSigner)
                != IClueOrganisation.OrgSignerStatus.Active
        ) {
            revert RegistryInvalidOrganisationSigner(orgId, chain.organisationSigner);
        }

        _requireConfiguredProvider(code, chain.providerType);
    }

    /// @dev Reverts unless `code` has a provider configuration matching `providerType`.
    function _requireConfiguredProvider(uint32 code, uint8 providerType) private view {
        bool configured;
        uint8 expected;
        if (_staticProvider[code].configured) {
            configured = true;
            expected = uint8(ProviderType.Static);
        } else if (_routeProvider[code].configured) {
            configured = true;
            expected = uint8(ProviderType.Route);
        }

        if (!configured) revert RegistryProviderNotConfigured(code);
        if (providerType != expected) {
            revert RegistryProviderTypeMismatch(code, expected, providerType);
        }
    }

    /// @dev Copies the current record into the bounded version history.
    function _archive(uint32 code, ChainRegistry storage current) private {
        _pastChains[code][current.version] = ChainRecord({
            root: current.root,
            version: current.version,
            providerCode: current.providerCode,
            commitSequence: current.commitSequence,
            serialCount: current.serialCount,
            organisationSigner: current.organisationSigner
        });
        emit ChainRecordArchived(code, current.version, current.root);
    }

    /// @dev Reverts if any supplied account has an out-of-range position, a leaf that does
    ///      not match its position/account hash, is already registered, or is duplicated
    ///      within this batch.
    function _requireAccountsUnregistered(Account[] calldata accounts) private view {
        uint256 n = accounts.length;
        for (uint256 i; i < n; ++i) {
            if (!SerialMapper.isValidPosition(accounts[i].position)) {
                revert InvalidAccountPosition(accounts[i].position);
            }

            bytes32 leaf = _verifyAccount(accounts[i]);

            if (_registered[leaf].exists) revert AccountAlreadyRegistered(leaf);
            for (uint256 j; j < i; ++j) {
                if (accounts[j].leaf == leaf) revert DuplicateAccountLeaf(leaf);
            }
        }
    }

    // Internal: chain records

    /// @dev Stores the confirmed record for `code`. Only callable by registry logic that
    ///      inherits this contract; `providerCode` in the record must match the mapping key.
    function _setChain(uint32 code, ChainRegistry calldata chain) internal {
        if (code == 0 || chain.providerCode != code) revert UnknownProviderCode(code);
        _chains[code] = chain;
    }

    // Constrict administration

    /// @inheritdoc IClueRegistry
    function grantConstrictRole(bytes4 interfaceId, address account)
        external
        override
        onlyOwner
    {
        grantConstrict(interfaceId, account);
    }

    /// @inheritdoc IClueRegistry
    function revokeConstrictRole(bytes4 interfaceId, address account)
        external
        override
        onlyOwner
    {
        revokeConstrict(interfaceId, account);
    }

    // ERC-165

    /// @inheritdoc IERC165
    function supportsInterface(bytes4 id) public pure override returns (bool) {
        return id == type(IClueRegistry).interfaceId || id == type(IERC165).interfaceId;
    }

    /// @dev Accepts either a precomputed leaf hash or the bytes to hash into one. An empty
    ///      value fails closed; a zero hash can never be registered in {ClueAccounts}.
    function _leafHash(bytes calldata leaf) private pure returns (bytes32 h) {
        if (leaf.length == 0) revert EmptyLeaf();
        if (leaf.length == 32) {
            bytes calldata l = leaf;
            assembly {
                h := calldataload(l.offset)
            }
        } else {
            h = keccak256(leaf);
        }
    }
}
