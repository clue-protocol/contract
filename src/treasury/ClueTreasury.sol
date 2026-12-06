// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {AccessControl} from "@openzeppelin/contracts/access/AccessControl.sol";
import {IAccessControl} from "@openzeppelin/contracts/access/IAccessControl.sol";
import {IERC721Receiver} from "@openzeppelin/contracts/token/ERC721/IERC721Receiver.sol";
import {IERC165} from "@openzeppelin/contracts/utils/introspection/IERC165.sol";
import {ERC165Checker} from "@openzeppelin/contracts/utils/introspection/ERC165Checker.sol";
import {ReentrancyGuard} from "@openzeppelin/contracts/utils/ReentrancyGuard.sol";
import {IClueCode} from "../code/IClueCode.sol";
import {IClueOrganisation, ClueOrgRoles} from "../organisation/IClueOrganisation.sol";
import {IClueTreasury} from "./IClueTreasury.sol";

/**
 * @title ClueTreasury
 * @notice Control plane for Provider Codes: organisation ids, NFT vault, code status
 *         and the executor registry.
 * @dev This contract is the sole authority for organisation ids. A user deploys a
 *      {ClueOrganisation}, then calls {vaultCodeAndRegister} to vault an owned Provider
 *      Code. On first use the treasury generates an id for the organisation and records
 *      the address in both directions; later codes reuse that id.
 *
 *      Vaulting pulls the NFT through standard ERC-721 approval; no privileged transfer
 *      path is added. The receiver callback only accepts the in-progress vault transfer
 *      from the configured ClueCode.
 *
 *      The treasury is the ClueCode address granted the constrict type "Treasury", so it
 *      is the only address allowed to mint Provider Codes. {MINTER_ROLE} exposes that
 *      capability inside the treasury.
 *
 *      Roles:
 *        - DEFAULT_ADMIN_ROLE      manages DELEGATOR_ROLE membership
 *        - DELEGATOR_ROLE          grants/revokes MINTER_ROLE and EXECUTOR_MANAGER_ROLE
 *        - MINTER_ROLE             mints Provider Codes
 *        - EXECUTOR_MANAGER_ROLE   approves and revokes executors
 *      Executors are stored in a mapping and are the only accounts allowed to move code
 *      status.
 *
 *      NOTE: reference implementation, not audited.
 */
