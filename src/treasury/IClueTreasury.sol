// SPDX-License-Identifier: BSD-3-Clause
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
    ///      code. The treasury stores the checksum of those details (produced by the
    ///      organisation), the block number stamped at registration and the approved
    ///      network name. A Route has no network of its own, so its `network` is empty.
    struct Data {
        bytes32 checksum;
        uint64 blockNumber;
        string network;
    }

    /// @notice Off-chain operator allowed to move Provider Code status.
    /// @dev `account` is the ECDSA address used for on-chain calls; `ed25519Key` is the
    ///      public key the Clue Authenticator uses to verify executor-signed payloads.
    struct Executor {
        string name;
        address account;
        bytes32 ed25519Key;
    }

    /// @notice Registered organisation record owned by the treasury.
    /// @dev The organisation contract keeps the full profile; the treasury stores the
    ///      canonical id, address, permanent name and verification level.
    struct Organisation {
        uint64 id;
        string name;
        address contractAddress;
        uint8 verificationLevel;
    }

    // Events

    event OrganisationRegistered(
        uint64 indexed orgId, address indexed organisation, address indexed sender
    );
    event OrganisationVerificationLevelSet(
        uint64 indexed orgId, uint8 verificationLevel, address indexed sender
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
    /// @notice Emitted once for a Static Provider Code registered through
    ///         {registerStaticCode}.
    /// @dev {registerRouteCode} does not emit this for its linked Statics; they are
    ///      registered and announced together by {RegisterStaticCodesLinked} to keep
    ///      logging to one event.
    event CodeRegistered(
        uint32 indexed code,
        uint64 indexed orgId,
        address indexed organisation,
        CodeType codeType,
        address sender
    );

    /// @notice Emitted once by {registerRouteCode} for the Route it registers.
    event RouteCodeRegistered(
        uint32 indexed code,
        uint64 indexed orgId,
        address indexed organisation,
        address sender
    );

    /// @notice Emitted once by {registerRouteCode} for all Statics it registers and
    ///         links to `routeCode`, in calldata order (empty when none are linked).
    event RegisterStaticCodesLinked(
        uint32 indexed routeCode,
        uint32[] code,
        uint64 indexed orgId,
        address indexed organisation,
        address sender
    );

    /// @notice Emitted once by {registerStaticCodes} for a batch of registered Statics.
    event StaticCodesRegistered(
        uint64 indexed orgId,
        address indexed organisation,
        uint32[] codes,
        address sender
    );

    /// @notice Emitted once by {linkStaticCodes} for the Statics linked to `routeCode`.
    event StaticCodesLinked(
        uint32 indexed routeCode,
        uint32[] code,
        uint64 indexed orgId,
        address indexed organisation,
        address sender
    );

    /// @notice Emitted once by {unlinkStaticCodes} for the Statics detached from `routeCode`.
    event StaticCodesUnlinked(
        uint32 indexed routeCode,
        uint32[] code,
        uint64 indexed orgId,
        address indexed organisation,
        address sender
    );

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
    error StaticNetworkLengthMismatch();
    error NetworkNotApproved(string network);
    error TooManyLinkedStatics(uint32 code, uint256 count, uint32 max);
    error EmptyCodeList();
    error CodeNotRoute(uint32 code);
    error CodeNotStatic(uint32 code);
    error StaticAlreadyLinked(uint32 staticCode, uint32 routeCode);
    error RouteNetworkAlreadyLinked(uint32 routeCode, uint32 staticCode, string network);
    error BatchTooLarge(uint256 count, uint256 max);
    error DuplicateCodeInBatch(uint32 code);
    error StaticNotLinked(uint32 staticCode, uint32 routeCode);
    error RouteNotUnlinkable(uint32 routeCode, CodeStatus current);
    error OrganisationNotRegistered(uint64 orgId);

    // Views

    /// @notice The id assigned to `organisation`; zero when it is not registered.
    function organisationId(address organisation) external view returns (uint64);

    /// @notice The organisation registered under `orgId`; zero address when unknown.
    function organisationAddress(uint64 orgId) external view returns (address);

    /// @notice The number of organisations registered. Ids run from 1 to this value.
    function organisationCount() external view returns (uint64);

    /// @notice The registered organisation record for `orgId`; zero fields when unknown.
    function organisationOf(uint64 orgId) external view returns (Organisation memory);

    /// @notice Sets the verification level for a registered organisation.
    /// @dev Only DEFAULT_ADMIN_ROLE. The name is permanent and cannot be changed.
    function setOrganisationVerificationLevel(uint64 orgId, uint8 verificationLevel) external;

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

    /// @notice The Route `staticCode` is linked to; zero when it is not linked.
    function staticRoute(uint32 staticCode) external view returns (uint32 routeCode);

    /// @notice Number of Static Provider Codes linked to the registered Route `code`.
    function routeStaticCount(uint32 code) external view returns (uint256);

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
    ///      keccak256 hash of the organisation's {IClueOrganisation.Static} details.
    ///      `network` must be an approved blockchain name (`isNetwork`), otherwise the
    ///      call reverts `NetworkNotApproved`; it is stored with the checksum and the
    ///      current block number. The code becomes type `Static` and `Stateless`.
    function registerStaticCode(uint32 code, bytes32 checksum, string calldata network)
        external
        returns (uint64 orgId);

    /// @notice Registers an already-vaulted Provider (Route) code together with the
    ///         Static codes it serves, all in the same transaction.
    /// @dev The caller must be a registered organisation. The Route `code` and every
    ///      entry in `staticCodes` must already be vaulted, owned by that organisation
    ///      and `Vault`, and must not already be registered. `routeChecksum` is the
    ///      keccak256 hash of the organisation's {IClueOrganisation.Route} details;
    ///      each `staticNetworks[i]`/`staticChecksums[i]` belongs to `staticCodes[i]`,
    ///      and every network must be approved (`isNetwork`). All codes are registered
    ///      in this one transaction, so the treasury stamps them with the same block
    ///      number. The number of linked Statics may not exceed the Route grade's cap
    ///      (see {ClueConstants}). The Route becomes type `Route` with an empty network;
    ///      every linked code becomes type `Static` with its own network. All of them
    ///      move `Vault -> Stateless` and stay independently operational. Emits
    ///      {RouteCodeRegistered} for the Route and a single
    ///      {RegisterStaticCodesLinked} for all of the linked Statics.
    function registerRouteCode(
        uint32 code,
        bytes32 routeChecksum,
        uint32[] calldata staticCodes,
        string[] calldata staticNetworks,
        bytes32[] calldata staticChecksums
    ) external returns (uint64 orgId);

    /// @notice Registers a batch of already-vaulted Static Provider Codes to the calling
    ///         organisation and stores each checksum and network.
    /// @dev The caller must be a registered organisation. Every `codes[i]` must be
    ///      vaulted, owned by that organisation and `Vault`; `checksums[i]` is the
    ///      keccak256 hash of the matching {IClueOrganisation.Static} details and
    ///      `networks[i]` must be an approved blockchain name (`isNetwork`). All codes
    ///      share the registration block number, become type `Static` and move
    ///      `Vault -> Stateless`. The batch may hold at most {MAX_BATCH_SIZE} codes and
    ///      must not repeat a code. Emits one {StaticCodesRegistered} for the whole batch.
    function registerStaticCodes(
        uint32[] calldata codes,
        string[] calldata networks,
        bytes32[] calldata checksums
    ) external returns (uint64 orgId);

    /// @notice Links already-registered Static Provider Codes to an already-registered
    ///         Route code.
    /// @dev The caller must be a registered organisation. `routeCode` must be type
    ///      `Route` and `Stateless`; every entry in `staticCodes` must be type `Static`
    ///      and `Stateless`, owned by the same organisation, and not linked to any other
    ///      Route. A Static can be linked to one Route only. No two Statics linked to the
    ///      same Route may share a network, and the total link count may not exceed the
    ///      Route grade's cap (see {ClueConstants}). The batch may hold at most
    ///      {MAX_BATCH_SIZE} codes and must not repeat a code. Emits one
    ///      {StaticCodesLinked}.
    function linkStaticCodes(uint32 routeCode, uint32[] calldata staticCodes)
        external
        returns (uint64 orgId);

    /// @notice Detaches already-linked Static Provider Codes from `routeCode`.
    /// @dev The caller must be a registered organisation that owns the Route and every
    ///      Static. The Route must be `Stateless` or `Archived`, and every Static must be
    ///      `Stateless` and currently linked to `routeCode`; an `Active` Route's links are
    ///      immutable. Unlinking frees each Static to be linked to another Route. The batch
    ///      may hold at most {MAX_BATCH_SIZE} codes and must not repeat a code. Emits one
    ///      {StaticCodesUnlinked}.
    function unlinkStaticCodes(uint32 routeCode, uint32[] calldata staticCodes)
        external
        returns (uint64 orgId);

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
