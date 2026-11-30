// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {IERC721Receiver} from "@openzeppelin/contracts/token/ERC721/IERC721Receiver.sol";
import {IClueProviderCode, ClueOrgRoles} from "./IClueProviderCode.sol";

/**
 * @title ClueCodeOrganisation
 * @notice Organisation/vault state for Provider Codes. Callers act as themselves:
 *         every mutation authorises `msg.sender` against the organisation's roles
 *         or against token ownership. No registry forwarding is involved.
 *
 * @dev Abstract: the concrete contract supplies the ERC-721 ownership/transfer
 *      primitives used by the vault.
 *
 * NOTE: reference implementation, not audited.
 */
abstract contract ClueCodeOrganisation is IClueProviderCode {
    // --- Organisation / vault state ---

    struct OrgRoleData {
        mapping(address account => bool) hasRole;
        bytes32 adminRole;
        bytes32 unlockedAdminRole; // admin role restored by {unlockOrgRole}
    }

    uint256 internal _nextOrgId;
    uint248 internal _totalOrganisation;

    /// @dev Code => organisation that owns it. Zero means the code is not vaulted.
    mapping(uint32 code => uint256 organisation) internal _codeOrg;

    /// @dev org_id => role => role data.
    mapping(uint256 => mapping(bytes32 => OrgRoleData)) private _roles;

    /// @dev org_id => organisation record.
    mapping(uint256 orgId => Organisation) internal _organisations;

    /// @dev org_id => Ed25519 signers. Append-only: a signer can never be removed.
    mapping(uint256 orgId => bytes32[] signers) internal _organisationSigners;

    /// @dev Code => lifecycle status.
    mapping(uint32 code => CodeStatus) internal _codeStatus;

    // ------------------------------------------------------------------
    // Errors and events
    // ------------------------------------------------------------------

    // All errors and events emitted here are declared once in {IClueProviderCode},
    // so the Solidity interface and the deployed ABI cannot drift apart.

    // ------------------------------------------------------------------
    // Hooks supplied by the concrete code contract
    // ------------------------------------------------------------------

    /// @dev Returns the owner of the Provider Code token.
    function _codeOwner(uint256 code) internal view virtual returns (address);

    /// @dev Moves the Provider Code token between accounts, as the vault requires.
    function _transferCode(address from, address to, uint256 code) internal virtual;

    // ------------------------------------------------------------------
    // Modifiers
    // ------------------------------------------------------------------

    modifier onlyExistingOrg(uint256 orgId) {
        if (orgId == 0 || orgId > _nextOrgId) revert OrganisationNotFound(orgId);
        _;
    }

    modifier onlyOrgAdmin(uint256 orgId) {
        if (!hasOrgRole(orgId, ClueOrgRoles.ORG_ADMIN_ROLE, msg.sender)) {
            revert UnauthorizedOrgRole(orgId, ClueOrgRoles.ORG_ADMIN_ROLE, msg.sender);
        }
        _;
    }

    /// @dev Caller must hold one of the three roles of the organisation that vaulted `code`.
    modifier onlyOrgController(uint256 orgId) {
        if (!hasOrgRole(orgId, ClueOrgRoles.ORG_CONTROLLER_ROLE, msg.sender)) {
            revert UnauthorizedOrgRole(orgId, ClueOrgRoles.ORG_CONTROLLER_ROLE, msg.sender);
        }
        _;
    }

    modifier onlyCodeActor(uint32 code) {
        uint256 orgId = _codeOrg[code];
        if (orgId == 0) revert CodeNotVaulted(code);
        if (
            !hasOrgRole(orgId, ClueOrgRoles.ORG_ADMIN_ROLE, msg.sender)
                && !hasOrgRole(orgId, ClueOrgRoles.ORG_CONTROLLER_ROLE, msg.sender)
                && !hasOrgRole(orgId, ClueOrgRoles.ORG_UPDATER_ROLE, msg.sender)
        ) revert UnauthorizedOrgRole(orgId, bytes32(0), msg.sender);
        _;
    }

    // ------------------------------------------------------------------
    // Open views
    // ------------------------------------------------------------------

    function codeOrg(uint32 code) external view override returns (uint256) {
        return _codeOrg[code];
    }

    function codeStatus(uint32 code) external view override returns (CodeStatus) {
        return _codeStatus[code];
    }

    function totalOrganisation() external view override returns (uint248) {
        return _totalOrganisation;
    }

    function organisationOf(uint256 orgId)
        external
        view
        override
        onlyExistingOrg(orgId)
        returns (Organisation memory)
    {
        return _organisations[orgId];
    }

    function organisationSignersOf(uint256 orgId)
        external
        view
        override
        onlyExistingOrg(orgId)
        onlyOrgController(orgId)
        returns (bytes32[] memory)
    {
        return _organisationSigners[orgId];
    }

    function hasOrgRole(uint256 orgId, bytes32 role, address account)
        public
        view
        override
        returns (bool)
    {
        return _roles[orgId][role].hasRole[account];
    }

    // ------------------------------------------------------------------
    // Organisation / vault mutations (msg.sender is always the actor)
    // ------------------------------------------------------------------

    /// @dev Creates an organisation with `msg.sender` as its first admin.
    function createOrganisation(string calldata name, string calldata website, bytes32 signer)
        external
        override
        returns (uint256 orgId)
    {
        if (signer == bytes32(0)) revert InvalidSigner();
        if (_nextOrgId >= type(uint64).max) revert InvalidOrganisation(_nextOrgId);

        orgId = ++_nextOrgId;
        _totalOrganisation += 1;

        _organisations[orgId] = Organisation({
            id: uint64(orgId),
            name: name,
            status: OrgStatus.Active,
            website: website,
            verificationFlag: 0
        });
        _organisationSigners[orgId].push(signer);

        // The creator is the organisation's admin and also holds the two operational roles.
        _roles[orgId][ClueOrgRoles.ORG_ADMIN_ROLE].hasRole[msg.sender] = true;
        _roles[orgId][ClueOrgRoles.ORG_CONTROLLER_ROLE].hasRole[msg.sender] = true;
        _roles[orgId][ClueOrgRoles.ORG_UPDATER_ROLE].hasRole[msg.sender] = true;
        _roles[orgId][ClueOrgRoles.ORG_CONTROLLER_ROLE].adminRole = ClueOrgRoles.ORG_ADMIN_ROLE;
        _roles[orgId][ClueOrgRoles.ORG_UPDATER_ROLE].adminRole = ClueOrgRoles.ORG_ADMIN_ROLE;

        emit OrganisationCreated(orgId, msg.sender, name, website, signer);
    }

    /// @dev Adds an Ed25519 signer. `msg.sender` must hold ORG_ADMIN_ROLE in `orgId`.
    function addOrganisationSigner(uint256 orgId, bytes32 signer)
        external
        override
        onlyExistingOrg(orgId)
        onlyOrgAdmin(orgId)
    {
        if (signer == bytes32(0)) revert InvalidOrganisationSigner(orgId, signer);

        bytes32[] storage signers = _organisationSigners[orgId];
        uint256 len = signers.length;
        for (uint256 i = 0; i < len; ++i) {
            if (signers[i] == signer) revert OrganisationSignerAlreadyAdded(orgId, signer);
        }
        signers.push(signer);
        emit OrganisationSignerAdded(orgId, signer, msg.sender);
    }

    /// @dev Sets the verification flag of `orgId`. ORG_ADMIN_ROLE only.
    function setOrganisationVerificationFlag(uint256 orgId, uint32 flag)
        external
        override
        onlyExistingOrg(orgId)
        onlyOrgAdmin(orgId)
    {
        _organisations[orgId].verificationFlag = flag;
        emit OrganisationVerificationFlagSet(orgId, flag, msg.sender);
    }

    /// @dev Sets the admin role of `role` in `orgId`. ORG_ADMIN_ROLE only.
    ///      A locked role cannot be changed until it is unlocked.
    function setOrgRoleAdmin(uint256 orgId, bytes32 role, bytes32 adminRole)
        external
        override
        onlyExistingOrg(orgId)
        onlyOrgAdmin(orgId)
    {
        if (role == ClueOrgRoles.ORG_ADMIN_ROLE) revert RoleLocked(orgId, role);

        OrgRoleData storage roleData = _roles[orgId][role];
        if (roleData.adminRole == ClueOrgRoles.NO_ROLE_ADMIN) revert RoleLocked(orgId, role);

        roleData.adminRole = adminRole;
        emit OrgRoleAdminSet(orgId, role, adminRole, msg.sender);
    }

    /// @dev Locks `role` so it cannot be granted (or revoked) until {unlockOrgRole}.
    function lockOrgRole(uint256 orgId, bytes32 role)
        external
        override
        onlyExistingOrg(orgId)
        onlyOrgAdmin(orgId)
    {
        OrgRoleData storage roleData = _roles[orgId][role];
        if (roleData.adminRole == ClueOrgRoles.NO_ROLE_ADMIN) revert RoleAlreadyLocked(orgId, role);

        roleData.unlockedAdminRole = roleData.adminRole;
        roleData.adminRole = ClueOrgRoles.NO_ROLE_ADMIN;
        emit OrgRoleLocked(orgId, role, msg.sender);
    }

    /// @dev Restores the admin role that `role` had before it was locked.
    function unlockOrgRole(uint256 orgId, bytes32 role)
        external
        override
        onlyExistingOrg(orgId)
        onlyOrgAdmin(orgId)
    {
        OrgRoleData storage roleData = _roles[orgId][role];
        if (roleData.adminRole != ClueOrgRoles.NO_ROLE_ADMIN) revert RoleNotLocked(orgId, role);

        roleData.adminRole = roleData.unlockedAdminRole;
        roleData.unlockedAdminRole = bytes32(0);
        emit OrgRoleUnlocked(orgId, role, msg.sender);
    }

    /// @dev Grants `role` in `orgId` to `account`; `msg.sender` must hold its admin role.
    function grantOrgRole(uint256 orgId, bytes32 role, address account) external override {
        if (orgId == 0 || orgId > _nextOrgId) revert InvalidOrganisation(orgId);

        OrgRoleData storage roleData = _roles[orgId][role];
        bytes32 adminRole = roleData.adminRole;
        if (adminRole == ClueOrgRoles.NO_ROLE_ADMIN) revert RoleLocked(orgId, role);

        bytes32 effectiveAdmin = adminRole == bytes32(0) ? ClueOrgRoles.ORG_ADMIN_ROLE : adminRole;
        if (!hasOrgRole(orgId, effectiveAdmin, msg.sender)) {
            revert MissingOrgRole(orgId, effectiveAdmin, msg.sender);
        }

        _grantOrgRole(orgId, role, account, msg.sender);
    }

    /// @dev Revokes `role` in `orgId` from `account`; `msg.sender` must hold its admin role.
    function revokeOrgRole(uint256 orgId, bytes32 role, address account) external override {
        if (orgId == 0 || orgId > _nextOrgId) revert InvalidOrganisation(orgId);

        OrgRoleData storage roleData = _roles[orgId][role];
        bytes32 adminRole = roleData.adminRole;
        if (adminRole == ClueOrgRoles.NO_ROLE_ADMIN) revert RoleLocked(orgId, role);

        bytes32 effectiveAdmin = adminRole == bytes32(0) ? ClueOrgRoles.ORG_ADMIN_ROLE : adminRole;
        if (!hasOrgRole(orgId, effectiveAdmin, msg.sender)) {
            revert MissingOrgRole(orgId, effectiveAdmin, msg.sender);
        }

        if (roleData.hasRole[account]) {
            roleData.hasRole[account] = false;
            emit OrgRoleRevoked(orgId, role, account, msg.sender);
        }
    }

    function _grantOrgRole(uint256 orgId, bytes32 role, address account, address sender) private {
        OrgRoleData storage roleData = _roles[orgId][role];
        if (!roleData.hasRole[account]) {
            roleData.hasRole[account] = true;
            emit OrgRoleGranted(orgId, role, account, sender);
        }
    }

    /// @dev Vaults `code` into `orgId`. `msg.sender` must be an ORG_UPDATER_ROLE holder
    ///      and the owner of the Provider Code token.
    function vaultCode(uint32 code, uint256 orgId) external override {
        if (orgId == 0 || orgId > _nextOrgId) revert InvalidOrganisation(orgId);
        if (!hasOrgRole(orgId, ClueOrgRoles.ORG_UPDATER_ROLE, msg.sender)) {
            revert MissingOrgRole(orgId, ClueOrgRoles.ORG_UPDATER_ROLE, msg.sender);
        }

        uint256 currentOrg = _codeOrg[code];
        if (currentOrg != 0) revert CodeAlreadyVaulted(code, currentOrg);
        if (_codeOwner(code) != msg.sender) revert NotCodeOwner(code, msg.sender);

        _codeOrg[code] = orgId;
        emit CodeVaulted(code, orgId, msg.sender);

        _transferCode(msg.sender, address(this), uint256(code));
    }

    /// @dev Releases a Stateless code to `receiver`. `msg.sender` must hold one of the
    ///      organisation's admin/controller/updater roles.
    function releaseVaultCode(uint32 code, address receiver) external override onlyCodeActor(code) {
        if (receiver == address(0)) revert ReceiverZeroAddress();

        uint256 orgId = _codeOrg[code];

        CodeStatus current = _codeStatus[code];
        if (current != CodeStatus.Stateless) revert CodeNotStateless(code, current);

        delete _codeOrg[code];
        _codeStatus[code] = CodeStatus.Open;
        emit CodeReleased(code, orgId, receiver);

        _transferCode(address(this), receiver, uint256(code));
    }

    /// @dev Shared status write. Open is reachable only via release. Callers are
    ///      gated by organisation roles or by {ClueConstrict} in the concrete contract.
    function _setCodeStatus(uint32 code, CodeStatus newStatus) internal {
        if (newStatus == CodeStatus.Open) revert CannotSetOpenViaStatus(code);
        _codeStatus[code] = newStatus;
        emit CodeStatusSet(code, newStatus);
    }

    /// @notice Accepts safe transfers of this contract's own tokens back into the vault.
    function onERC721Received(address, address, uint256, bytes calldata)
        external
        view
        override
        returns (bytes4)
    {
        if (msg.sender != address(this)) revert InvalidERC721Sender(msg.sender);
        return IERC721Receiver.onERC721Received.selector;
    }
}
