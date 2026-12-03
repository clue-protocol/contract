// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {IERC165} from "@openzeppelin/contracts/utils/introspection/IERC165.sol";
import {ClueAccounts} from "./ClueAccounts.sol";

/**
 * @title IClueRegistry
 * @notice Interface and shared types of the Clue Protocol on-chain registry.
 * @dev {ClueRegistry} also inherits {ClueAccounts}, so the deployed ABI additionally
 *      contains the account registration and validation functions declared there. They
 *      are deliberately not redeclared here: the interface describes the registry's own
 *      surface, while ClueAccounts remains the single source of truth for its own API.
 */
interface IClueRegistry is IERC165 {
    // Types

    /// @notice Confirmation state of a Provider Code's accepted commit.
    enum CommitStatus { None, Success }

    /// @notice Route provenance for an atomically updated Static code.
    struct InfectedBy {
        uint32 routeCode;    // zero when not infected
        uint32 routeVersion; // zero when not infected
    }

    /// @notice On-chain registry anchor for one Provider Code.
    struct ChainRegistry {
        uint32 providerCode;
        string providerName;
        uint8 providerType;          // ProviderType: Static or Route

        // --- roots ---
        bytes32 root;                // combined RootHash accepted on-chain
        bytes32 prevRoot;            // previous accepted root (chain continuity)
        bytes32 totalAccountHash;    // account hash
        bytes32 organisationSigner;  // Ed25519 public key of the owning organisation

        // --- versioning ---
        uint32 version;              // current confirmed version
        uint32 prevVersion;
        CommitStatus status;         // None / Success

        // --- commit window ---
        uint64 commitSequence;       // first Count in the version
        uint64 commitSequenceEnd;    // last Count in the version
        uint32 updatedSerialCount;   // serials touched by this version
        uint64 serialCount;          // live occupancy (CREATE +1, DELETE -1)

        // --- route / static atomicity ---
        InfectedBy infectedBy;       // Route code + Route version, zero if none

        // --- validator approval ---
        uint256[] validatorsID;      // validator ids that signed
        uint32 approvalCount;
        uint32 required;             // threshold at confirmation time

        // --- anchoring evidence ---
        uint64 blockNumber;          // uint64(block.number)
        uint64 timeStamp;            // uint48(block.timestamp)
    }

    /// @notice Compact commit record for a Provider Code.
    struct ChainRecord {
        bytes32 root;
        uint32 version;
        uint32 providerCode;
        uint64 commitSequence;
        uint64 serialCount;
        bytes32 organisationSigner;
    }

    /// @notice Trusted on-chain anchor returned by {resolve}.
    struct ResolveResult {
        bytes32 root;               // current confirmed root
        uint64 version;             // current confirmed version
        uint64 position;
        uint8 providerType;         // 0 - Static, 1 - Route
        bytes32 organisationSigner; // organisation Ed25519 public key
    }

    // Errors

    /// @dev No chain record is stored for `code`.
    error UnknownProviderCode(uint32 code);

    /// @dev The chain has no confirmed root yet.
    error NoConfirmedRoot(uint32 code);

    /// @dev No leaf was supplied to {resolve}.
    error EmptyLeaf();

    /// @dev An account passed to an update is already registered in {ClueAccounts}.
    error AccountAlreadyRegistered(bytes32 leaf);

    /// @dev The new chain version does not follow the stored version.
    error InvalidChainVersion(uint32 code, uint32 expected, uint32 got);

    /// @dev A batch update was called with no chain records.
    error EmptyUpdateBatch();

    /// @dev The chain and account batch lengths differ.
    error UpdateBatchLengthMismatch();

    /// @dev `code` is not vaulted in ClueCode.
    error RegistryCodeNotVaulted(uint32 code);

    /// @dev `code` is not in the required lifecycle state for this update.
    error RegistryInvalidCodeStatus(uint32 code, uint8 current);

    /// @dev `code` has no provider configuration.
    error RegistryProviderNotConfigured(uint32 code);

    /// @dev The chain record's provider type does not match the configured provider.
    error RegistryProviderTypeMismatch(uint32 code, uint8 expected, uint8 got);

    /// @dev The organisation signer is missing, breached, or not registered for the owning org.
    error RegistryInvalidOrganisationSigner(uint256 orgId, bytes32 signer);

