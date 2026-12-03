// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {IERC165} from "@openzeppelin/contracts/utils/introspection/IERC165.sol";

/**
 * @title ClueSentinelKinds
 * @notice Values of {IClueSentinel.Sentinel.kind}.
 * @dev The kind is a two-bit mask: bit 0 = Validator, bit 1 = Events Manager,
 *      so BOTH == VALIDATOR | EVENTS_MANAGER. Zero is never a valid kind.
 *      Values are fixed once published; do not reorder.
 */
library ClueSentinelKinds {
    uint8 internal constant VALIDATOR = 1;
    uint8 internal constant EVENTS_MANAGER = 2;
    uint8 internal constant BOTH = 3;

    /// @dev True when `kind` is one of the three defined values.
    function isValid(uint8 kind) internal pure returns (bool) {
        return kind >= VALIDATOR && kind <= BOTH;
    }

    /// @dev True when `kind` includes the Validator capability.
    function isValidator(uint8 kind) internal pure returns (bool) {
        return (kind & VALIDATOR) != 0;
    }

    /// @dev True when `kind` includes the Events Manager capability.
    function isEventsManager(uint8 kind) internal pure returns (bool) {
        return (kind & EVENTS_MANAGER) != 0;
    }
}

/**
 * @title IClueSentinel
 * @notice Sentinel registry surface of the Clue Protocol.
 * @dev A Sentinel is an independent system that runs outside the organisation and
 *      the Clue Core. There are two kinds of independent system: the Validator
 *      (checks and validates code roots) and the Blockchain Events Manager
 *      (receives blockchain event messages and publishes them). One record type
 *      covers both, distinguished by `kind`: Validator (1), Events Manager (2) or
 *      Both (3).
 *
 *      Registration is open: the caller becomes the sentinel's account and its
 *      authorizer. Names are globally unique and normalized off-chain to
 *      lowercase a-z, 0-9, '.', '_' and '-'.
 *
 *      Sentinels are linked to Provider Codes through a two-step handshake: an
 *      organisation admin requests the link and the sentinel's account accepts it.
 *      A link is what lets the Clue Authenticator authorize the sentinel's NATS
 *      subjects for that code; the authenticator derives the permitted subjects
 *      from the sentinel's `kind`. A sentinel may serve several codes; each code
 *      keeps its own set of linked sentinels.
 */
interface IClueSentinel is IERC165 {
    /// @notice On-chain sentinel record.
    struct Sentinel {
        uint256 id;           // Incremental id, never zero
        string name;          // Globally unique normalized name
        string description;   // Profile/summary, may be empty
        address account;      // Registrant and sentinel authorizer
        bytes32 signer;       // Signing key (e.g. Ed25519 public key)
        bytes32 emailHash;    // keccak256(email), computed off-chain
        uint8 kind;           // 1 = Validator, 2 = Events Manager, 3 = Both; immutable
    }

    /// @notice A pending request from an organisation to link a sentinel to a code.
    struct SentinelLinkRequest {
        uint32 code;          // Provider Code the organisation wants the sentinel linked to
        uint256 orgId;        // Organisation that sent the request
        uint256 sentinelId;   // Sentinel the request is addressed to
        uint8 kind;           // Capacity requested for this code: 1 Validator, 2 Events Manager, 3 Both
        address requester;    // Organisation admin that sent the request
        string message;       // Free-form note, capped by MAX_LINK_MESSAGE_LENGTH
    }

    // Events

    event SentinelAuthorizerSet(address indexed previousAuthorizer, address indexed newAuthorizer);
    event SentinelRegistered(
        uint256 indexed sentinelId,
        address indexed account,
        uint8 kind,
        bytes32 signer,
        bytes32 emailHash,
        string name
    );
    event SentinelUpdated(
        uint256 indexed sentinelId,
        address indexed account,
        bytes32 signer,
        bytes32 emailHash,
        string name
    );
    event SentinelActiveSet(uint256 indexed sentinelId, bool active);
    event SentinelResolved(uint256 indexed sentinelId);
    event SentinelAccountTransferred(
        uint256 indexed sentinelId,
        address indexed previousAccount,
        address indexed newAccount
    );
    event CodeSentinelLinked(
        uint32 indexed code,
        uint256 indexed sentinelId,
        uint256 indexed orgId,
        uint8 kind,
        address account
    );
    event CodeSentinelUnlinked(
        uint32 indexed code,
        uint256 indexed sentinelId,
        address account
    );
    event SentinelLinkRequested(
        uint32 indexed code,
        uint256 indexed sentinelId,
        uint256 indexed orgId,
        uint8 kind,
        address requester,
        string message
    );
    event SentinelLinkRequestAccepted(
        uint32 indexed code,
        uint256 indexed sentinelId,
        uint256 indexed orgId
    );
    event SentinelLinkRequestDeleted(uint32 indexed code, uint256 indexed sentinelId);
    event SentinelSignerSet(
        uint256 indexed sentinelId,
        bytes32 previousSigner,
        bytes32 newSigner
    );

