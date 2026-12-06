// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {IERC165} from "@openzeppelin/contracts/utils/introspection/IERC165.sol";

/**
 * @title IClueTreasury
 * @notice Public surface of the ClueTreasury control plane.
 * @dev {ClueCode} registers this interface as the constrict type named "Treasury";
 *      only addresses that report support for it can be granted the minting role.
 *
 *      The treasury is the sole authority for organisation ids. Ids are generated on
 *      first registration and looked up by organisation address.
 *
 *      Provider Code status, custody and the executor registry live here. The
 *      organisation itself is id-less; this contract maps its address to an id.
 */
interface IClueTreasury is IERC165 {
    /// @notice Lifecycle of a vaulted Provider Code.
    enum CodeStatus {
        Open,
        Stateless,
        Active,
        Archived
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

    // Errors

    error InvalidClueCode();
    error InvalidOrganisationAddress();
    error NotOrganisationController(address organisation, address account);
    error CodeAlreadyVaulted(uint32 code, uint64 orgId);
    error CodeNotVaulted(uint32 code);
    error NotCodeOwner(uint32 code, address account);
    error InvalidERC721Sender(address sender);
    error OrganisationIdOverflow();
    error CannotSetOpenViaStatus(uint32 code);
    error InvalidCodeStatusTransition(uint32 code, CodeStatus current, CodeStatus next);
    error CodeNotStateless(uint32 code, CodeStatus current);
    error InvalidExecutorAccount(address account);
    error InvalidExecutorKey(bytes32 key);
    error ExecutorKeyInUse(bytes32 key, address account);
    error ExecutorNotFound(address account);
    error NotExecutor(address caller);

    // Views

    /// @notice The ClueCode NFT contract controlled by this treasury.
    function clueCode() external view returns (address);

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

    // Vault + registration

    /// @notice Pulls the caller's Provider Code into treasury custody and registers
    ///         `organisation`, generating an id on first use.
    /// @dev The caller must own `code` and hold ORG_CONTROLLER_ROLE on an active
    ///      organisation. The code becomes `Stateless`.
    function vaultCodeAndRegister(uint32 code, address organisation)
        external
        returns (uint64 orgId);

    /// @notice Withdraws a `Stateless` code to the caller. The caller must hold
    ///         ORG_CONTROLLER_ROLE on the organisation that holds the code. Archived
    ///         organisations may still withdraw so they can be wound down.
    function withdrawCode(uint32 code) external;

    // Code status

    /// @notice Moves a vaulted code through `Stateless -> Active -> Archived`.
    ///         Callable by an approved executor only. `Open` is reachable only through
    ///         {withdrawCode}.
    function setCodeStatus(uint32 code, CodeStatus newStatus) external;

    // Executors

    /// @notice Adds or updates an executor. EXECUTOR_MANAGER_ROLE only.
    function approveExecutor(Executor calldata executor_) external;

    /// @notice Removes an executor. EXECUTOR_MANAGER_ROLE only.
    function revokeExecutor(address account) external;

    // Minting (MINTER_ROLE only; this contract is the ClueCode "Treasury" minter)

    function mint(address to, uint32 code) external;

    function mintBatch(address to, uint32[] calldata codes) external;
}