    /// @dev The organisation owning the code is not active.
    error RegistryOrganisationNotActive(uint256 orgId);

    /// @dev The incoming chain record fails root/version continuity or status checks.
    error RegistryInvalidChainRecord(uint32 code);

    /// @dev The same provider code appears more than once in a batch update.
    error RegistryDuplicateProviderCode(uint32 code);

    // Events

    /// @notice A confirmed chain record became current for `code`.
    event ChainUpdated(uint32 indexed code, uint32 indexed version, bytes32 root);

    /// @notice The previous current record of `code` was written to the version history.
    event ChainRecordArchived(uint32 indexed code, uint32 indexed version, bytes32 root);

    /// @notice A record older than the retention window was removed from the history.
    event ChainRecordPruned(uint32 indexed code, uint32 indexed version);

    // Functions

    /**
     * @notice Returns the trusted on-chain anchor for `code`, for off-chain resolve
     *         comparison. The leaf must be registered in the inherited {ClueAccounts}
     *         record; account authenticity is verified client-side.
     * @dev View, no inclusion proof and no Ed25519 verification. `leaf` is either the
     *      32-byte account leaf hash, or its preimage, which is hashed with keccak256.
     * @param code Provider Code to resolve.
     * @param leaf Registered leaf hash, or the bytes to hash into one.
     */
    function resolve(uint32 code, bytes calldata leaf)
        external
        view
        returns (ResolveResult memory);

    /**
     * @notice Returns the current confirmed record of `code`.
     * @dev Zero-valued when no record has been confirmed yet.
     */
    function chainOf(uint32 code) external view returns (ChainRegistry memory);

    /**
     * @notice Returns the archived record of `code` at `version`.
     * @dev Only the most recent versions are retained; an unknown or pruned version
     *      returns a zero-valued record.
     */
    function chainRecord(uint32 code, uint32 version) external view returns (ChainRecord memory);

    /**
     * @notice Maps an SMT position to its nine-digit Clue serial.
     * @dev Reverts when `position` is outside `[1, 888,888,889]`, the range that maps to
     *      `[111,111,111, 999,999,999]`. Mirrors the Go `pack` reference.
     */
    function serialOfPosition(uint64 position) external pure returns (uint32);

    /**
     * @notice Confirms one Provider Code record and registers its accounts.
     * @dev Callable only by an anchor contract holding the {IClueAnchor} constrict role.
     *      The record must satisfy, in order: `status == Success`, a non-zero root, a
     *      vaulted code, a `Stateless` code on the first update or `Active` afterwards,
     *      `prevVersion == current.version` and `prevRoot == current.root`, an active
     *      organisation, an active non-breached organisation signer and a configured
     *      provider whose type matches `chain.providerType`.
     *
     *      The version must be 1 on the first update and the stored version plus one
     *      afterwards. A `Stateless` code becomes `Active` on its first confirmed update.
     *      The previous current record is archived and, once outside the retention window,
     *      the oldest record is pruned.
     *
     *      Each account must carry `leaf == keccak256(abi.encodePacked(position, accountHash))`
     *      and a position in `[1, 888,888,889]`. Reverts if an account is already
     *      registered or appears twice in the same batch.
     * @param chain    Confirmed chain record.
     * @param accounts Accounts to register with the update; may be empty.
     */
    function update(ChainRegistry calldata chain, ClueAccounts.Account[] calldata accounts)
        external;

    /**
     * @notice Confirms several Provider Code records and registers their accounts.
     * @dev Same rules as {update}, applied per pair. `chains` and `accounts` must have the
     *      same non-zero length. Reverts as a whole if any pair fails.
     * @param chains   Confirmed chain records.
     * @param accounts Accounts to register for each chain, at the same index.
     */
    function updateBatch(
        ChainRegistry[] calldata chains,
        ClueAccounts.Account[][] calldata accounts
    ) external;

    // Constrict administration

    /// @notice Grants `account` the constrict role of `interfaceId`. Owner only.
    function grantConstrictRole(bytes4 interfaceId, address account) external;

    /// @notice Revokes the constrict role of `interfaceId` from `account`. Owner only.
    function revokeConstrictRole(bytes4 interfaceId, address account) external;
}