    // Errors

    error InvalidSentinelName();
    error InvalidSentinelDescription();
    error InvalidSentinelAccount();
    error InvalidSentinelSigner();
    error InvalidSentinelKind(uint8 kind);
    /// @dev The requested link kind is not covered by the sentinel's own kind.
    error SentinelKindMismatch(uint8 requestedKind, uint8 sentinelKind);
    error SentinelAccountMustBeCaller();
    error InvalidSentinelAuthorizer();
    error NotSentinelAuthorizer(address caller);
    error NotSentinelAccount(uint256 sentinelId, address caller);
    error CallerNotSentinel(address caller);
    error SentinelNotFound(uint256 sentinelId);
    error SentinelAccountNotFound(address account);
    error SentinelNameTaken(string name);
    error SentinelAccountTaken(address account);
    error SentinelSignerTaken(bytes32 signer);
    error SentinelNotActive(uint256 sentinelId);
    error SentinelStillLinked(uint256 sentinelId, uint256 count);
    error SentinelStillRequested(uint256 sentinelId, uint256 count);
    error InvalidSentinelCode();
    error InvalidLinkMessage();
    error NotOrgAdmin(uint256 orgId, address caller);
    error CodeSentinelAlreadyAdded(uint32 code, uint256 sentinelId);
    error CodeSentinelNotFound(uint32 code, uint256 sentinelId);
    error SentinelLinkAlreadyRequested(uint32 code, uint256 sentinelId);
    error SentinelLinkRequestNotFound(uint32 code, uint256 sentinelId);

    // Views

    /// @notice Contract-level authorizer; may resolve sentinels.
    function authorizer() external view returns (address);

    function totalSentinel() external view returns (uint256);

    function sentinelOf(uint256 sentinelId) external view returns (Sentinel memory);

    /// @notice Sentinel id for `account`, or zero when unregistered.
    function sentinelIdByAccount(address account) external view returns (uint256);

    /// @notice Sentinel id for the normalized `name`, or zero when unregistered.
    function sentinelIdByName(string calldata name) external view returns (uint256);

    /// @notice Sentinel id for `signer`, or zero when unregistered.
    function sentinelIdBySigner(bytes32 signer) external view returns (uint256);

    function isSentinelActive(uint256 sentinelId) external view returns (bool);

    function listSentinels() external view returns (uint256[] memory);

    /// @notice Number of Provider Codes currently linked to `sentinelId`.
    function sentinelLinkCount(uint256 sentinelId) external view returns (uint256);

    /// @notice Ids of all sentinels currently linked to `code`, of any kind and status.
    function linkedSentinelsOf(uint32 code) external view returns (uint256[] memory);

    /// @notice Ids of the ACTIVE sentinels linked to `code` whose effective kind on that
    ///         code (see {sentinelKindOnCode}) includes any bit of `kindMask`
    ///         (1 = Validators, 2 = Events Managers, 3 = either).
    /// @dev Use mask 1 to read the validator set of a code. Reverts on an invalid mask.
    function activeLinkedSentinelsOf(uint32 code, uint8 kindMask)
        external
        view
        returns (uint256[] memory);

    /// @notice Provider Codes currently linked to `sentinelId`.
    function linkedCodesOf(uint256 sentinelId) external view returns (uint32[] memory);

    /// @notice Provider Codes currently linked to `msg.sender`'s sentinel.
    function myLinkedCodes() external view returns (uint32[] memory);

    /// @notice True when `sentinelId` is linked to `code`.
    function isCodeSentinel(uint32 code, uint256 sentinelId) external view returns (bool);

    /// @notice True when `msg.sender` is a sentinel linked to `code`.
    function isSentinelLinked(uint32 code) external view returns (bool);

