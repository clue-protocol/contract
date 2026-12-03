// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {AccessControlDefaultAdminRules} from "@openzeppelin/contracts/access/extensions/AccessControlDefaultAdminRules.sol";
import {IERC165} from "@openzeppelin/contracts/utils/introspection/IERC165.sol";
import {IClueOrganisation, ClueOrgRoles} from "./IClueOrganisation.sol";

/**
 * @title ClueOrganisation
 * @notice Organisation records, roles and Ed25519 signers.
 * @dev Abstract base of {ClueEntities}. Provider Code custody and status live in
 *      {ClueCode}; this module is the authority it consults for vault and release roles.
 *      Callers act as themselves; there is no registry forwarding.
 */
abstract contract ClueOrganisation is AccessControlDefaultAdminRules, IClueOrganisation {
    // Storage

    struct OrgRoleData {
        mapping(address account => bool) hasRole;
        bytes32 adminRole;
        bytes32 unlockedAdminRole;
    }

    uint256 internal _nextOrgId;
    uint248 internal _totalOrganisation;

    /// @dev org_id => role => role data.
    mapping(uint256 => mapping(bytes32 => OrgRoleData)) private _roles;

    /// @dev org_id => organisation record.
    mapping(uint256 orgId => Organisation) internal _organisations;

    /// @dev org_id => number of accounts holding ORG_ADMIN_ROLE. Never allowed to reach zero.
    mapping(uint256 orgId => uint256 count) internal _orgAdminCount;

    /// @dev org_id => Ed25519 signers. Append-only.
    mapping(uint256 orgId => bytes32[] signers) internal _organisationSigners;

    /// @dev org_id => signer => true when the private key is known to be exposed.
    mapping(uint256 orgId => mapping(bytes32 signer => bool)) internal _breachedOrgSigners;

    constructor(address admin, uint48 adminDelay)
        AccessControlDefaultAdminRules(adminDelay, admin)
    {}

    // Modifiers

    modifier onlyExistingOrg(uint256 orgId) {
        _requireExistingOrg(orgId);
        _;
    }

    modifier onlyOrgAdmin(uint256 orgId) {
        if (!hasOrgRole(orgId, ClueOrgRoles.ORG_ADMIN_ROLE, msg.sender)) {
            revert UnauthorizedOrgRole(orgId, ClueOrgRoles.ORG_ADMIN_ROLE, msg.sender);
        }
        _;
    }

    // Organisation views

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

    function orgSignerExists(uint256 orgId, bytes32 signer)
        external
        view
        override
        returns (OrgSignerStatus)
    {
        if (!_isOrgSigner(orgId, signer)) return OrgSignerStatus.None;
        return _breachedOrgSigners[orgId][signer] ? OrgSignerStatus.Breached : OrgSignerStatus.Active;
    }

    function hasOrgRole(uint256 orgId, bytes32 role, address account)
        public
        view
        override
        returns (bool)
    {
        return _roles[orgId][role].hasRole[account];
    }

    // Organisation mutations

    function createOrganisation(
        string calldata name,
        string calldata website,
        bytes32 emailHash,
        bytes32 signer
    ) external override returns (uint256 orgId) {
        if (signer == bytes32(0)) revert InvalidSigner();
        if (_nextOrgId >= type(uint64).max) revert InvalidOrganisation(_nextOrgId);

        orgId = ++_nextOrgId;
        unchecked {
            ++_totalOrganisation;
        }

        _organisations[orgId] = Organisation({
            id: uint64(orgId),
            name: name,
            status: OrgStatus.Active,
            website: website,
            emailHash: emailHash,
            verificationFlag: 0
        });
        _organisationSigners[orgId].push(signer);

        _roles[orgId][ClueOrgRoles.ORG_ADMIN_ROLE].hasRole[msg.sender] = true;
        _roles[orgId][ClueOrgRoles.ORG_CONTROLLER_ROLE].hasRole[msg.sender] = true;
        _roles[orgId][ClueOrgRoles.ORG_UPDATER_ROLE].hasRole[msg.sender] = true;
        _roles[orgId][ClueOrgRoles.ORG_CONTROLLER_ROLE].adminRole = ClueOrgRoles.ORG_ADMIN_ROLE;
        _roles[orgId][ClueOrgRoles.ORG_UPDATER_ROLE].adminRole = ClueOrgRoles.ORG_ADMIN_ROLE;
        _orgAdminCount[orgId] = 1;

        emit OrganisationCreated(orgId, msg.sender, name, website, emailHash, signer);
    }

    function addOrganisationSigner(uint256 orgId, bytes32 signer)
        external
        override
        onlyExistingOrg(orgId)
        onlyOrgAdmin(orgId)
    {
        _requireActiveOrg(orgId);
        if (signer == bytes32(0)) revert InvalidOrganisationSigner(orgId, signer);
        if (_isOrgSigner(orgId, signer)) revert OrganisationSignerAlreadyAdded(orgId, signer);

        _organisationSigners[orgId].push(signer);
        emit OrganisationSignerAdded(orgId, signer, msg.sender);
    }

    function updateOrganisation(
        uint256 orgId,
        string calldata name,
        string calldata website,
        bytes32 emailHash
    ) external override onlyExistingOrg(orgId) onlyOrgAdmin(orgId) {
        _requireActiveOrg(orgId);

        Organisation storage organisation = _organisations[orgId];
        organisation.name = name;
        organisation.website = website;
        organisation.emailHash = emailHash;

        emit OrganisationUpdated(orgId, name, website, emailHash, msg.sender);
    }

    function markOrgSignerBreached(uint256 orgId, bytes32 signer)
        external
        override
        onlyExistingOrg(orgId)
        onlyOrgAdmin(orgId)
    {
        if (!_isOrgSigner(orgId, signer)) revert OrgSignerNotFound(orgId, signer);

        _breachedOrgSigners[orgId][signer] = true;
        emit OrgSignerBreached(orgId, signer, msg.sender);
    }

    function setOrganisationStatus(uint256 orgId, OrgStatus newStatus)
        external
        override
        onlyExistingOrg(orgId)
        onlyRole(DEFAULT_ADMIN_ROLE)
    {
        _setOrganisationStatus(orgId, newStatus);
    }

    function archiveOrganisation(uint256 orgId)
        external
        override
        onlyExistingOrg(orgId)
        onlyRole(DEFAULT_ADMIN_ROLE)
    {
        _setOrganisationStatus(orgId, OrgStatus.Archived);
    }

    function setOrganisationVerificationFlag(uint256 orgId, uint32 flag)
        external
        override
        onlyExistingOrg(orgId)
        onlyRole(DEFAULT_ADMIN_ROLE)
    {
        _organisations[orgId].verificationFlag = flag;
        emit OrganisationVerificationFlagSet(orgId, flag, msg.sender);
    }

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

    function lockOrgRole(uint256 orgId, bytes32 role)
        external
        override
        onlyExistingOrg(orgId)
        onlyOrgAdmin(orgId)
    {
        if (role == ClueOrgRoles.ORG_ADMIN_ROLE) revert RoleLocked(orgId, role);

        OrgRoleData storage roleData = _roles[orgId][role];
        if (roleData.adminRole == ClueOrgRoles.NO_ROLE_ADMIN) revert RoleAlreadyLocked(orgId, role);

        roleData.unlockedAdminRole = roleData.adminRole;
        roleData.adminRole = ClueOrgRoles.NO_ROLE_ADMIN;
        emit OrgRoleLocked(orgId, role, msg.sender);
    }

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

    function grantOrgRole(uint256 orgId, bytes32 role, address account) external override {
        _requireActiveOrg(orgId);

        OrgRoleData storage roleData = _roles[orgId][role];
        bytes32 adminRole = roleData.adminRole;
        if (adminRole == ClueOrgRoles.NO_ROLE_ADMIN) revert RoleLocked(orgId, role);

        bytes32 effectiveAdmin = adminRole == bytes32(0) ? ClueOrgRoles.ORG_ADMIN_ROLE : adminRole;
        if (!hasOrgRole(orgId, effectiveAdmin, msg.sender)) {
            revert MissingOrgRole(orgId, effectiveAdmin, msg.sender);
        }

        if (!roleData.hasRole[account]) {
            roleData.hasRole[account] = true;
            if (role == ClueOrgRoles.ORG_ADMIN_ROLE) {
                _orgAdminCount[orgId] += 1;
            }
            emit OrgRoleGranted(orgId, role, account, msg.sender);
        }
    }

    /// @dev Revocation stays available on archived organisations so access can be wound down.
    function revokeOrgRole(uint256 orgId, bytes32 role, address account) external override {
        _requireExistingOrg(orgId);

        OrgRoleData storage roleData = _roles[orgId][role];
        bytes32 adminRole = roleData.adminRole;
        if (adminRole == ClueOrgRoles.NO_ROLE_ADMIN) revert RoleLocked(orgId, role);

        bytes32 effectiveAdmin = adminRole == bytes32(0) ? ClueOrgRoles.ORG_ADMIN_ROLE : adminRole;
        if (!hasOrgRole(orgId, effectiveAdmin, msg.sender)) {
            revert MissingOrgRole(orgId, effectiveAdmin, msg.sender);
        }

        if (roleData.hasRole[account]) {
            if (role == ClueOrgRoles.ORG_ADMIN_ROLE) {
                if (_orgAdminCount[orgId] <= 1) {
                    revert CannotRemoveLastOrgAdmin(orgId, account);
                }
                _orgAdminCount[orgId] -= 1;
            }
            roleData.hasRole[account] = false;
            emit OrgRoleRevoked(orgId, role, account, msg.sender);
        }
    }

    // Internal helpers

    modifier onlyOrgController(uint256 orgId) {
        if (!hasOrgRole(orgId, ClueOrgRoles.ORG_CONTROLLER_ROLE, msg.sender)) {
            revert UnauthorizedOrgRole(orgId, ClueOrgRoles.ORG_CONTROLLER_ROLE, msg.sender);
        }
        _;
    }

    function _isOrgSigner(uint256 orgId, bytes32 signer) internal view returns (bool) {
        bytes32[] storage signers = _organisationSigners[orgId];
        uint256 len = signers.length;
        for (uint256 i = 0; i < len; ++i) {
            if (signers[i] == signer) return true;
        }
        return false;
    }

    function _setOrganisationStatus(uint256 orgId, OrgStatus newStatus) internal {
        if (newStatus == OrgStatus.None) revert InvalidOrganisationStatus(orgId, newStatus);

        OrgStatus current = _organisations[orgId].status;
        if (current == newStatus) return;

        _organisations[orgId].status = newStatus;
        emit OrganisationStatusSet(orgId, newStatus, msg.sender);
    }

    function _requireExistingOrg(uint256 orgId) private view {
        if (orgId == 0 || orgId > _nextOrgId) revert OrganisationNotFound(orgId);
    }

    /// @dev Archived organisations are read-only for growth. Revocation, breach marking
    ///      and code release stay available for wind-down.
    function _requireActiveOrg(uint256 orgId) private view {
        _requireExistingOrg(orgId);
        OrgStatus status = _organisations[orgId].status;
        if (status != OrgStatus.Active) revert OrganisationNotActive(orgId, status);
    }

    // ERC-165

    function supportsInterface(bytes4 id)
        public
        view
        virtual
        override(AccessControlDefaultAdminRules, IERC165)
        returns (bool)
    {
        return id == type(IClueOrganisation).interfaceId || super.supportsInterface(id);
    }
}
