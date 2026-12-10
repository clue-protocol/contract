// SPDX-License-Identifier: BSD-3-Clause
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
 *        - {ClueOrgRoles.ORG_ADMIN_ROLE}              == DEFAULT_ADMIN_ROLE
 *        - {ClueOrgRoles.ORG_CONTROLLER_ROLE}         == keccak256("ORG_CONTROLLER_ROLE")
 *        - {ClueOrgRoles.ORG_UPDATER_ROLE}            == keccak256("ORG_UPDATER_ROLE")
 *        - {ClueOrgRoles.ORG_ARCHIVE_CONTROLLER_ROLE} == keccak256("ORG_ARCHIVE_CONTROLLER_ROLE")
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

    /// @notice Human-readable details of a Static Provider Code.
    /// @dev Stored only by the organisation. {ClueTreasury} stores the keccak256
    ///      checksum of this struct instead of duplicating the strings, so the
    ///      organisation event log is the source of the human-readable data.
    struct Static {
        uint32 Code;
        string Name;
        string Network;
    }

    /// @notice Human-readable details of a Route Provider Code.
    /// @dev A Route has no `Network` of its own: it serves the networks of the Static
    ///      codes linked to it. Stored only by the organisation; {ClueTreasury} stores
    ///      the keccak256 checksum of this struct.
    struct Route {
        uint32 Code;
        string Name;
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
    event StaticCodeRegistered(
        uint32 indexed code,
        string name,
        string network,
        bytes32 checksum,
        address indexed sender
    );
    event RouteCodeRegistered(
        uint32 indexed code, string name, bytes32 checksum, address indexed sender
    );
    event StaticCodesLinked(uint32 indexed routeCode, uint32[] code, address indexed sender);
    event StaticCodesUnlinked(uint32 indexed routeCode, uint32[] code, address indexed sender);
    event SentinelRegistryURISet(
        address indexed organisation, string uri, address indexed sender
    );

    // Errors

    error InvalidOrganisationOwner();
    error InvalidTreasury();
    error OrganisationNotActive(OrgStatus status);
    error OrganisationNotArchived(OrgStatus status);
    error CannotRemoveLastOrgAdmin(address account);
    error CannotRemoveLastArchiveController(address account);
    error InvalidCode();
    error CodeNotRegistered(uint32 code);
    error CodeNotVaulted(uint32 code);
    error CodeAlreadyRegistered(uint32 code);
    error InvalidUploadHash();
    error InvalidUploadVersion(uint32 code, uint32 expected, uint32 got);
    error UploadAlreadyHashed(uint32 code, uint32 version);
    error StaticCodeAlreadyRegistered(uint32 code);
    error RouteCodeAlreadyRegistered(uint32 code);
    error RouteNetworkAlreadyLinked(uint32 routeCode, uint32 staticCode, string network);
    error RouteLinkedToItself(uint32 code);
    error EmptyCodeList();
    error BatchTooLarge(uint256 count, uint256 max);
    error DuplicateCodeInBatch(uint32 code);

    // Organisation views

    /// @notice The organisation record.
    function organisation() external view returns (Organisation memory);

    /// @notice URI of the off-chain rules read by the Clue Authenticator.
    /// @dev Empty when no registry is configured, which denies every independent system.
    function sentinelRegistryURI() external view returns (string memory);

    /// @notice The stored human-readable details of Static Provider Code `code`.
    /// @dev Zero fields when the code has not been registered by this organisation.
    function staticCodeOf(uint32 code) external view returns (Static memory);

    /// @notice The stored human-readable details of Route Provider Code `code`.
    /// @dev Zero fields when the code has not been registered by this organisation.
    function routeOf(uint32 code) external view returns (Route memory);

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

    /// @notice Sets the status to Archived. ORG_ADMIN_ROLE.
    /// @dev Archiving disables every active-only entry point in this contract. It is
    ///      reversible only through {unarchiveOrganisation}.
    function archiveOrganisation() external;

    /// @notice Sets the status back to Active. ORG_ARCHIVE_CONTROLLER_ROLE only.
    /// @dev Only an archived organisation can be unarchived. This is the only path from
    ///      `Archived` back to `Active`, so organisation admins cannot reverse archiving.
    function unarchiveOrganisation() external;

    /// @notice Sets the verification flag. ORG_ADMIN_ROLE, active only.
    function setOrganisationVerificationFlag(uint32 flag) external;

    /// @notice Sets the off-chain sentinel registry URI. ORG_ADMIN_ROLE, active only.
    /// @dev The URI is opaque to the contract; it can serve any rules to the Clue
    ///      Authenticator. Setting it to the empty string disables independent systems.
    function setSentinelRegistryURI(string calldata uri) external;

    /// @notice Records the hash of an off-chain upload. ORG_UPDATER_ROLE, active only.
    /// @dev Append-only and sequential per code: the first version is `1`, and every later
    ///      version must be the previous one plus one ({InvalidUploadVersion} otherwise).
    ///      `code` must already be registered by this organisation as a Static or Route;
    ///      otherwise it reverts with {CodeNotRegistered}.
    function setHashedUpload(uint32 code, uint32 version, bytes32 hash) external;

    // Provider registration (forwarded to the treasury via the immutable treasury reference)

    /// @notice Registers a vaulted Static Provider Code on behalf of the caller and
    ///         records its human-readable details. The caller must hold
    ///         ORG_CONTROLLER_ROLE and the organisation must be Active.
    /// @dev Reads `treasury.codeStatus(code)` first: anything other than `Vault` reverts
    ///      (`CodeAlreadyRegistered` for `Stateless`/`Active`/`Archived`, `CodeNotVaulted`
    ///      for `Open`). It then rejects a code already recorded locally as a Static or
    ///      Route, stores `details`, emits {StaticCodeRegistered} and forwards the
    ///      keccak256 checksum of the struct and `details.Network` to
    ///      {ClueTreasury.registerStaticCode}. The treasury verifies ownership and vault
    ///      custody, requires the network to be approved, stores the checksum and network,
    ///      and stamps the current block number. A code can be registered once.
    function registerStaticCode(Static calldata details) external;

    /// @notice Registers a vaulted Provider (Route) code and the Static codes it serves on
    ///         behalf of the caller, recording all their details. The caller must hold
    ///         ORG_CONTROLLER_ROLE and the organisation must be Active.
    /// @dev Reads `treasury.codeStatus` for the Route and for every linked Static; each
    ///      must be `Vault` (`CodeAlreadyRegistered` / `CodeNotVaulted` otherwise). A Route
    ///      has no network of its own. Every `Static` in `statics` must be new to this
    ///      organisation and not already registered as a Route (a code is either a Static
    ///      or a Route, never both), and no two of them may report the same `Network` string
    ///      (exact match), and no linked Static may use the Route's own code
    ///      ({RouteLinkedToItself}). Each Static is stored and emits
    ///      {StaticCodeRegistered}; the Route is stored and emits {RouteCodeRegistered}.
    ///      Forwards to
    ///      {ClueTreasury.registerRouteCode} with the Route checksum and the matching
    ///      Static networks and checksums, which registers the Route and all linked
    ///      Statics in one transaction, requires each network to be approved, and stamps
    ///      them with one block number. Linked Statics remain independent. Linked count
    ///      is capped by the Route code's grade, enforced by the treasury.
    function registerRouteCode(Route calldata details, Static[] calldata statics) external;

    /// @notice Registers a batch of vaulted Static Provider Codes and records their
    ///         human-readable details. The caller must hold ORG_CONTROLLER_ROLE and the
    ///         organisation must be Active.
    /// @dev Every `statics[i]` must be `Vault` according to the treasury; already
    ///      registered codes revert as in {registerStaticCode}. A batch may hold at most
    ///      50 codes and must not repeat a code. Each Static is stored and emits
    ///      {StaticCodeRegistered}; the treasury registers the whole batch with one
    ///      {ClueTreasury.StaticCodesRegistered} event.
    function registerStaticCodes(Static[] calldata statics) external;

    /// @notice Links already-registered Static Provider Codes to an already-registered
    ///         Route code. The caller must hold ORG_CONTROLLER_ROLE and the organisation
    ///         must be Active.
    /// @dev Both the Route and every Static must already be registered by this
    ///      organisation and be `Stateless` in the treasury. Each Static may be linked to
    ///      one Route only, no two Statics on a Route may share a network, and the total
    ///      link count is capped by the Route grade. A batch may hold at most 50 codes and
    ///      must not repeat a code. Emits {StaticCodesLinked}.
    function linkStaticCodes(uint32 routeCode, uint32[] calldata staticCodes) external;

    /// @notice Detaches already-linked Static Provider Codes from a Route. The caller
    ///         must hold ORG_CONTROLLER_ROLE and the organisation must be Active.
    /// @dev The Route must be `Stateless` or `Archived` and every Static must be
    ///      `Stateless` and currently linked to `routeCode`; an `Active` Route's links are
    ///      immutable. Unlinking lets each Static be linked to another Route later. Emits
    ///      {StaticCodesUnlinked}.
    function unlinkStaticCodes(uint32 routeCode, uint32[] calldata staticCodes) external;

    /// @notice Archives a registered (`Stateless` or `Active`) Provider Code owned by
    ///         this organisation.
    /// @dev ORG_ADMIN_ROLE, active only. Forwards to {ClueTreasury.archiveCode}; the
    ///      treasury enforces that this organisation owns the code and that it is
    ///      registered, moving it to `Archived` (terminal).
    function archiveCode(uint32 code) external;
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

    /// @dev May unarchive the organisation. It has no other permission.
    bytes32 internal constant ORG_ARCHIVE_CONTROLLER_ROLE =
        keccak256("ORG_ARCHIVE_CONTROLLER_ROLE");
}
