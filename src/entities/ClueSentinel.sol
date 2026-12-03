// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {EnumerableSet} from "@openzeppelin/contracts/utils/structs/EnumerableSet.sol";
import {IERC165} from "@openzeppelin/contracts/utils/introspection/IERC165.sol";
import {IClueOrganisation, ClueOrgRoles} from "./IClueOrganisation.sol";
import {IClueSentinel, ClueSentinelKinds} from "./IClueSentinel.sol";

/**
 * @title ClueSentinel
 * @notice Sentinel registry module of the Clue Protocol.
 * @dev Abstract base of {ClueEntities}. A Sentinel is an independent system: a
 *      Validator (1), a Blockchain Events Manager (2) or both (3), told apart by
 *      the `kind` field. A sentinel's kind is fixed when it registers and cannot be
 *      changed afterwards. Sentinels are global, independently owned participants:
 *      registration is open and each sentinel is controlled by the account that
 *      registered it. The contract-level authorizer can only resolve (permanently
 *      remove) sentinels.
 *
 *      Linking a sentinel to a Provider Code is a two-step handshake. An
 *      organisation admin requests the link, and only the sentinel's account can
 *      accept it. A code may have several linked sentinels; a sentinel may serve
 *      several codes. The link is what the Clue Authenticator reads before it
 *      authorizes the sentinel's NATS subjects; see {sentinelKindOnCode}.
 */
