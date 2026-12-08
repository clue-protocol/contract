// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {IERC165} from "@openzeppelin/contracts/utils/introspection/IERC165.sol";
import {IClueTreasuryMinter} from "./IClueTreasuryMinter.sol";

/**
 * @title IClueTreasury
 * @notice Public surface of the ClueTreasury control plane.
 * @dev {ClueCode} binds the constrict type named "Treasury" to
 *      {IClueTreasuryMinter}, the minimal minting surface, so changes to this wider
 *      interface do not force a ClueCode redeploy.
 *
 *      The treasury is the sole authority for organisation ids. Ids are generated on
 *      first registration and looked up by organisation address.
 *
 *      Provider Code status, custody and the executor registry live here. The
 *      organisation itself is id-less; this contract maps its address to an id.
 */
interface IClueTreasury is IERC165, IClueTreasuryMinter {
    /// @notice Lifecycle of a vaulted Provider Code.
    /// @dev `Open` is not vaulted, `Vault` is vaulted but not yet registered,
    ///      `Stateless` is registered, `Active` is set by the registry on the first
    ///      confirmed record, and `Archived` is terminal.
    enum CodeStatus {
        Open,
        Vault,
        Stateless,
        Active,
        Archived
    }

    /// @notice Provider type of a vaulted Provider Code.
    enum CodeType {
        None,
        Static,
        Route
    }

    /// @notice Registration record the treasury keeps for a registered Provider Code.
    /// @dev The human-readable details live in the organisation that registered the
    ///      code. The treasury stores only the checksum of those details (produced by
    ///      the organisation) and the block number stamped at registration, so the
    ///      organisation event log remains the source of the strings.
    struct Data {
        bytes32 checksum;
        uint64 blockNumber;
    }

    /// @notice Off-chain operator allowed to move Provider Code status.
    /// @dev `account` is the ECDSA address used for on-chain calls; `ed25519Key` is the
    ///      public key the Clue Authenticator uses to verify executor-signed payloads.
    struct Executor {
        string name;
        address account;
        bytes32 ed25519Key;
    }

    // Events

    event OrganisationRegistered(
        uint64 indexed orgId, address indexed organisation, address indexed sender
    );
    event CodeVaulted(
        uint32 indexed code, uint64 indexed orgId, address indexed organisation, address sender
    );
    event CodeReleased(uint32 indexed code, uint64 indexed orgId, address indexed receiver);
    event CodeStatusSet(uint32 indexed code, CodeStatus newStatus);
    event ExecutorApproved(
        address indexed account, string name, bytes32 indexed ed25519Key, address indexed sender
    );
    event ExecutorRevoked(address indexed account, address indexed sender);
    event CodeRegistered(
        uint32 indexed code,
        uint64 indexed orgId,
        address indexed organisation,
        CodeType codeType,
        address sender
    );
    event RouteStaticsLinked(uint32 indexed routeCode, uint32[] staticCodes);

    // Errors

    error InvalidClueCode();
    error InvalidOrganisationAddress();
    error NotOrganisationController(address organisation, address account);
    error CodeAlreadyVaulted(uint32 code, uint64 orgId);
    error CodeNotVaulted(uint32 code);
    error NotCodeOwner(uint32 code, address account);
    error InvalidERC721Sender(address sender);
    error OrganisationIdOverflow();
    error CodeNotStateless(uint32 code, CodeStatus current);
    error CodeNotVault(uint32 code, CodeStatus current);
    error CodeNotArchivable(uint32 code, CodeStatus current);
    error NotOwningOrganisation(uint32 code, address caller);
    error InvalidExecutorAccount(address account);
    error InvalidExecutorName();
    error InvalidExecutorKey(bytes32 key);
    error ExecutorKeyInUse(bytes32 key, address account);
    error ExecutorNotFound(address account);
    error ExecutorIndexOutOfBounds(uint256 index);
    error CannotRemoveLastTreasuryAdmin(address account);
    error CodeNotOwnedByOrganisation(uint32 code, uint64 orgId);
    error CodeAlreadyRegistered(uint32 code);
    error InvalidCodeChecksum();
    error StaticChecksumLengthMismatch();
    error TooManyLinkedStatics(uint32 code, uint256 count, uint32 max);

    // Views

    /// @notice The id assigned to `organisation`; zero when it is not registered.
    function organisationId(address organisation) external view returns (uint64);

    /// @notice The organisation registered under `orgId`; zero address when unknown.
    function organisationAddress(uint64 orgId) external view returns (address);

    /// @notice The number of organisations registered. Ids run from 1 to this value.
    function organisationCount() external view returns (uint64);

    /// @notice The organisation that holds `code`; zero when the code is not vaulted.
    function codeOrg(uint32 code) external view returns (uint64);