    /// @notice The kind under which `sentinelId` may act on `code`. Zero unless the
    ///         sentinel is linked to `code` and active. Otherwise the kind the link was
    ///         requested and accepted with, which is always a subset of the sentinel's
    ///         immutable `kind`.
    /// @dev This is the authorization view for the Clue Authenticator: a non-zero result
    ///      means the sentinel may be issued NATS permissions for `code`, and the value
    ///      selects which subjects (see {ClueSentinelKinds}).
    function sentinelKindOnCode(uint32 code, uint256 sentinelId) external view returns (uint8);

    /// @notice Every pending link request addressed to `sentinel`.
    function sentinelLinkRequestsOf(address sentinel)
        external
        view
        returns (SentinelLinkRequest[] memory);

    /// @notice Page of pending link requests addressed to `sentinel`.
    function sentinelLinkRequestsOf(address sentinel, uint256 offset, uint256 limit)
        external
        view
        returns (SentinelLinkRequest[] memory);

    /// @notice Every pending link request addressed to `msg.sender`.
    function mySentinelLinkRequests() external view returns (SentinelLinkRequest[] memory);

    /// @notice Page of pending link requests addressed to `msg.sender`.
    function mySentinelLinkRequests(uint256 offset, uint256 limit)
        external
        view
        returns (SentinelLinkRequest[] memory);

    // Mutations

    /// @notice Registers a sentinel. `account` must equal `msg.sender`.
    ///         `kind` must be 1 (Validator), 2 (Events Manager) or 3 (Both) and is
    ///         fixed for the life of the sentinel. `signer` must be non-zero and globally
    ///         unique. `emailHash` is the off-chain hash of the sentinel's email and is
    ///         stored as-is.
    function registerSentinel(
        string calldata name,
        string calldata description,
        uint8 kind,
        bytes32 signer,
        bytes32 emailHash,
        address account
    ) external returns (uint256 sentinelId);

    /// @notice Updates a sentinel's name, description, signer and email hash.
    ///         Sentinel account only. The kind is fixed at registration.
    function updateSentinel(
        uint256 sentinelId,
        string calldata name,
        string calldata description,
        bytes32 signer,
        bytes32 emailHash
    ) external;

    /// @notice Rotates a sentinel's signing key. Sentinel account only.
    function setSentinelSigner(uint256 sentinelId, bytes32 signer) external;

    /// @notice Enables or disables a sentinel. Sentinel account only.
    function setSentinelActive(uint256 sentinelId, bool active) external;

    /// @notice Moves a sentinel to a new owning account. Sentinel account only.
    function transferSentinelAccount(uint256 sentinelId, address newAccount) external;

    /// @notice Requests that the sentinel at `sentinel` be linked to `code` as a
    ///         Validator (1), Events Manager (2) or Both (3).
    /// @dev Caller must hold the organisation admin role in `orgId`. `kind` must be
    ///      1, 2 or 3 and must be covered by the sentinel's own kind (for example a
    ///      Validator-only sentinel cannot be asked to serve as Events Manager).
    ///      The request only becomes a link after the sentinel's account accepts it,
    ///      and acceptance re-checks `kind` against the sentinel's immutable kind.
    ///      An existing link's kind is fixed; unlink and request again to change it.
    function requestSentinelLink(
        uint32 code,
        uint256 orgId,
        address sentinel,
        uint8 kind,
        string calldata message
    ) external;

    /// @notice Accepts the pending link request for `code`. Sentinel account only.
    function acceptSentinelLink(uint32 code) external;

    /// @notice Deletes the caller's pending link request for `code`. Sentinel account only.
    function deleteSentinelLinkRequest(uint32 code) external;

    /// @notice Removes a link. Sentinel account, an admin of the linked organisation,
    ///         or the contract authorizer.
    function unlinkSentinel(uint32 code, uint256 sentinelId) external;

    /// @notice Removes every link and pending request for `code`. Contract authorizer only.
    /// @dev Escape hatch for cleaning up links when a code is released or re-vaulted into
    ///      a different organisation.
    function clearCodeSentinelLinks(uint32 code) external;

    /// @notice Permanently removes a sentinel. Contract authorizer only.
    function resolveSentinel(uint256 sentinelId) external;

    /// @notice Transfers the contract-level authorizer role. Authorizer only.
    function transferAuthorizer(address newAuthorizer) external;
}
