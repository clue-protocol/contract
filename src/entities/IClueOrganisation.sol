// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {IERC165} from "@openzeppelin/contracts/utils/introspection/IERC165.sol";

/**
 * @title IClueOrganisation
 * @notice Organisation records, roles, signers and administration surface.
 * @dev {ClueCode} consults {hasOrgRole} for vault and release authority.
 */
interface IClueOrganisation is IERC165 {
    /// @notice Status of an organisation. `None` is never a valid target.
    enum OrgStatus {
        None,
        Active,
        Archived
    }

    /// @notice Status of an Ed25519 signer registered for an organisation.
    enum OrgSignerStatus {
        None,
        Active,
        Breached
    }

    /// @notice On-chain organisation record.
    struct Organisation {
        uint64 id;
        string name;
        OrgStatus status;
        string website;
        bytes32 emailHash;      // keccak256(email), computed off-chain
        uint32 verificationFlag;
    }

    // Events

    event OrganisationCreated(
        uint256 indexed orgId,
        address indexed creator,
        string name,
        string website,
        bytes32 emailHash,
        bytes32 signer
    );
    event OrganisationSignerAdded(uint256 indexed orgId, bytes32 indexed signer, address indexed sender);
    event OrgSignerBreached(uint256 indexed orgId, bytes32 indexed signer, address indexed sender);
    event OrganisationStatusSet(uint256 indexed orgId, OrgStatus status, address indexed sender);
    event OrganisationVerificationFlagSet(uint256 indexed orgId, uint32 flag, address indexed sender);
    event OrganisationUpdated(
        uint256 indexed orgId,
        string name,
        string website,
        bytes32 emailHash,
        address indexed sender
    );
    event OrgRoleGranted(uint256 indexed orgId, bytes32 indexed role, address indexed account, address sender);
    event OrgRoleRevoked(uint256 indexed orgId, bytes32 indexed role, address indexed account, address sender);
    event OrgRoleAdminSet(uint256 indexed orgId, bytes32 indexed role, bytes32 indexed adminRole, address sender);
    event OrgRoleLocked(uint256 indexed orgId, bytes32 indexed role, address indexed sender);
    event OrgRoleUnlocked(uint256 indexed orgId, bytes32 indexed role, address indexed sender);

    // Errors

    error OrganisationNotFound(uint256 orgId);
    error InvalidOrganisation(uint256 orgId);
    error UnauthorizedOrgRole(uint256 orgId, bytes32 role, address account);
    error RoleLocked(uint256 orgId, bytes32 role);
    error RoleAlreadyLocked(uint256 orgId, bytes32 role);
    error RoleNotLocked(uint256 orgId, bytes32 role);
    error MissingOrgRole(uint256 orgId, bytes32 adminRole, address account);
    error InvalidSigner();
    error InvalidOrganisationSigner(uint256 orgId, bytes32 signer);
    error OrganisationSignerAlreadyAdded(uint256 orgId, bytes32 signer);
    error OrgSignerNotFound(uint256 orgId, bytes32 signer);
    error InvalidOrganisationStatus(uint256 orgId, OrgStatus status);
    error OrganisationNotActive(uint256 orgId, OrgStatus status);
    error CannotRemoveLastOrgAdmin(uint256 orgId, address account);

    // Views

    function totalOrganisation() external view returns (uint248);

    function organisationOf(uint256 orgId) external view returns (Organisation memory);

    /// @notice All Ed25519 signers of `orgId`. ORG_CONTROLLER_ROLE only.
    function organisationSignersOf(uint256 orgId) external view returns (bytes32[] memory);

    function orgSignerExists(uint256 orgId, bytes32 signer) external view returns (OrgSignerStatus);

    function hasOrgRole(uint256 orgId, bytes32 role, address account) external view returns (bool);

    // Organisation mutations

    /// @notice Creates an organisation. `emailHash` is the off-chain hash of its email.
    function createOrganisation(
        string calldata name,
        string calldata website,
        bytes32 emailHash,
        bytes32 signer
    ) external returns (uint256 orgId);

    function addOrganisationSigner(uint256 orgId, bytes32 signer) external;

    /// @notice Updates an organisation's name, website and email hash. Admin only.
    function updateOrganisation(
        uint256 orgId,
        string calldata name,
        string calldata website,
        bytes32 emailHash
    ) external;

    function markOrgSignerBreached(uint256 orgId, bytes32 signer) external;

    /// @notice `OrgStatus.None` is not a valid target.
    function setOrganisationStatus(uint256 orgId, OrgStatus newStatus) external;

    function archiveOrganisation(uint256 orgId) external;

    function setOrganisationVerificationFlag(uint256 orgId, uint32 flag) external;

    function grantOrgRole(uint256 orgId, bytes32 role, address account) external;

    function revokeOrgRole(uint256 orgId, bytes32 role, address account) external;

    function setOrgRoleAdmin(uint256 orgId, bytes32 role, bytes32 adminRole) external;

    function lockOrgRole(uint256 orgId, bytes32 role) external;

    function unlockOrgRole(uint256 orgId, bytes32 role) external;
}

/**
 * @title ClueOrgRoles
 * @notice Role identifiers for organisation-scoped access control.
 */
library ClueOrgRoles {
    /// @dev Admin role: roles with no explicit admin resolve to this role.
    bytes32 internal constant ORG_ADMIN_ROLE = bytes32(0);

    /// @dev May release a vaulted code and read the signer list.
    bytes32 internal constant ORG_CONTROLLER_ROLE = keccak256("ORG_CONTROLLER_ROLE");

    /// @dev May vault a code into its organisation.
    bytes32 internal constant ORG_UPDATER_ROLE = keccak256("ORG_UPDATER_ROLE");

    /// @dev Sentinel admin role: a role with this admin cannot be granted publicly.
    bytes32 internal constant NO_ROLE_ADMIN = bytes32(type(uint256).max);
}