    /// @notice Lifecycle status of `code`. `Open` means not vaulted.
    function codeStatus(uint32 code) external view returns (CodeStatus);

    /// @notice Every code currently vaulted for `orgId`.
    function organisationVaultCodes(uint64 orgId) external view returns (uint32[] memory);

    /// @notice Every code currently vaulted in this treasury.
    function allVaultCodes() external view returns (uint32[] memory codes, uint32 total);

    /// @notice The executor record for `account`; zero fields when not approved.
    function executorOf(address account) external view returns (Executor memory);

    /// @notice The executor record holding `ed25519Key`; zero fields when unknown.
    function executorByKey(bytes32 ed25519Key) external view returns (Executor memory);

    /// @notice True when `account` is an approved executor.
    function isExecutor(address account) external view returns (bool);

    /// @notice Number of approved executors.
    function executorCount() external view returns (uint256);

    /// @notice The executor at `index` in the approval list.
    function executorAt(uint256 index) external view returns (Executor memory);

    /// @notice The provider type of `code`; `CodeType.None` when not registered.
    function codeType(uint32 code) external view returns (CodeType);

    /// @notice The Static Provider Codes linked to the registered Route `code`.
    function routeStaticCodes(uint32 code) external view returns (uint32[] memory);

    /// @notice The registration record of `code`; zero fields when not registered.
    function codeData(uint32 code) external view returns (Data memory);

    // Vault + registration

    /// @notice Pulls the caller's Provider Code into treasury custody and registers
    ///         `organisation`, generating an id on first use.
    /// @dev The caller must own `code` and hold ORG_CONTROLLER_ROLE on an organisation
    ///      contract. The code becomes `Vault`. Organisation status is not consulted
    ///      here; the organisation contract gates its own active-only entry points.
    function vaultCodeAndRegister(uint32 code, address organisation)
        external
        returns (uint64 orgId);

    /// @notice Withdraws a `Vault` code to the caller. The caller must hold
    ///         ORG_CONTROLLER_ROLE on the organisation that holds the code. Registered
    ///         (`Stateless` or later) codes cannot be withdrawn.
    function withdrawCode(uint32 code) external;

    // Provider registration (organisation-gated write path)

    /// @notice Registers an already-vaulted Static Provider Code to the calling
    ///         organisation and stores the checksum of its off-chain details.
    /// @dev The caller must be a registered organisation and `code` must already be
    ///      vaulted, owned by that organisation and `Vault`. `checksum` is the
    ///      keccak256 hash of the organisation's {IClueOrganisation.Static} details;
    ///      the treasury stores it with the current block number instead of duplicating
    ///      the human-readable strings. The code becomes type `Static` and `Stateless`.
    function registerStaticCode(uint32 code, bytes32 checksum) external returns (uint64 orgId);

    /// @notice Registers an already-vaulted Provider (Route) code together with the
    ///         Static codes it serves, all in the same transaction.
    /// @dev The caller must be a registered organisation. The Route `code` and every
    ///      entry in `staticCodes` must already be vaulted, owned by that organisation
    ///      and `Vault`, and must not already be registered. `routeChecksum` is the
    ///      keccak256 hash of the organisation's {IClueOrganisation.Route} details;
    ///      each `staticChecksums[i]` is the hash of the matching Static details. All
    ///      codes are registered in this one transaction, so the treasury stamps them
    ///      with the same block number. The number of linked Statics may not exceed the
    ///      Route grade's cap (see {ClueConstants}). The Route becomes type `Route`;
    ///      every linked code becomes type `Static`. All of them move
    ///      `Vault -> Stateless` and stay independently operational.
    function registerRouteCode(
        uint32 code,
        bytes32 routeChecksum,
        uint32[] calldata staticCodes,
        bytes32[] calldata staticChecksums
    ) external returns (uint64 orgId);

    // Code status

    /// @notice Moves a registered `Stateless` code to `Active`. Callable only by the
    ///         registry (`REGISTRY_ROLE`) on the first confirmed chain record.
    function activateCode(uint32 code) external;

    /// @notice Archives a registered (`Stateless` or `Active`) code. Callable only by
    ///         the organisation that owns the code.
    function archiveCode(uint32 code) external;

    // Executors

    /// @notice Adds or updates an executor. EXECUTOR_MANAGER_ROLE only.
    function approveExecutor(Executor calldata executor_) external;

    /// @notice Removes an executor. EXECUTOR_MANAGER_ROLE only.
    function revokeExecutor(address account) external;

    // Minting is inherited from {IClueTreasuryMinter}; the implementation gates it
    // behind MINTER_ROLE. This contract is the ClueCode "Treasury" minter.
}