abstract contract ClueSentinel is IClueSentinel {
    using EnumerableSet for EnumerableSet.UintSet;

    // Constants

    uint256 internal constant MIN_SENTINEL_NAME_LENGTH = 3;
    uint256 internal constant MAX_SENTINEL_NAME_LENGTH = 32;
    uint256 internal constant MAX_SENTINEL_DESCRIPTION_LENGTH = 256;
    uint256 internal constant MAX_LINK_MESSAGE_LENGTH = 256;

    // Storage

    /// @inheritdoc IClueSentinel
    address public override authorizer;

    /// @dev Next incremental sentinel id. First registered sentinel gets 1.
    uint256 internal _nextSentinelId;

    /// @dev Sentinel id => record. Existence: `id != 0`.
    mapping(uint256 => Sentinel) internal _sentinels;

    /// @dev Sentinel id => enabled flag.
    mapping(uint256 => bool) internal _sentinelActive;

    /// @dev keccak256(normalized name) => sentinel id.
    mapping(bytes32 => uint256) internal _sentinelIdByName;

    /// @dev Sentinel account => sentinel id. One account maps to one sentinel.
    mapping(address => uint256) internal _sentinelIdByAccount;

    /// @dev Signer key => sentinel id. One signer key maps to one sentinel.
    mapping(bytes32 => uint256) internal _sentinelIdBySigner;

    /// @dev All registered sentinel ids, for enumeration.
    EnumerableSet.UintSet internal _sentinelIds;

    /// @dev Provider Code => linked sentinel ids.
    mapping(uint32 code => EnumerableSet.UintSet sentinelIds) internal _codeSentinels;

    /// @dev Sentinel id => linked Provider Codes.
    mapping(uint256 sentinelId => EnumerableSet.UintSet codes) internal _sentinelCodes;

    /// @dev Provider Code => sentinel ids with a pending link request for it.
    mapping(uint32 code => EnumerableSet.UintSet sentinelIds) internal _codeRequestSentinels;

    /// @dev Sentinel id => number of Provider Codes it is linked to.
    mapping(uint256 sentinelId => uint256 count) internal _sentinelLinkCount;

    /// @dev Provider Code => sentinel id => organisation that requested the link.
    mapping(uint32 code => mapping(uint256 sentinelId => uint256 orgId)) internal _sentinelLinkOrg;

    /// @dev Provider Code => sentinel id => kind the link was accepted with. Always a
    ///      subset of the sentinel's immutable kind; zero only for an absent link.
    mapping(uint32 code => mapping(uint256 sentinelId => uint8 kind)) internal _sentinelLinkKind;

    /// @dev Pending link requests addressed to each sentinel, in insertion order.
    mapping(uint256 sentinelId => SentinelLinkRequest[]) internal _sentinelLinkRequests;

    /// @dev 1-based index of the pending request for (sentinelId, code) in
    ///      `_sentinelLinkRequests[sentinelId]`; zero means no pending request.
    mapping(uint256 sentinelId => mapping(uint32 code => uint256 index)) internal
        _sentinelRequestIndex;

    // Constructor

    /// @dev Sets `authorizer_` as the initial contract-level authorizer.
    constructor(address authorizer_) {
        if (authorizer_ == address(0)) revert InvalidSentinelAuthorizer();
        authorizer = authorizer_;
    }

    // Modifiers

    /// @dev Contract-level authorizer: deletion of sentinels only.
    modifier onlyAuthorizer() {
        if (msg.sender != authorizer) revert NotSentinelAuthorizer(msg.sender);
        _;
    }

    /// @dev The account that registered `sentinelId`.
    modifier onlySentinelAccount(uint256 sentinelId) {
        if (_sentinelIdByAccount[msg.sender] != sentinelId) {
            revert NotSentinelAccount(sentinelId, msg.sender);
        }
        _;
    }

    // Views

    function totalSentinel() external view override returns (uint256) {
        return _sentinelIds.length();
    }

    function sentinelOf(uint256 sentinelId) external view override returns (Sentinel memory) {
        Sentinel memory sentinel = _sentinels[sentinelId];
        if (sentinel.id == 0) revert SentinelNotFound(sentinelId);
        return sentinel;
    }

    function sentinelIdByAccount(address account) external view override returns (uint256) {
        return _sentinelIdByAccount[account];
    }

    function sentinelIdByName(string calldata name) external view override returns (uint256) {
        return _sentinelIdByName[keccak256(bytes(name))];
    }

    function sentinelIdBySigner(bytes32 signer) external view override returns (uint256) {
        return _sentinelIdBySigner[signer];
    }

    function isSentinelActive(uint256 sentinelId) external view override returns (bool) {
        return _sentinelActive[sentinelId];
    }

    function listSentinels() external view override returns (uint256[] memory) {
        return _sentinelIds.values();
    }

    function sentinelLinkCount(uint256 sentinelId) external view override returns (uint256) {
        return _sentinelLinkCount[sentinelId];
    }

    function linkedSentinelsOf(uint32 code) external view override returns (uint256[] memory) {
        return _codeSentinels[code].values();
    }

    function activeLinkedSentinelsOf(uint32 code, uint8 kindMask)
        external
        view
        override
        returns (uint256[] memory result)
    {
        if (!ClueSentinelKinds.isValid(kindMask)) revert InvalidSentinelKind(kindMask);

        uint256[] memory ids = _codeSentinels[code].values();
        uint256[] memory scratch = new uint256[](ids.length);
        uint256 n;
        for (uint256 i; i < ids.length; ++i) {
            uint256 id = ids[i];
            if ((_effectiveKind(code, id) & kindMask) != 0) {
                scratch[n++] = id;
            }
        }

        result = new uint256[](n);
        for (uint256 i; i < n; ++i) {
            result[i] = scratch[i];
        }
    }

    function linkedCodesOf(uint256 sentinelId)
        external
        view
        override
        returns (uint32[] memory codes)
    {
        return _codesOf(sentinelId);
    }

    function myLinkedCodes() external view override returns (uint32[] memory) {
        uint256 sentinelId = _sentinelIdByAccount[msg.sender];
        if (sentinelId == 0) return new uint32[](0);
        return _codesOf(sentinelId);
    }

    function isCodeSentinel(uint32 code, uint256 sentinelId)
        external
        view
        override
        returns (bool)
    {
        return _codeSentinels[code].contains(sentinelId);
    }

    function isSentinelLinked(uint32 code) external view override returns (bool) {
        uint256 sentinelId = _sentinelIdByAccount[msg.sender];
        return sentinelId != 0 && _codeSentinels[code].contains(sentinelId);
    }

    function sentinelKindOnCode(uint32 code, uint256 sentinelId)
        external
        view
        override
        returns (uint8)
    {
        return _effectiveKind(code, sentinelId);
    }

    function sentinelLinkRequestsOf(address sentinel)
        external
        view
        override
        returns (SentinelLinkRequest[] memory)
    {
        uint256 sentinelId = _sentinelIdByAccount[sentinel];
        if (sentinelId == 0) return new SentinelLinkRequest[](0);
        return _sentinelLinkRequests[sentinelId];
    }

    function sentinelLinkRequestsOf(address sentinel, uint256 offset, uint256 limit)
        external
        view
        override
        returns (SentinelLinkRequest[] memory)
    {
        uint256 sentinelId = _sentinelIdByAccount[sentinel];
        if (sentinelId == 0) return new SentinelLinkRequest[](0);
        return _pageRequests(_sentinelLinkRequests[sentinelId], offset, limit);
    }

    function mySentinelLinkRequests()
        external
        view
        override
        returns (SentinelLinkRequest[] memory)
    {
        uint256 sentinelId = _sentinelIdByAccount[msg.sender];
        if (sentinelId == 0) return new SentinelLinkRequest[](0);
        return _sentinelLinkRequests[sentinelId];
    }

    function mySentinelLinkRequests(uint256 offset, uint256 limit)
        external
        view
        override
        returns (SentinelLinkRequest[] memory)
    {
        uint256 sentinelId = _sentinelIdByAccount[msg.sender];
        if (sentinelId == 0) return new SentinelLinkRequest[](0);
        return _pageRequests(_sentinelLinkRequests[sentinelId], offset, limit);
    }

    // Mutations

    /// @inheritdoc IClueSentinel
    function registerSentinel(
        string calldata name,
        string calldata description,
        uint8 kind,
        bytes32 signer,
        bytes32 emailHash,
        address account
    ) external override returns (uint256 sentinelId) {
        if (account != msg.sender) revert SentinelAccountMustBeCaller();
        if (account == address(0)) revert InvalidSentinelAccount();
        if (!ClueSentinelKinds.isValid(kind)) revert InvalidSentinelKind(kind);
        if (signer == bytes32(0)) revert InvalidSentinelSigner();
        if (bytes(description).length > MAX_SENTINEL_DESCRIPTION_LENGTH) {
            revert InvalidSentinelDescription();
        }

        _validateSentinelName(name);

        bytes32 nameKey = keccak256(bytes(name));
        if (_sentinelIdByName[nameKey] != 0) revert SentinelNameTaken(name);
        if (_sentinelIdByAccount[account] != 0) revert SentinelAccountTaken(account);
        if (_sentinelIdBySigner[signer] != 0) revert SentinelSignerTaken(signer);

        sentinelId = ++_nextSentinelId;
        _sentinels[sentinelId] = Sentinel({
            id: sentinelId,
            name: name,
            description: description,
            account: account,
            signer: signer,
            emailHash: emailHash,
            kind: kind
        });
        _sentinelActive[sentinelId] = true;
        _sentinelIdByName[nameKey] = sentinelId;
        _sentinelIdByAccount[account] = sentinelId;
        _sentinelIdBySigner[signer] = sentinelId;
        _sentinelIds.add(sentinelId);

        emit SentinelRegistered(sentinelId, account, kind, signer, emailHash, name);
        emit SentinelActiveSet(sentinelId, true);
    }

    /// @inheritdoc IClueSentinel
    function updateSentinel(
        uint256 sentinelId,
        string calldata name,
        string calldata description,
        bytes32 signer,
        bytes32 emailHash
    ) external override onlySentinelAccount(sentinelId) {
        Sentinel storage sentinel = _sentinels[sentinelId];
        if (sentinel.id == 0) revert SentinelNotFound(sentinelId);
        if (signer == bytes32(0)) revert InvalidSentinelSigner();
        if (bytes(description).length > MAX_SENTINEL_DESCRIPTION_LENGTH) {
            revert InvalidSentinelDescription();
        }

        _validateSentinelName(name);

        bytes32 nameKey = keccak256(bytes(name));
        uint256 existing = _sentinelIdByName[nameKey];
        if (existing != 0 && existing != sentinelId) revert SentinelNameTaken(name);

        uint256 existingSigner = _sentinelIdBySigner[signer];
        if (existingSigner != 0 && existingSigner != sentinelId) {
            revert SentinelSignerTaken(signer);
        }

        delete _sentinelIdByName[keccak256(bytes(sentinel.name))];
        _sentinelIdByName[nameKey] = sentinelId;
        delete _sentinelIdBySigner[sentinel.signer];
        _sentinelIdBySigner[signer] = sentinelId;
        sentinel.name = name;
        sentinel.description = description;
        sentinel.signer = signer;
        sentinel.emailHash = emailHash;

        emit SentinelUpdated(sentinelId, sentinel.account, signer, emailHash, name);
    }

    /// @inheritdoc IClueSentinel
    function setSentinelSigner(uint256 sentinelId, bytes32 signer)
        external
        override
        onlySentinelAccount(sentinelId)
    {
        Sentinel storage sentinel = _sentinels[sentinelId];
        if (sentinel.id == 0) revert SentinelNotFound(sentinelId);
        if (signer == bytes32(0)) revert InvalidSentinelSigner();

        uint256 existing = _sentinelIdBySigner[signer];
        if (existing != 0 && existing != sentinelId) {
            revert SentinelSignerTaken(signer);
        }

        bytes32 previous = sentinel.signer;
        delete _sentinelIdBySigner[previous];
        _sentinelIdBySigner[signer] = sentinelId;
        sentinel.signer = signer;

        emit SentinelSignerSet(sentinelId, previous, signer);
    }

    /// @inheritdoc IClueSentinel
    function setSentinelActive(uint256 sentinelId, bool active)
        external
        override
        onlySentinelAccount(sentinelId)
    {
        if (_sentinels[sentinelId].id == 0) revert SentinelNotFound(sentinelId);
        if (_sentinelActive[sentinelId] == active) return;

        _sentinelActive[sentinelId] = active;
        emit SentinelActiveSet(sentinelId, active);
    }

    /// @inheritdoc IClueSentinel
    function transferSentinelAccount(uint256 sentinelId, address newAccount)
        external
        override
        onlySentinelAccount(sentinelId)
    {
        Sentinel storage sentinel = _sentinels[sentinelId];
        if (sentinel.id == 0) revert SentinelNotFound(sentinelId);
        if (newAccount == address(0)) revert InvalidSentinelAccount();
        if (_sentinelIdByAccount[newAccount] != 0) revert SentinelAccountTaken(newAccount);

        address previous = sentinel.account;
        delete _sentinelIdByAccount[previous];
        _sentinelIdByAccount[newAccount] = sentinelId;
        sentinel.account = newAccount;

        emit SentinelAccountTransferred(sentinelId, previous, newAccount);
    }

    /// @inheritdoc IClueSentinel
    /// @dev The code-to-organisation binding is not stored in this module; the
    ///      sentinel should verify it before accepting. The request records `orgId`
    ///      so the sentinel can do that check off-chain.
    function requestSentinelLink(
        uint32 code,
        uint256 orgId,
        address sentinel,
        uint8 kind,
        string calldata message
    ) external override {
        _requireOrgAdmin(orgId, msg.sender);
        _requestSentinelLink(code, orgId, sentinel, kind, message);
    }

    /// @inheritdoc IClueSentinel
    function acceptSentinelLink(uint32 code) external override {
        uint256 sentinelId = _sentinelIdByAccount[msg.sender];
        if (sentinelId == 0) revert CallerNotSentinel(msg.sender);
        if (!_sentinelActive[sentinelId]) revert SentinelNotActive(sentinelId);

        uint256 position = _sentinelRequestIndex[sentinelId][code];
        if (position == 0) revert SentinelLinkRequestNotFound(code, sentinelId);
        SentinelLinkRequest storage request = _sentinelLinkRequests[sentinelId][position - 1];
        uint256 orgId = request.orgId;
        uint8 kind = request.kind;

        // The sentinel's kind is fixed at registration; re-check the request anyway.
        uint8 sentinelKind = _sentinels[sentinelId].kind;
        if ((kind & sentinelKind) != kind) revert SentinelKindMismatch(kind, sentinelKind);

        _removeSentinelLinkRequest(code, sentinelId);
        _linkSentinelToCode(code, sentinelId, orgId, kind);
        emit SentinelLinkRequestAccepted(code, sentinelId, orgId);
    }

    /// @inheritdoc IClueSentinel
    function deleteSentinelLinkRequest(uint32 code) external override {
        uint256 sentinelId = _sentinelIdByAccount[msg.sender];
        if (sentinelId == 0) revert CallerNotSentinel(msg.sender);
        _removeSentinelLinkRequest(code, sentinelId);
    }

    /// @inheritdoc IClueSentinel
    function unlinkSentinel(uint32 code, uint256 sentinelId) external override {
        uint256 orgId = _sentinelLinkOrg[code][sentinelId];
        bool isSentinelAccount =
            sentinelId != 0 && _sentinelIdByAccount[msg.sender] == sentinelId;
        bool isOrgAdmin = orgId != 0 && _isOrgAdmin(orgId, msg.sender);
        if (!isSentinelAccount && !isOrgAdmin && msg.sender != authorizer) {
            revert NotSentinelAccount(sentinelId, msg.sender);
        }
        _unlinkSentinelFromCode(code, sentinelId);
    }

    /// @inheritdoc IClueSentinel
    function clearCodeSentinelLinks(uint32 code) external override onlyAuthorizer {
        uint256[] memory linked = _codeSentinels[code].values();
        for (uint256 i; i < linked.length; ++i) {
            _unlinkSentinelFromCode(code, linked[i]);
        }

        uint256[] memory requested = _codeRequestSentinels[code].values();
        for (uint256 i; i < requested.length; ++i) {
            _removeSentinelLinkRequest(code, requested[i]);
        }
    }

    /// @inheritdoc IClueSentinel
    function resolveSentinel(uint256 sentinelId) external override onlyAuthorizer {
        Sentinel storage sentinel = _sentinels[sentinelId];
        if (sentinel.id == 0) revert SentinelNotFound(sentinelId);

        uint256 count = _sentinelLinkCount[sentinelId];
        if (count != 0) revert SentinelStillLinked(sentinelId, count);
        count = _sentinelLinkRequests[sentinelId].length;
        if (count != 0) revert SentinelStillRequested(sentinelId, count);

        delete _sentinelIdByName[keccak256(bytes(sentinel.name))];
        delete _sentinelIdByAccount[sentinel.account];
        delete _sentinelIdBySigner[sentinel.signer];
        _sentinelIds.remove(sentinelId);
        delete _sentinelActive[sentinelId];
        delete _sentinelLinkCount[sentinelId];
        delete _sentinels[sentinelId];

        emit SentinelResolved(sentinelId);
    }

    /// @inheritdoc IClueSentinel
    function transferAuthorizer(address newAuthorizer) external override onlyAuthorizer {
        if (newAuthorizer == address(0)) revert InvalidSentinelAuthorizer();

        address previous = authorizer;
        authorizer = newAuthorizer;
        emit SentinelAuthorizerSet(previous, newAuthorizer);
    }

    // ERC-165

    function supportsInterface(bytes4 id)
        public
        view
        virtual
        override(IERC165)
        returns (bool)
    {
        return id == type(IClueSentinel).interfaceId || id == type(IERC165).interfaceId;
    }

    // Internal helpers

    /// @dev Kind under which `sentinelId` may act on `code`: zero unless linked and
    ///      active, otherwise the link's accepted kind. The mask against the sentinel's
    ///      immutable kind is defensive; accepted kinds are already subsets.
    function _effectiveKind(uint32 code, uint256 sentinelId) private view returns (uint8) {
        if (!_codeSentinels[code].contains(sentinelId)) return 0;
        if (!_sentinelActive[sentinelId]) return 0;
        return _sentinelLinkKind[code][sentinelId] & _sentinels[sentinelId].kind;
    }

    /// @dev Provider Codes linked to `sentinelId`, converted from the uint256 set.
    function _codesOf(uint256 sentinelId) private view returns (uint32[] memory codes) {
        uint256[] memory ids = _sentinelCodes[sentinelId].values();
        codes = new uint32[](ids.length);
        for (uint256 i; i < ids.length; ++i) {
            codes[i] = uint32(ids[i]);
        }
    }

    /// @dev Records an organisation's request to link `sentinel` to `code`.
    function _requestSentinelLink(
        uint32 code,
        uint256 orgId,
        address sentinel,
        uint8 kind,
        string calldata message
    ) internal {
        if (code == 0) revert InvalidSentinelCode();
        if (!ClueSentinelKinds.isValid(kind)) revert InvalidSentinelKind(kind);
        if (bytes(message).length > MAX_LINK_MESSAGE_LENGTH) revert InvalidLinkMessage();
        if (sentinel == address(0)) revert InvalidSentinelAccount();

        uint256 sentinelId = _sentinelIdByAccount[sentinel];
        if (sentinelId == 0) revert SentinelAccountNotFound(sentinel);
        if (!_sentinelActive[sentinelId]) revert SentinelNotActive(sentinelId);
        uint8 sentinelKind = _sentinels[sentinelId].kind;
        if ((kind & sentinelKind) != kind) revert SentinelKindMismatch(kind, sentinelKind);
        if (_codeSentinels[code].contains(sentinelId)) {
            revert CodeSentinelAlreadyAdded(code, sentinelId);
        }
        if (_sentinelRequestIndex[sentinelId][code] != 0) {
            revert SentinelLinkAlreadyRequested(code, sentinelId);
        }

        SentinelLinkRequest[] storage requests = _sentinelLinkRequests[sentinelId];
        requests.push(
            SentinelLinkRequest({
                code: code,
                orgId: orgId,
                sentinelId: sentinelId,
                kind: kind,
                requester: msg.sender,
                message: message
            })
        );
        _sentinelRequestIndex[sentinelId][code] = requests.length; // 1-based: 0 means absent
        _codeRequestSentinels[code].add(sentinelId);

        emit SentinelLinkRequested(code, sentinelId, orgId, kind, msg.sender, message);
    }

    /// @dev Links an active sentinel to a Provider Code with `kind` and increments its
    ///      link count.
    function _linkSentinelToCode(uint32 code, uint256 sentinelId, uint256 orgId, uint8 kind)
        internal
    {
        Sentinel storage sentinel = _sentinels[sentinelId];
        if (sentinel.id == 0) revert SentinelNotFound(sentinelId);
        if (!_sentinelActive[sentinelId]) revert SentinelNotActive(sentinelId);
        if (!_codeSentinels[code].add(sentinelId)) {
            revert CodeSentinelAlreadyAdded(code, sentinelId);
        }

        _sentinelLinkOrg[code][sentinelId] = orgId;
        _sentinelLinkKind[code][sentinelId] = kind;
        _sentinelLinkCount[sentinelId] += 1;
        _sentinelCodes[sentinelId].add(code);
        emit CodeSentinelLinked(code, sentinelId, orgId, kind, sentinel.account);
    }

    /// @dev Unlinks a sentinel from a Provider Code and decrements its link count.
    function _unlinkSentinelFromCode(uint32 code, uint256 sentinelId) internal {
        if (!_codeSentinels[code].remove(sentinelId)) {
            revert CodeSentinelNotFound(code, sentinelId);
        }

        delete _sentinelLinkOrg[code][sentinelId];
        delete _sentinelLinkKind[code][sentinelId];
        _sentinelLinkCount[sentinelId] -= 1;
        _sentinelCodes[sentinelId].remove(code);
        emit CodeSentinelUnlinked(code, sentinelId, _sentinels[sentinelId].account);
    }

    /// @dev Removes the pending request for (`code`, `sentinelId`) using swap-and-pop,
    ///      keeping the 1-based index map in sync. Reverts if there is no such request.
    function _removeSentinelLinkRequest(uint32 code, uint256 sentinelId) internal {
        uint256 position = _sentinelRequestIndex[sentinelId][code];
        if (position == 0) revert SentinelLinkRequestNotFound(code, sentinelId);

        SentinelLinkRequest[] storage requests = _sentinelLinkRequests[sentinelId];
        uint256 index = position - 1;
        uint256 last = requests.length - 1;
        if (index != last) {
            uint32 movedCode = requests[last].code;
            requests[index] = requests[last];
            _sentinelRequestIndex[sentinelId][movedCode] = position;
        }
        requests.pop();
        delete _sentinelRequestIndex[sentinelId][code];
        _codeRequestSentinels[code].remove(sentinelId);

        emit SentinelLinkRequestDeleted(code, sentinelId);
    }

    /// @dev True when `account` holds the organisation admin role in `orgId`.
    function _isOrgAdmin(uint256 orgId, address account) private view returns (bool) {
        if (orgId == 0) return false;
        return IClueOrganisation(address(this)).hasOrgRole(
            orgId, ClueOrgRoles.ORG_ADMIN_ROLE, account
        );
    }

    /// @dev Reverts unless `account` holds the organisation admin role in `orgId` and the
    ///      organisation is active. Archived organisations are read-only for growth.
    function _requireOrgAdmin(uint256 orgId, address account) private view {
        if (!_isOrgAdmin(orgId, account)) revert NotOrgAdmin(orgId, account);

        IClueOrganisation.Organisation memory org =
            IClueOrganisation(address(this)).organisationOf(orgId);
        if (org.status != IClueOrganisation.OrgStatus.Active) {
            revert IClueOrganisation.OrganisationNotActive(orgId, org.status);
        }
    }

    /// @dev Returns the `[offset, offset + limit)` slice of `requests`, clamped to the
    ///      array bounds. An out-of-range offset or a zero limit returns an empty page.
    function _pageRequests(
        SentinelLinkRequest[] storage requests,
        uint256 offset,
        uint256 limit
    ) private view returns (SentinelLinkRequest[] memory page) {
        uint256 n = requests.length;
        if (offset >= n || limit == 0) return new SentinelLinkRequest[](0);
        if (limit > n - offset) limit = n - offset;

        page = new SentinelLinkRequest[](limit);
        for (uint256 i; i < limit; ++i) {
            page[i] = requests[offset + i];
        }
    }

    /// @dev Name must be 3 to 32 bytes, start with a letter, and use only
    ///      lowercase a-z, 0-9, '.', '_' and '-'. Callers send it already normalized.
    function _validateSentinelName(string calldata name) internal pure {
        bytes calldata b = bytes(name);
        uint256 len = b.length;
        if (len < MIN_SENTINEL_NAME_LENGTH || len > MAX_SENTINEL_NAME_LENGTH) {
            revert InvalidSentinelName();
        }

        for (uint256 i = 0; i < len; ++i) {
            bytes1 c = b[i];
            bool isLower = c >= 0x61 && c <= 0x7a;                // a-z
            bool isDigit = c >= 0x30 && c <= 0x39;                // 0-9
            bool isSep = c == 0x2e || c == 0x5f || c == 0x2d;     // . _ -
            if (!(isLower || isDigit || isSep)) revert InvalidSentinelName();
            if (i == 0 && !isLower) revert InvalidSentinelName();
        }
    }
}