contract ClueTreasury is AccessControl, ReentrancyGuard, IERC721Receiver, IClueTreasury {
    using ERC165Checker for address;

    // Roles

    /// @dev Manages the operational roles. Only DEFAULT_ADMIN_ROLE can grant it.
    bytes32 public constant DELEGATOR_ROLE = keccak256("DELEGATOR_ROLE");

    /// @dev May mint Provider Codes through this treasury.
    bytes32 public constant MINTER_ROLE = keccak256("MINTER_ROLE");

    /// @dev May approve and revoke executors.
    bytes32 public constant EXECUTOR_MANAGER_ROLE = keccak256("EXECUTOR_MANAGER_ROLE");

    // Storage

    /// @dev The Provider Code NFT contract controlled by this treasury.
    IClueCode private immutable _clueCode;

    /// @dev The number of organisations registered. Ids run from 1 to this value.
    uint64 private _organisationCount;

    /// @dev organisation address => id. Zero means the organisation is not registered.
    mapping(address organisation => uint64 orgId) private _orgIds;

    /// @dev id => organisation address.
    mapping(uint64 orgId => address organisation) private _orgAddresses;

    /// @dev code => organisation id that holds it. Zero means the code is not vaulted.
    mapping(uint32 code => uint64 orgId) private _codeOrg;

    /// @dev orgId => held Provider Codes.
    mapping(uint64 orgId => uint32[] codes) private _orgVaultCodes;

    /// @dev Every Provider Code currently vaulted.
    uint32[] private _vaultCodes;

    /// @dev code => index in {_vaultCodes} plus one. Zero means the code is not indexed.
    mapping(uint32 code => uint256 indexPlusOne) private _vaultCodeIndex;

    /// @dev code => lifecycle status. Default is Open (not vaulted).
    mapping(uint32 code => CodeStatus) private _codeStatus;

    /// @dev account => executor record. Presence is the on-chain approval.
    mapping(address account => Executor) private _executors;

    /// @dev Ed25519 key => account. Enforces one executor per key.
    mapping(bytes32 ed25519Key => address account) private _executorByKey;

    /// @dev Guards the ERC-721 receiver callback to the in-progress vault transfer.
    bool private _awaitingVaultTransfer;
    uint256 private _expectedVaultToken;

    constructor(address initialAdmin, IClueCode clueCode_) {
        if (address(clueCode_) == address(0)) revert InvalidClueCode();
        _clueCode = clueCode_;

        _setRoleAdmin(MINTER_ROLE, DELEGATOR_ROLE);
        _setRoleAdmin(EXECUTOR_MANAGER_ROLE, DELEGATOR_ROLE);

        _grantRole(DEFAULT_ADMIN_ROLE, initialAdmin);
        _grantRole(DELEGATOR_ROLE, initialAdmin);
        _grantRole(MINTER_ROLE, initialAdmin);
        _grantRole(EXECUTOR_MANAGER_ROLE, initialAdmin);
    }

    // Views

    function clueCode() external view override returns (address) {
        return address(_clueCode);
    }

    function organisationId(address organisation) external view override returns (uint64) {
        return _orgIds[organisation];
    }

    function organisationAddress(uint64 orgId) external view override returns (address) {
        return _orgAddresses[orgId];
    }

    function organisationCount() external view override returns (uint64) {
        return _organisationCount;
    }

    function codeOrg(uint32 code) external view override returns (uint64) {
        return _codeOrg[code];
    }

    function codeStatus(uint32 code) external view override returns (CodeStatus) {
        return _codeStatus[code];
    }

    function organisationVaultCodes(uint64 orgId)
        external
        view
        override
        returns (uint32[] memory)
    {
        return _orgVaultCodes[orgId];
    }

    function allVaultCodes()
        external
        view
        override
        returns (uint32[] memory codes, uint32 total)
    {
        codes = _vaultCodes;
        total = uint32(codes.length);
    }

    function executorOf(address account) external view override returns (Executor memory) {
        return _executors[account];
    }

    function executorByKey(bytes32 ed25519Key) external view override returns (Executor memory) {
        return _executors[_executorByKey[ed25519Key]];
    }

    function isExecutor(address account) public view override returns (bool) {
        return _executors[account].account != address(0);
    }

    // Vault + registration

    /// @notice Pulls `code` from the caller into treasury custody and registers
    ///         `organisation`, generating an id on first use.
    /// @dev The caller must own `code`, hold ORG_CONTROLLER_ROLE on an active
    ///      organisation, and have approved this treasury for the token.
    function vaultCodeAndRegister(uint32 code, address organisation)
        external
        override
        nonReentrant
        returns (uint64 orgId)
    {
        if (
            organisation == address(0)
                || !organisation.supportsInterface(type(IClueOrganisation).interfaceId)
        ) {
            revert InvalidOrganisationAddress();
        }
        if (!IAccessControl(organisation).hasRole(ClueOrgRoles.ORG_CONTROLLER_ROLE, msg.sender)) {
            revert NotOrganisationController(organisation, msg.sender);
        }
        IClueOrganisation.Organisation memory record =
            IClueOrganisation(organisation).organisation();
        if (record.status != IClueOrganisation.OrgStatus.Active) {
            revert IClueOrganisation.OrganisationNotActive(record.status);
        }

        uint64 currentOrg = _codeOrg[code];
        if (currentOrg != 0) revert CodeAlreadyVaulted(code, currentOrg);
        if (_clueCode.ownerOf(code) != msg.sender) revert NotCodeOwner(code, msg.sender);

        orgId = _orgIds[organisation];
        if (orgId == 0) {
            if (_organisationCount == type(uint64).max) revert OrganisationIdOverflow();
            orgId = ++_organisationCount;
            _orgIds[organisation] = orgId;
            _orgAddresses[orgId] = organisation;
            emit OrganisationRegistered(orgId, organisation, msg.sender);
        }

        _codeOrg[code] = orgId;
        _orgVaultCodes[orgId].push(code);
        _vaultCodes.push(code);
        _vaultCodeIndex[code] = _vaultCodes.length;
        emit CodeVaulted(code, orgId, organisation, msg.sender);
        _setCodeStatusStorage(code, CodeStatus.Stateless);

        _awaitingVaultTransfer = true;
        _expectedVaultToken = code;
        _clueCode.safeTransferFrom(msg.sender, address(this), code);
        _awaitingVaultTransfer = false;
        _expectedVaultToken = 0;
    }

    /// @notice Withdraws a Stateless Provider Code to `msg.sender`. The caller must hold
    ///         ORG_CONTROLLER_ROLE in the organisation that holds the code.
    function withdrawCode(uint32 code) external override nonReentrant {
        uint64 orgId = _codeOrg[code];
        if (orgId == 0) revert CodeNotVaulted(code);

        address organisation = _orgAddresses[orgId];
        if (!IAccessControl(organisation).hasRole(ClueOrgRoles.ORG_CONTROLLER_ROLE, msg.sender)) {
            revert NotOrganisationController(organisation, msg.sender);
        }

        CodeStatus current = _codeStatus[code];
        if (current != CodeStatus.Stateless) revert CodeNotStateless(code, current);

        delete _codeOrg[code];
        _removeVaultCode(orgId, code);
        _removeVaultCodeGlobal(code);
        emit CodeReleased(code, orgId, msg.sender);
        _setCodeStatusStorage(code, CodeStatus.Open);

        _clueCode.safeTransferFrom(address(this), msg.sender, code);
    }

    // Code status

    /// @notice The only external status setter. The caller must be an approved executor.
    function setCodeStatus(uint32 code, CodeStatus newStatus) external override {
        if (!isExecutor(msg.sender)) revert NotExecutor(msg.sender);
        _setCodeStatus(code, newStatus);
    }

    /// @dev Shared status write. `Open` is reachable only through {withdrawCode}.
    ///
    ///      Lifecycle:
    ///        - {vaultCodeAndRegister}: Open -> Stateless
    ///        - Stateless -> Active or Archived
    ///        - Active -> Archived
    ///        - Archived is terminal
    ///        - {withdrawCode}: Stateless -> Open
    function _setCodeStatus(uint32 code, CodeStatus newStatus) private {
        if (newStatus == CodeStatus.Open) revert CannotSetOpenViaStatus(code);
        if (_codeOrg[code] == 0) revert CodeNotVaulted(code);

        CodeStatus current = _codeStatus[code];
        if (!_isValidCodeStatusTransition(current, newStatus)) {
            revert InvalidCodeStatusTransition(code, current, newStatus);
        }
        if (current == newStatus) return;

        _setCodeStatusStorage(code, newStatus);
    }

    /// @dev Writes the status and emits the event.
    function _setCodeStatusStorage(uint32 code, CodeStatus newStatus) private {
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
    function _removeVaultCode(uint64 orgId, uint32 code) private {
        uint32[] storage codes = _orgVaultCodes[orgId];
        uint256 n = codes.length;
        for (uint256 i; i < n; ++i) {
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

    // Executors

    /// @notice Adds or updates the executor keyed by `executor_.account`.
    /// @dev The Ed25519 key must be unique across executors.
    function approveExecutor(Executor calldata executor_)
        external
        override
        onlyRole(EXECUTOR_MANAGER_ROLE)
    {
        address account = executor_.account;
        if (account == address(0)) revert InvalidExecutorAccount(account);
        if (executor_.ed25519Key == bytes32(0)) revert InvalidExecutorKey(executor_.ed25519Key);

        address keyOwner = _executorByKey[executor_.ed25519Key];
        if (keyOwner != address(0) && keyOwner != account) {
            revert ExecutorKeyInUse(executor_.ed25519Key, keyOwner);
        }

        Executor storage stored = _executors[account];
        if (stored.account != address(0) && stored.ed25519Key != executor_.ed25519Key) {
            delete _executorByKey[stored.ed25519Key];
        }

        _executors[account] = executor_;
        _executorByKey[executor_.ed25519Key] = account;
        emit ExecutorApproved(account, executor_.name, executor_.ed25519Key, msg.sender);
    }

    /// @notice Removes `account` from the executor registry.
    function revokeExecutor(address account) external override onlyRole(EXECUTOR_MANAGER_ROLE) {
        Executor storage stored = _executors[account];
        if (stored.account == address(0)) revert ExecutorNotFound(account);

        delete _executorByKey[stored.ed25519Key];
        delete _executors[account];
        emit ExecutorRevoked(account, msg.sender);
    }

    // Minting

    function mint(address to, uint32 code) external override onlyRole(MINTER_ROLE) {
        _clueCode.mint(to, uint256(code));
    }

    function mintBatch(address to, uint32[] calldata codes)
        external
        override
        onlyRole(MINTER_ROLE)
    {
        uint256[] memory ids = new uint256[](codes.length);
        for (uint256 i; i < codes.length; ++i) {
            ids[i] = uint256(codes[i]);
        }
        _clueCode.mintBatch(to, ids);
    }

    // ERC-721 receiver

    /// @notice Accepts the Provider Code NFT only during a {vaultCodeAndRegister} transfer.
    function onERC721Received(address, address, uint256 tokenId, bytes calldata)
        external
        view
        override
        returns (bytes4)
    {
        if (
            msg.sender != address(_clueCode) || !_awaitingVaultTransfer
                || tokenId != _expectedVaultToken
        ) revert InvalidERC721Sender(msg.sender);
        return IERC721Receiver.onERC721Received.selector;
    }

    // ERC-165

    function supportsInterface(bytes4 id)
        public
        view
        override(AccessControl, IERC165)
        returns (bool)
    {
        return id == type(IClueTreasury).interfaceId || super.supportsInterface(id);
    }
}
