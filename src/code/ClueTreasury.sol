// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {IERC721Receiver} from "@openzeppelin/contracts/token/ERC721/IERC721Receiver.sol";
import {ReentrancyGuard} from "@openzeppelin/contracts/utils/ReentrancyGuard.sol";
import {IClueCode} from "./IClueCode.sol";
import {IClueTreasury} from "./IClueTreasury.sol";
import {IClueOrganisation, ClueOrgRoles} from "../entities/IClueOrganisation.sol";
import {IClueEntities} from "../entities/IClueEntities.sol";
import {ClueConstrict} from "../zlibs/constrict/ClueConstrict.sol";
import {IClueRegistry} from "../registry/IClueRegistry.sol";

/**
 * @title ClueTreasury
 * @notice Abstract custody and code-status module for Provider Codes.
 * @dev Inherited by {ClueCode}, so the NFT contract itself holds vaulted codes. The
 *      organisation-role checks are delegated to the separate {ClueEntities} contract.
 *      Vaulting uses standard ERC-721 approval; no privileged transfer path is added.
 *
 *      `setCodeStatus` is the only external status setter and remains gated by
 *      {ClueConstrict} using `type(IClueRegistry).interfaceId`.
 */
abstract contract ClueTreasury is IClueTreasury, ClueConstrict, IERC721Receiver, ReentrancyGuard {
    // Storage

    /// @dev Participant contract consulted for vault and release authority.
    IClueEntities public immutable clueEntities;

    /// @dev Code => organisation that holds it. Zero means the code is not vaulted.
    mapping(uint32 code => uint256 organisation) internal _codeOrg;

    /// @dev org_id => held Provider Codes. Release fills the removed slot with the last code.
    mapping(uint256 orgId => uint32[] codes) internal _orgVaultCodes;

    /// @dev Every Provider Code currently vaulted. Release fills the removed slot with the
    ///      last code.
    uint32[] internal _vaultCodes;

    /// @dev Code => index in {_vaultCodes} plus one. Zero means the code is not indexed.
    mapping(uint32 code => uint256 indexPlusOne) internal _vaultCodeIndex;

    /// @dev Code => lifecycle status.
    mapping(uint32 code => CodeStatus) internal _codeStatus;

    /// @dev Guards the ERC-721 receiver callback to the in-progress vault transfer.
    bool private _awaitingVaultTransfer;
    uint256 private _expectedVaultToken;

    constructor(IClueEntities entities_) {
        if (address(entities_) == address(0)) revert InvalidEntitiesAddress();
        clueEntities = entities_;
        registerContractInterface("IClueRegistry", type(IClueRegistry).interfaceId);
    }

    // Hook supplied by the concrete NFT contract

    /// @dev Returns the Provider Code NFT contract, which is the inheriting contract.
    function _clueCode() internal view virtual returns (IClueCode);

    // Organisation authority

    /// @dev Reverts unless `account` may vault a code into `orgId`: the organisation must
    ///      exist and be active, and `account` must hold ORG_UPDATER_ROLE.
    function _requireVaultAuthority(uint256 orgId, address account) private view {
        IClueOrganisation.Organisation memory org = clueEntities.organisationOf(orgId);
        if (org.status != IClueOrganisation.OrgStatus.Active) {
            revert IClueOrganisation.OrganisationNotActive(orgId, org.status);
        }
        if (!clueEntities.hasOrgRole(orgId, ClueOrgRoles.ORG_UPDATER_ROLE, account)) {
            revert IClueOrganisation.MissingOrgRole(orgId, ClueOrgRoles.ORG_UPDATER_ROLE, account);
        }
    }

    /// @dev Reverts unless `account` may release a code held by `orgId`. Release stays
    ///      available for archived organisations so they can be wound down.
    function _requireReleaseAuthority(uint256 orgId, address account) private view {
        if (!clueEntities.hasOrgRole(orgId, ClueOrgRoles.ORG_CONTROLLER_ROLE, account)) {
            revert IClueOrganisation.MissingOrgRole(
                orgId, ClueOrgRoles.ORG_CONTROLLER_ROLE, account
            );
        }
    }

    // Views

    function codeOrg(uint32 code) public view override returns (uint256) {
        return _codeOrg[code];
    }

    function codeStatus(uint32 code) public view override returns (CodeStatus) {
        return _codeStatus[code];
    }

    function organisationVaultCodes(uint256 orgId)
        public
        view
        override
        returns (uint32[] memory)
    {
        return _orgVaultCodes[orgId];
    }

    function allVaultCodes()
        public
        view
        override
        returns (uint32[] memory codes, uint32 total)
    {
        codes = _vaultCodes;
        total = uint32(codes.length);
    }

    // Vault / release

    /// @notice Vaults an approved Provider Code into `orgId`. The caller must own the token
    ///         and hold ORG_UPDATER_ROLE in `orgId`.
    function vaultCode(uint32 code, uint256 orgId) external override nonReentrant {
        _requireVaultAuthority(orgId, msg.sender);

        uint256 currentOrg = _codeOrg[code];
        if (currentOrg != 0) revert CodeAlreadyVaulted(code, currentOrg);
        if (_clueCode().ownerOf(code) != msg.sender) revert NotCodeOwner(code, msg.sender);

        CodeStatus current = _codeStatus[code];
        if (current != CodeStatus.Open) {
            revert InvalidCodeStatusTransition(code, current, CodeStatus.Stateless);
        }

        _codeOrg[code] = orgId;
        _orgVaultCodes[orgId].push(code);
        _vaultCodes.push(code);
        _vaultCodeIndex[code] = _vaultCodes.length;
        _codeStatus[code] = CodeStatus.Stateless;
        emit CodeVaulted(code, orgId, msg.sender);
        emit CodeStatusSet(code, CodeStatus.Stateless);

        _awaitingVaultTransfer = true;
        _expectedVaultToken = code;
        _clueCode().safeTransferFrom(msg.sender, address(this), code);
        _awaitingVaultTransfer = false;
        _expectedVaultToken = 0;
    }

    /// @notice Releases a Stateless Provider Code to `msg.sender`. The caller must hold
    ///         ORG_CONTROLLER_ROLE in the organisation that holds the code.
    function releaseVaultCode(uint32 code) external override nonReentrant {
        uint256 orgId = _codeOrg[code];
        if (orgId == 0) revert CodeNotVaulted(code);

        _requireReleaseAuthority(orgId, msg.sender);

        CodeStatus current = _codeStatus[code];
        if (current != CodeStatus.Stateless) revert CodeNotStateless(code, current);

        delete _codeOrg[code];
        _removeVaultCode(orgId, code);
        _removeVaultCodeGlobal(code);
        _codeStatus[code] = CodeStatus.Open;
        emit CodeReleased(code, orgId, msg.sender);
        emit CodeStatusSet(code, CodeStatus.Open);

        _clueCode().safeTransferFrom(address(this), msg.sender, code);
    }

    // Code status

    /// @notice The only external status setter. The caller must hold the constrict role
    ///         registered for `type(IClueRegistry).interfaceId`.
    function setCodeStatus(uint32 code, CodeStatus newStatus)
        external
        override
        hasConstrictRole(type(IClueRegistry).interfaceId, msg.sender)
    {
        _setCodeStatus(code, newStatus);
    }

    /// @dev Shared status write. `Open` is reachable only through {releaseVaultCode}.
    ///
    ///      Lifecycle:
    ///        - {vaultCode}: Open -> Stateless
    ///        - Stateless -> Active or Archived
    ///        - Active -> Archived
    ///        - Archived is terminal
    ///        - {releaseVaultCode}: Stateless -> Open
    function _setCodeStatus(uint32 code, CodeStatus newStatus) internal {
        if (newStatus == CodeStatus.Open) revert CannotSetOpenViaStatus(code);
        if (_codeOrg[code] == 0) revert CodeNotVaulted(code);

        CodeStatus current = _codeStatus[code];
        if (!_isValidCodeStatusTransition(current, newStatus)) {
            revert InvalidCodeStatusTransition(code, current, newStatus);
        }
        if (current == newStatus) return;

        _codeStatus[code] = newStatus;
        emit CodeStatusSet(code, newStatus);
    }

    /// @dev Allowed transitions, including an idempotent write of the same status.
    function _isValidCodeStatusTransition(CodeStatus current, CodeStatus next)
        private
        pure
        returns (bool)
    {
        if (current == next) return true;
        if (current == CodeStatus.Stateless) {
            return next == CodeStatus.Active || next == CodeStatus.Archived;
        }
        if (current == CodeStatus.Active) return next == CodeStatus.Archived;
        return false;
    }

    /// @dev Removes `code` from its organisation's list.
    function _removeVaultCode(uint256 orgId, uint32 code) private {
        uint32[] storage codes = _orgVaultCodes[orgId];
        uint256 n = codes.length;
        for (uint256 i = 0; i < n; ++i) {
            if (codes[i] == code) {
                codes[i] = codes[n - 1];
                codes.pop();
                return;
            }
        }
    }

    /// @dev Removes `code` from the global vault list, filling its slot with the last code.
    function _removeVaultCodeGlobal(uint32 code) private {
        uint256 indexPlusOne = _vaultCodeIndex[code];
        if (indexPlusOne == 0) return;

        uint256 index = indexPlusOne - 1;
        uint256 last = _vaultCodes.length - 1;
        if (index != last) {
            uint32 moved = _vaultCodes[last];
            _vaultCodes[index] = moved;
            _vaultCodeIndex[moved] = index + 1;
        }
        _vaultCodes.pop();
        delete _vaultCodeIndex[code];
    }

    /// @notice Accepts the Provider Code NFT only during a {vaultCode} transfer.
    function onERC721Received(address, address, uint256 tokenId, bytes calldata)
        external
        view
        override
        returns (bytes4)
    {
        if (
            msg.sender != address(_clueCode()) || !_awaitingVaultTransfer
                || tokenId != _expectedVaultToken
        ) revert InvalidERC721Sender(msg.sender);
        return IERC721Receiver.onERC721Received.selector;
    }
}
