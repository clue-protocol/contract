// SPDX-License-Identifier: BSD-3-Clause
pragma solidity ^0.8.24;

import {IERC165} from "@openzeppelin/contracts/utils/introspection/IERC165.sol";
import {IClueTreasury} from "../treasury/IClueTreasury.sol";

/**
 * @title IClueRegistry
 * @notice Interface and shared types of the Clue Protocol on-chain registry.
 * @dev The registry is the executor-stored confirmed provider-code update store.
 *      Confirmed records are written through {updateStatic} and {updateRoute}.
 *
 *      The current record per code is kept in the implementation's {_chains};
 *      superseded records are kept in {_pastChains} for a bounded version window.
 *      The first version of a code is 1; every later version is previous + 1.
 *
 *      {ClueTreasury} is the source of truth for a code's provider type and lifecycle
 *      status: the entry point must match the registered type, and only `Stateless` or
 *      `Active` codes accept records (`Archived` is terminal).
 *
 *      NOTE: reference implementation, not audited. The executor write gate and the
 *      upload commitment binding are still open. The first confirmed record activates
 *      the code in {ClueTreasury} (`Stateless -> Active`).
 */
interface IClueRegistry is IERC165 {
    // Types

    /// @notice Confirmation state of a Provider Code's accepted commit.
    enum CommitStatus {
        None,
        Success
    }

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
        bytes32 root;
        bytes32 prevRoot;
        bytes32 totalAccountHash;
        bytes32 organisationSigner;
        uint32 version;
        uint32 prevVersion;
        CommitStatus status;
        uint64 commitSequence;
        uint64 commitSequenceEnd;
        uint32 updatedSerialCount;
        uint64 serialCount;
        InfectedBy infectedBy;
        uint256[] validatorsID;
        uint32 approvalCount;
        uint32 required;
        uint64 blockNumber;
        uint64 timeStamp;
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

    /// @notice Trusted on-chain anchor returned by the resolver.
    struct ResolveResult {
        bytes32 root;
        uint64 version;
        uint64 position;
        uint8 providerType;
        bytes32 organisationSigner;
    }

    /// @notice Confirmed Static Provider Code update.
    struct StaticUpdate {
        uint32 providerCode;
        string providerName;
        bytes32 root;
        bytes32 prevRoot;
        bytes32 totalAccountHash;
        bytes32 organisationSigner;
        uint32 version;
        uint32 prevVersion;
        uint64 commitSequence;
        uint64 commitSequenceEnd;
        uint32 updatedSerialCount;
        uint64 serialCount;
        uint64 blockNumber;
        uint64 timeStamp;
    }

    /// @notice Confirmed Provider (Route) update.
    struct RouteUpdate {
        uint32 providerCode;
        string providerName;
        bytes32 root;
        bytes32 prevRoot;
        bytes32 totalAccountHash;
        bytes32 organisationSigner;
        uint32 version;
        uint32 prevVersion;
        uint64 commitSequence;
        uint64 commitSequenceEnd;
        uint32 updatedSerialCount;
        uint64 serialCount;
        uint64 blockNumber;
        uint64 timeStamp;
    }

    // Errors

    /// @dev No chain record is stored for `code`.
    error UnknownProviderCode(uint32 code);

    /// @dev The chain has no confirmed root yet.
    error NoConfirmedRoot(uint32 code);

    /// @dev The new chain version does not follow the stored version.
    error InvalidChainVersion(uint32 code, uint32 expected, uint32 got);

    /// @dev `code` is not vaulted in ClueTreasury.
    error RegistryCodeNotVaulted(uint32 code);

    /// @dev `code` is not registered in ClueTreasury (`Vault` or still unregistered).
    error RegistryCodeNotRegistered(uint32 code);

    /// @dev `code` is archived and can no longer receive records.
    error RegistryCodeArchived(uint32 code);

    /// @dev The entry point does not match the treasury-registered type of `code`.
    error RegistryCodeTypeMismatch(
        uint32 code, IClueTreasury.CodeType expected, IClueTreasury.CodeType actual
    );

    /// @dev The organisation signer is missing, breached, or not registered for the owning organisation.
    error RegistryInvalidOrganisationSigner(uint64 orgId, bytes32 signer);

    /// @dev The incoming chain record fails root/version continuity checks.
    error RegistryInvalidChainRecord(uint32 code);

    // Events

    /// @notice A confirmed chain record became current for `code`.
    event ChainUpdated(uint32 indexed code, uint32 indexed version, bytes32 root);

    /// @notice The previous current record of `code` was written to the version history.
    event ChainRecordArchived(uint32 indexed code, uint32 indexed version, bytes32 root);

    /// @notice A record older than the retention window was removed from the history.
    event ChainRecordPruned(uint32 indexed code, uint32 version);

    // Functions

    /// @notice The ClueTreasury controlled by this registry.
    function treasury() external view returns (address);

    /// @notice Returns the current confirmed record of `code`.
    /// @dev Zero-valued when no record has been confirmed yet.
    function chainOf(uint32 code) external view returns (ChainRegistry memory);

    /// @notice Returns the archived record of `code` at `version`.
    /// @dev Only the most recent versions are retained; an unknown version returns a
    ///      zero-valued record.
    function chainRecord(uint32 code, uint32 version) external view returns (ChainRecord memory);

    /// @notice Confirms one Static Provider Code record and stores it as the current chain
    ///         record.
    /// @dev Temporary write path while the executor authorisation decision is open; see
    ///      the ClueRegistry implementation for the validation performed.
    function updateStatic(StaticUpdate calldata update) external;

    /// @notice Confirms one Provider (Route) update and stores it as the current chain
    ///         record; linked statics are updated as well.
    /// @dev Temporary write path while the executor authorisation decision is open; see
    ///      the ClueRegistry implementation for the validation performed.
    function updateRoute(RouteUpdate calldata update) external;
}
