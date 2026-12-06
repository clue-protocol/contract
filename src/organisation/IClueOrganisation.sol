// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {IERC165} from "@openzeppelin/contracts/utils/introspection/IERC165.sol";
import {IClueSigners} from "../zmodules/signers/IClueSigners.sol";

/**
 * @title IClueOrganisation
 * @notice Organisation record, role, signer and upload-commitment surface.
 * @dev One deployed {ClueOrganisation} represents exactly one organisation. The
 *      organisation id is generated and owned by {ClueTreasury}, never by this
 *      contract, so this interface exposes no id.
 *
 *      Roles are OpenZeppelin AccessControl roles:
 *        - {ClueOrgRoles.ORG_ADMIN_ROLE}      == DEFAULT_ADMIN_ROLE
 *        - {ClueOrgRoles.ORG_CONTROLLER_ROLE} == keccak256("ORG_CONTROLLER_ROLE")
 *        - {ClueOrgRoles.ORG_UPDATER_ROLE}    == keccak256("ORG_UPDATER_ROLE")
 *      The implementation inherits AccessControlEnumerable. Its role functions
 *      (`grantRole`, `revokeRole`, `hasRole`, ...) are intentionally not re-declared
 *      here: combining AccessControlEnumerable with IAccessControlEnumerable in one
 *      inheritance graph is a Solidity C3 conflict. Use IAccessControl to call them.
 *
 *      The Ed25519 signer surface is inherited from {IClueSigners}.
 *
 *      Independent systems (validators, events managers) are not registered on-chain.
 *      The organisation stores a sentinel registry URI instead; the Clue Authenticator
 *      fetches that URI and applies whatever rules it serves. Organisation signatures use
 *      Ed25519; independent systems authenticate with their ECDSA crypto address.
 *
 *      Off-chain uploads are committed per Provider Code and per explicit version as a
 *      single keccak256 hash. The history is append-only: a version can be written once.
 *
 *      Custody, provider-code status and the executor registry live in {ClueTreasury};
 *      capacity, zones and partitions live in ClueRegistry.
 *
 *      NOTE: reference implementation, not audited.
 */
interface IClueOrganisation is IERC165, IClueSigners {
    /// @notice Status of an organisation. `None` is never a valid target.
    enum OrgStatus {
        None,
        Active,
        Archived
    }

    /// @notice On-chain organisation record.
    struct Organisation {
        string name;
        OrgStatus status;
        string website;
        bytes32 emailHash; // keccak256(email), computed off-chain
        uint32 verificationFlag;
    }

    // Events

    event OrganisationCreated(
        address indexed organisation,
        address indexed creator,
        string name,
        string website,
        bytes32 emailHash,
        bytes32 signer
    );
    event OrganisationUpdated(
        address indexed organisation,
        string name,
        string website,
        bytes32 emailHash,
        address indexed sender
    );
    event OrganisationStatusSet(
        address indexed organisation, OrgStatus status, address indexed sender
    );
    event OrganisationVerificationFlagSet(
        address indexed organisation, uint32 flag, address indexed sender
    );
    event CodeUploadHashed(
        uint32 indexed code, uint32 indexed version, bytes32 hash, address indexed sender
    );
    event SentinelRegistryURISet(
        address indexed organisation, string uri, address indexed sender
    );

    // Errors

    error InvalidOrganisationOwner();
    error InvalidOrganisationStatus(OrgStatus status);
    error OrganisationNotActive(OrgStatus status);
    error CannotRemoveLastOrgAdmin(address account);
    error InvalidCode();
    error InvalidUploadHash();
    error UploadAlreadyHashed(uint32 code, uint32 version);

    // Organisation views

    /// @notice The organisation record.
    function organisation() external view returns (Organisation memory);

    /// @notice URI of the off-chain rules read by the Clue Authenticator.
    /// @dev Empty when no registry is configured, which denies every independent system.
    function sentinelRegistryURI() external view returns (string memory);

    // Upload commitments

    /// @notice The stored hash for `code` at `version`; zero when unset.
    function hashedUploadOf(uint32 code, uint32 version) external view returns (bytes32);

    /// @notice True when `hash` is the stored, non-zero hash for `code` at `version`.
    function verifyUpload(uint32 code, uint32 version, bytes32 hash) external view returns (bool);

    // Organisation mutations

    /// @notice Updates the name, website and email hash. ORG_ADMIN_ROLE, active only.
    function updateOrganisation(
        string calldata name,
        string calldata website,
        bytes32 emailHash
    ) external;

    /// @notice `OrgStatus.None` is not a valid target. ORG_ADMIN_ROLE.
    function setOrganisationStatus(OrgStatus newStatus) external;

    /// @notice Sets the status to Archived. ORG_ADMIN_ROLE.
    function archiveOrganisation() external;

    /// @notice Sets the verification flag. ORG_ADMIN_ROLE, active only.
    function setOrganisationVerificationFlag(uint32 flag) external;

    /// @notice Sets the off-chain sentinel registry URI. ORG_ADMIN_ROLE, active only.
    /// @dev The URI is opaque to the contract; it can serve any rules to the Clue
    ///      Authenticator. Setting it to the empty string disables independent systems.
    function setSentinelRegistryURI(string calldata uri) external;

    /// @notice Records the hash of an off-chain upload. ORG_UPDATER_ROLE, active only.
    /// @dev Append-only: writing an existing `code`+`version` pair reverts.
    function setHashedUpload(uint32 code, uint32 version, bytes32 hash) external;
}

/**
 * @title ClueOrgRoles
 * @notice Role identifiers for organisation-scoped access control.
 */
library ClueOrgRoles {
    /// @dev Organisation admin. Maps to OpenZeppelin's DEFAULT_ADMIN_ROLE.
    bytes32 internal constant ORG_ADMIN_ROLE = bytes32(0);

    /// @dev May read the signer list, vault a code and release a vaulted code.
    bytes32 internal constant ORG_CONTROLLER_ROLE = keccak256("ORG_CONTROLLER_ROLE");

    /// @dev May record off-chain upload hashes.
    bytes32 internal constant ORG_UPDATER_ROLE = keccak256("ORG_UPDATER_ROLE");
}
