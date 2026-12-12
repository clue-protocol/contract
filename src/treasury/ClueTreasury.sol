// SPDX-License-Identifier: BSD-3-Clause
pragma solidity ^0.8.24;

import {AccessControlEnumerable} from "@openzeppelin/contracts/access/extensions/AccessControlEnumerable.sol";
import {IAccessControl} from "@openzeppelin/contracts/access/IAccessControl.sol";
import {IERC721Receiver} from "@openzeppelin/contracts/token/ERC721/IERC721Receiver.sol";
import {IERC165} from "@openzeppelin/contracts/utils/introspection/IERC165.sol";
import {ERC165Checker} from "@openzeppelin/contracts/utils/introspection/ERC165Checker.sol";
import {ReentrancyGuard} from "@openzeppelin/contracts/utils/ReentrancyGuard.sol";
import {IClueCode} from "../code/IClueCode.sol";
import {IClueOrganisation, ClueOrgRoles} from "../organisation/IClueOrganisation.sol";
import {ClueConstants, MAX_BATCH_SIZE} from "./ClueConstants.sol";
import {IClueTreasury} from "./IClueTreasury.sol";
import {IClueTreasuryMinter} from "./IClueTreasuryMinter.sol";

/**
 * @title ClueTreasury
 * @notice Control plane for Provider Codes: organisation ids, NFT vault, code status
 *         and the executor registry.
 * @dev This contract is the sole authority for organisation ids. A user deploys a
 *      {ClueOrganisation}, then calls {vaultCodeAndRegister} to vault an owned Provider
 *      Code. On first use the treasury generates an id for the organisation and records
 *      the address in both directions; later codes reuse that id.
 *
 *      Vaulting pulls the NFT through standard ERC-721 approval; no privileged transfer
 *      path is added. The receiver callback only accepts the in-progress vault transfer
 *      from the configured ClueCode.
 *
 *      The treasury is the ClueCode address granted the constrict type "Treasury", so it
 *      is the only address allowed to mint Provider Codes. {MINTER_ROLE} exposes that
 *      capability inside the treasury.
 *
 *      Roles:
 *        - DEFAULT_ADMIN_ROLE      manages DELEGATOR_ROLE, REGISTRY_ROLE and the network registry
 *        - DELEGATOR_ROLE          grants/revokes MINTER_ROLE and EXECUTOR_MANAGER_ROLE
 *        - MINTER_ROLE             mints Provider Codes
 *        - EXECUTOR_MANAGER_ROLE   approves and revokes executors
 *        - REGISTRY_ROLE           activates a registered code on its first record
 *      Executors are stored in a mapping. Code status is not executor-driven: the
 *      registry activates codes and the owning organisation archives them. Role
 *      membership is enumerable (AccessControlEnumerable); the last DEFAULT_ADMIN_ROLE
 *      cannot be removed.
 *
 *      NOTE: reference implementation, not audited.
 */
contract ClueTreasury is
    ClueConstants,
    AccessControlEnumerable,
    ReentrancyGuard,
    IERC721Receiver,
    IClueTreasury
{
    using ERC165Checker for address;

    // Roles

    /// @dev Manages the operational roles. Only DEFAULT_ADMIN_ROLE can grant it.
    bytes32 public constant DELEGATOR_ROLE = keccak256("DELEGATOR_ROLE");

    /// @dev May mint Provider Codes through this treasury.
    bytes32 public constant MINTER_ROLE = keccak256("MINTER_ROLE");

    /// @dev May approve and revoke executors.
    bytes32 public constant EXECUTOR_MANAGER_ROLE = keccak256("EXECUTOR_MANAGER_ROLE");

    /// @dev May move a registered code from `Stateless` to `Active` on first record.
    bytes32 public constant REGISTRY_ROLE = keccak256("REGISTRY_ROLE");

    // Storage

    /// @dev The Provider Code NFT contract controlled by this treasury.
    IClueCode private immutable _clueCode;

    /// @dev The number of organisations registered. Ids run from 1 to this value.
    uint64 private _organisationCount;

    /// @dev organisation address => id. Zero means the organisation is not registered.
    mapping(address organisation => uint64 orgId) private _orgIds;

    /// @dev id => organisation record.
    mapping(uint64 orgId => Organisation organisation) private _organisations;

    /// @dev code => organisation id that holds it. Zero means the code is not vaulted.
    mapping(uint32 code => uint64 orgId) private _codeOrg;

    /// @dev orgId => held Provider Codes.
    mapping(uint64 orgId => uint32[] codes) private _orgVaultCodes;

    /// @dev orgId => code => index in {_orgVaultCodes} plus one. Zero means not indexed.
    mapping(uint64 orgId => mapping(uint32 code => uint256 indexPlusOne))
        private _orgVaultCodeIndex;

    /// @dev Every Provider Code currently vaulted.
    uint32[] private _vaultCodes;

    /// @dev code => index in {_vaultCodes} plus one. Zero means the code is not indexed.
    mapping(uint32 code => uint256 indexPlusOne) private _vaultCodeIndex;

    /// @dev code => lifecycle status. Default is Open (not vaulted).
    mapping(uint32 code => CodeStatus) private _codeStatus;

    /// @dev code => provider type of a registered Provider Code. Default is None.
    mapping(uint32 code => CodeType) private _codeType;

    /// @dev code => registration record. Human-readable details live in the organisation.
    mapping(uint32 code => Data) private _codeData;

    /// @dev Route code => linked Static Provider Codes served by the Route.
    mapping(uint32 => uint32[]) private _routeStaticCodes;

    /// @dev Static code => Route code it is linked to. Zero means not linked.
    mapping(uint32 staticCode => uint32 routeCode) private _staticRoute;

    /// @dev account => executor record. Presence is the on-chain approval.
    mapping(address account => Executor) private _executors;

    /// @dev Ed25519 key => account. Enforces one executor per key.
    mapping(bytes32 ed25519Key => address account) private _executorByKey;

    /// @dev Approved executor accounts, for enumeration.
    address[] private _executorAccounts;

    /// @dev account => index in {_executorAccounts} plus one. Zero means not listed.
    mapping(address account => uint256 indexPlusOne) private _executorIndexPlusOne;

    /// @dev Guards the ERC-721 receiver callback to the in-progress vault transfer.
    bool private _awaitingVaultTransfer;
    uint256 private _expectedVaultToken;

    constructor(address initialAdmin, IClueCode clueCode_) {
        if (address(clueCode_) == address(0)) revert InvalidClueCode();
        _clueCode = clueCode_;

        _setRoleAdmin(MINTER_ROLE, DELEGATOR_ROLE);
        _setRoleAdmin(EXECUTOR_MANAGER_ROLE, DELEGATOR_ROLE);

        _grantRole(DEFAULT_ADMIN_ROLE, initialAdmin);
        _grantRole(DELEGATOR_ROLE, initialAdmin);
        _grantRole(MINTER_ROLE, initialAdmin);
        _grantRole(EXECUTOR_MANAGER_ROLE, initialAdmin);
    }

    /// @dev Only the treasury admin may add approved networks.
    function addNetwork(string calldata blockchain, string calldata shortName) external {
        _checkRole(DEFAULT_ADMIN_ROLE, msg.sender);
        addNetwork(Network({blockchain: blockchain, shortName: shortName}));
    }

    // Views

    function clueCode() external view override returns (address) {
        return address(_clueCode);
    }

    function organisationId(address organisation) external view override returns (uint64) {
        return _orgIds[organisation];
    }

    function organisationAddress(uint64 orgId) external view override returns (address) {
        return _organisations[orgId].contractAddress;
    }

    function organisationCount() external view override returns (uint64) {
        return _organisationCount;
    }

    function organisationOf(uint64 orgId) external view override returns (Organisation memory) {
        return _organisations[orgId];
    }

    function codeOrg(uint32 code) external view override returns (uint64) {
        return _codeOrg[code];
    }

    function codeStatus(uint32 code) external view override returns (CodeStatus) {
        return _codeStatus[code];
    }

    function organisationVaultCodes(uint64 orgId)
        external
        view
        override
        returns (uint32[] memory)
    {
        return _orgVaultCodes[orgId];
    }

    function allVaultCodes()
        external
        view
        override
        returns (uint32[] memory codes, uint32 total)
    {
        codes = _vaultCodes;
        total = uint32(codes.length);
    }

    function executorOf(address account) external view override returns (Executor memory) {
        return _executors[account];
    }

    function executorByKey(bytes32 ed25519Key) external view override returns (Executor memory) {
        return _executors[_executorByKey[ed25519Key]];
    }

    function isExecutor(address account) public view override returns (bool) {
        return _executors[account].account != address(0);
    }

    function executorCount() external view override returns (uint256) {
        return _executorAccounts.length;
    }

    function executorAt(uint256 index) external view override returns (Executor memory) {
        if (index >= _executorAccounts.length) revert ExecutorIndexOutOfBounds(index);
        return _executors[_executorAccounts[index]];
    }

    /// @inheritdoc IClueTreasury
    function codeType(uint32 code) external view override returns (CodeType) {
        return _codeType[code];
    }

    /// @inheritdoc IClueTreasury
    function routeStaticCodes(uint32 code) external view override returns (uint32[] memory) {
        return _routeStaticCodes[code];
    }

    /// @inheritdoc IClueTreasury
    function staticRoute(uint32 staticCode) external view override returns (uint32 routeCode) {
        return _staticRoute[staticCode];
    }

    /// @inheritdoc IClueTreasury
    function routeStaticCount(uint32 code) external view override returns (uint256) {
        return _routeStaticCodes[code].length;
    }

    /// @inheritdoc IClueTreasury
    function codeData(uint32 code) external view override returns (Data memory) {
        return _codeData[code];
    }

    // Vault + registration

    /// @notice Pulls `code` from the caller into treasury custody and registers
    ///         `organisation`, generating an id on first use.
    /// @dev The caller must own `code`, hold ORG_CONTROLLER_ROLE on an active
    ///      organisation, and have approved this treasury for the token.
    function vaultCodeAndRegister(uint32 code, address organisation)
        external
        override
        nonReentrant
        returns (uint64 orgId)
    {
        if (
            organisation == address(0)
                || !organisation.supportsInterface(type(IClueOrganisation).interfaceId)
        ) {
            revert InvalidOrganisationAddress();
        }
        if (!IAccessControl(organisation).hasRole(ClueOrgRoles.ORG_CONTROLLER_ROLE, msg.sender)) {
            revert NotOrganisationController(organisation, msg.sender);
        }

        uint64 currentOrg = _codeOrg[code];
        if (currentOrg != 0) revert CodeAlreadyVaulted(code, currentOrg);
        if (_clueCode.ownerOf(code) != msg.sender) revert NotCodeOwner(code, msg.sender);

        orgId = _orgIds[organisation];
        if (orgId == 0) {
            if (_organisationCount == type(uint64).max) revert OrganisationIdOverflow();
            orgId = ++_organisationCount;
            string memory name = IClueOrganisation(organisation).organisation().name;
            _orgIds[organisation] = orgId;
            _organisations[orgId] = Organisation({
                id: orgId,
                name: name,
                contractAddress: organisation,
                verificationLevel: 0
            });
            emit OrganisationRegistered(orgId, organisation, msg.sender);
        }

        _codeOrg[code] = orgId;
        _orgVaultCodes[orgId].push(code);
        _orgVaultCodeIndex[orgId][code] = _orgVaultCodes[orgId].length;
        _vaultCodes.push(code);
        _vaultCodeIndex[code] = _vaultCodes.length;
        emit CodeVaulted(code, orgId, organisation, msg.sender);
        _setCodeStatusStorage(code, CodeStatus.Vault);

        _awaitingVaultTransfer = true;
        _expectedVaultToken = code;
        _clueCode.safeTransferFrom(msg.sender, address(this), code);
        _awaitingVaultTransfer = false;
        _expectedVaultToken = 0;
    }

    /// @notice Withdraws a Vault Provider Code to `msg.sender`. The caller must hold
    ///         ORG_CONTROLLER_ROLE in the organisation that holds the code.
    function withdrawCode(uint32 code) external override nonReentrant {
        uint64 orgId = _codeOrg[code];
        if (orgId == 0) revert CodeNotVaulted(code);

        address organisation = _organisations[orgId].contractAddress;
        if (!IAccessControl(organisation).hasRole(ClueOrgRoles.ORG_CONTROLLER_ROLE, msg.sender)) {
            revert NotOrganisationController(organisation, msg.sender);
        }

        CodeStatus current = _codeStatus[code];
        if (current != CodeStatus.Vault) revert CodeNotVault(code, current);

        delete _codeOrg[code];
        delete _codeType[code];
        delete _codeData[code];
        // Links are only created by registerRouteCode/linkStaticCodes, which move both
        // codes out of Vault, so a withdrawable code never has links. The deletes are
        // defensive.
        delete _routeStaticCodes[code];
        delete _staticRoute[code];
        _removeVaultCode(orgId, code);
        _removeVaultCodeGlobal(code);
        emit CodeReleased(code, orgId, msg.sender);
        _setCodeStatusStorage(code, CodeStatus.Open);

        _clueCode.safeTransferFrom(address(this), msg.sender, code);
    }

    // Organisation admin

    /// @inheritdoc IClueTreasury
    function setOrganisationVerificationLevel(uint64 orgId, uint8 verificationLevel)
        external
        override
        onlyRole(DEFAULT_ADMIN_ROLE)
    {
        Organisation storage org = _organisations[orgId];
        if (org.contractAddress == address(0)) revert OrganisationNotRegistered(orgId);

        org.verificationLevel = verificationLevel;
        emit OrganisationVerificationLevelSet(orgId, verificationLevel, msg.sender);
    }

    // Provider registration (organisation-gated write path)

    /// @inheritdoc IClueTreasury
    function registerStaticCode(uint32 code, bytes32 checksum, string calldata network)
        external
        override
        nonReentrant
        returns (uint64 orgId)
    {
        if (checksum == bytes32(0)) revert InvalidCodeChecksum();
        if (!isNetwork(network)) revert NetworkNotApproved(network);

        address organisation;
        (orgId, organisation) = _callingOrganisation();

        _registerVaultedCode(code, CodeType.Static, orgId);
        _codeData[code] =
            Data({checksum: checksum, blockNumber: uint64(block.number), network: network});
        emit CodeRegistered(code, orgId, organisation, CodeType.Static, organisation);
    }

    /// @inheritdoc IClueTreasury
    function registerStaticCodes(
        uint32[] calldata codes,
        string[] calldata networks,
        bytes32[] calldata checksums
    ) external override nonReentrant returns (uint64 orgId) {
        uint256 count = codes.length;
        if (count == 0) revert EmptyCodeList();
        if (count > MAX_BATCH_SIZE) revert BatchTooLarge(count, MAX_BATCH_SIZE);
        if (count != networks.length) revert StaticNetworkLengthMismatch();
        if (count != checksums.length) revert StaticChecksumLengthMismatch();
        _requireNoDuplicates(codes, count);

        address organisation;
        (orgId, organisation) = _callingOrganisation();

        uint64 registrationBlock = uint64(block.number);
        for (uint256 i; i < count; ++i) {
            bytes32 checksum = checksums[i];
            if (checksum == bytes32(0)) revert InvalidCodeChecksum();

            string calldata network = networks[i];
            if (!isNetwork(network)) revert NetworkNotApproved(network);

            uint32 code = codes[i];
            _registerVaultedCode(code, CodeType.Static, orgId);
            _codeData[code] = Data({
                checksum: checksum,
                blockNumber: registrationBlock,
                network: network
            });
        }

        emit StaticCodesRegistered(orgId, organisation, codes, organisation);
    }

    /// @inheritdoc IClueTreasury
    function registerRouteCode(
        uint32 code,
        bytes32 routeChecksum,
        uint32[] calldata staticCodes,
        string[] calldata staticNetworks,
        bytes32[] calldata staticChecksums
    ) external override nonReentrant returns (uint64 orgId) {
        if (routeChecksum == bytes32(0)) revert InvalidCodeChecksum();
        if (staticCodes.length != staticChecksums.length) revert StaticChecksumLengthMismatch();
        if (staticCodes.length != staticNetworks.length) revert StaticNetworkLengthMismatch();

        uint32 max = _maxLinkedStatics(code);
        if (staticCodes.length > max) {
            revert TooManyLinkedStatics(code, staticCodes.length, max);
        }

        address organisation;
        (orgId, organisation) = _callingOrganisation();

        uint64 registrationBlock = uint64(block.number);
        _registerVaultedCode(code, CodeType.Route, orgId);
        _codeData[code] =
            Data({checksum: routeChecksum, blockNumber: registrationBlock, network: ""});
        emit RouteCodeRegistered(code, orgId, organisation, organisation);

        _registerLinkedStatics(
            code, staticCodes, staticNetworks, staticChecksums, orgId, registrationBlock
        );

        emit RegisterStaticCodesLinked(code, staticCodes, orgId, organisation, organisation);
    }

    /// @inheritdoc IClueTreasury
    function linkStaticCodes(uint32 routeCode, uint32[] calldata staticCodes)
        external
        override
        nonReentrant
        returns (uint64 orgId)
    {
        uint256 count = staticCodes.length;
        if (count == 0) revert EmptyCodeList();
        if (count > MAX_BATCH_SIZE) revert BatchTooLarge(count, MAX_BATCH_SIZE);
        _requireNoDuplicates(staticCodes, count);

        address organisation;
        (orgId, organisation) = _callingOrganisation();

        if (_codeOrg[routeCode] != orgId) {
            revert CodeNotOwnedByOrganisation(routeCode, orgId);
        }
        if (_codeType[routeCode] != CodeType.Route) revert CodeNotRoute(routeCode);
        CodeStatus routeStatus = _codeStatus[routeCode];
        if (routeStatus != CodeStatus.Stateless) {
            revert CodeNotStateless(routeCode, routeStatus);
        }

        uint32[] storage links = _routeStaticCodes[routeCode];
        uint256 total = links.length + count;
        uint32 max = _maxLinkedStatics(routeCode);
        if (total > max) revert TooManyLinkedStatics(routeCode, total, max);

        for (uint256 i; i < count; ++i) {
            uint32 staticCode = staticCodes[i];

            if (_codeOrg[staticCode] != orgId) {
                revert CodeNotOwnedByOrganisation(staticCode, orgId);
            }
            if (_codeType[staticCode] != CodeType.Static) revert CodeNotStatic(staticCode);
            CodeStatus staticStatus = _codeStatus[staticCode];
            if (staticStatus != CodeStatus.Stateless) {
                revert CodeNotStateless(staticCode, staticStatus);
            }

            uint32 linkedTo = _staticRoute[staticCode];
            if (linkedTo != 0) revert StaticAlreadyLinked(staticCode, linkedTo);

            _requireUniqueNetwork(routeCode, links, _codeData[staticCode].network);

            links.push(staticCode);
            _staticRoute[staticCode] = routeCode;
        }

        emit StaticCodesLinked(routeCode, staticCodes, orgId, organisation, organisation);
    }

    /// @inheritdoc IClueTreasury
    function unlinkStaticCodes(uint32 routeCode, uint32[] calldata staticCodes)
        external
        override
        nonReentrant
        returns (uint64 orgId)
    {
        uint256 count = staticCodes.length;
        if (count == 0) revert EmptyCodeList();
        if (count > MAX_BATCH_SIZE) revert BatchTooLarge(count, MAX_BATCH_SIZE);
        _requireNoDuplicates(staticCodes, count);

        address organisation;
        (orgId, organisation) = _callingOrganisation();

        if (_codeOrg[routeCode] != orgId) {
            revert CodeNotOwnedByOrganisation(routeCode, orgId);
        }
        if (_codeType[routeCode] != CodeType.Route) revert CodeNotRoute(routeCode);
        CodeStatus routeStatus = _codeStatus[routeCode];
        if (routeStatus != CodeStatus.Stateless && routeStatus != CodeStatus.Archived) {
            revert RouteNotUnlinkable(routeCode, routeStatus);
        }

        uint32[] storage links = _routeStaticCodes[routeCode];
        for (uint256 i; i < count; ++i) {
            uint32 staticCode = staticCodes[i];

            if (_codeOrg[staticCode] != orgId) {
                revert CodeNotOwnedByOrganisation(staticCode, orgId);
            }
            if (_codeType[staticCode] != CodeType.Static) revert CodeNotStatic(staticCode);
            CodeStatus staticStatus = _codeStatus[staticCode];
            if (staticStatus != CodeStatus.Stateless) {
                revert CodeNotStateless(staticCode, staticStatus);
            }
            if (_staticRoute[staticCode] != routeCode) {
                revert StaticNotLinked(staticCode, routeCode);
            }

            _unlinkStatic(links, staticCode, routeCode);
            delete _staticRoute[staticCode];
        }

        emit StaticCodesUnlinked(routeCode, staticCodes, orgId, organisation, organisation);
    }

    /// @dev Removes `staticCode` from `links`. The array order is not stable.
    function _unlinkStatic(uint32[] storage links, uint32 staticCode, uint32 routeCode) private {
        uint256 length = links.length;
        for (uint256 i; i < length; ++i) {
            if (links[i] == staticCode) {
                links[i] = links[length - 1];
                links.pop();
                return;
            }
        }
        revert StaticNotLinked(staticCode, routeCode);
    }

    /// @dev Reverts when `codes` contains the same code twice.
    function _requireNoDuplicates(uint32[] calldata codes, uint256 count) private pure {
        for (uint256 i; i < count; ++i) {
            uint32 code = codes[i];
            for (uint256 j; j < i; ++j) {
                if (codes[j] == code) revert DuplicateCodeInBatch(code);
            }
        }
    }

    /// @dev Reverts when `network` is already served by a Static linked to `routeCode`.
    function _requireUniqueNetwork(
        uint32 routeCode,
        uint32[] storage links,
        string memory network
    ) private view {
        bytes32 networkHash = keccak256(bytes(network));
        for (uint256 i; i < links.length; ++i) {
            if (keccak256(bytes(_codeData[links[i]].network)) == networkHash) {
                revert RouteNetworkAlreadyLinked(routeCode, links[i], network);
            }
        }
    }

    /// @dev Registers every linked Static in `staticCodes` and records it under
    ///      `routeCode`. Split out of {registerRouteCode} to keep the stack shallow.
    function _registerLinkedStatics(
        uint32 routeCode,
        uint32[] calldata staticCodes,
        string[] calldata staticNetworks,
        bytes32[] calldata staticChecksums,
        uint64 orgId,
        uint64 registrationBlock
    ) private {
        uint256 count = staticCodes.length;
        if (count > MAX_BATCH_SIZE) revert BatchTooLarge(count, MAX_BATCH_SIZE);
        _requireNoDuplicates(staticCodes, count);

        uint32[] storage links = _routeStaticCodes[routeCode];
        for (uint256 i; i < count; ++i) {
            bytes32 staticChecksum = staticChecksums[i];
            if (staticChecksum == bytes32(0)) revert InvalidCodeChecksum();

            string calldata staticNetwork = staticNetworks[i];
            if (!isNetwork(staticNetwork)) revert NetworkNotApproved(staticNetwork);

            uint32 staticCode = staticCodes[i];
            _requireUniqueNetwork(routeCode, links, staticNetwork);

            _registerVaultedCode(staticCode, CodeType.Static, orgId);
            _codeData[staticCode] = Data({
                checksum: staticChecksum,
                blockNumber: registrationBlock,
                network: staticNetwork
            });
            links.push(staticCode);
            _staticRoute[staticCode] = routeCode;
        }
    }

    /// @dev Maximum number of Static Provider Codes the Route `code` may link, by grade.
    ///      Grade B (and unknown) Routes may not link any Static codes.
    function _maxLinkedStatics(uint32 code) private view returns (uint32) {
        IClueCode.Grade grade = _clueCode.gradeOf(code);
        if (grade == IClueCode.Grade.S) return MAX_LINKED_STATICS_GRADE_S;
        if (grade == IClueCode.Grade.A) return MAX_LINKED_STATICS_GRADE_A;
        return 0;
    }

    /// @dev Resolves the calling organisation and requires it to be registered.
    ///      Organisation status is not consulted: the organisation contract gates its
    ///      own active-only entry points.
    function _callingOrganisation() private view returns (uint64 orgId, address organisation) {
        organisation = msg.sender;
        orgId = _orgIds[organisation];
        if (orgId == 0) revert InvalidOrganisationAddress();
    }

    /// @dev Shared provider-code registration. The code must already be vaulted in
    ///      treasury custody, still be `Vault`, belong to the calling organisation and
    ///      not have been registered before. Registration moves it to `Stateless`.
    ///      Emitting is left to the caller so a Route can announce all of its linked
    ///      Statics with a single event instead of one event per Static.
    function _registerVaultedCode(uint32 code, CodeType codeType_, uint64 orgId) private {
        if (_clueCode.ownerOf(code) != address(this)) revert CodeNotVaulted(code);
        if (_codeOrg[code] != orgId) revert CodeNotOwnedByOrganisation(code, orgId);
        if (_codeType[code] != CodeType.None) revert CodeAlreadyRegistered(code);

        CodeStatus current = _codeStatus[code];
        if (current != CodeStatus.Vault) revert CodeNotVault(code, current);

        _codeType[code] = codeType_;
        _setCodeStatusStorage(code, CodeStatus.Stateless);
    }

    // Code status

    /// @inheritdoc IClueTreasury
    /// @dev Registry-only. Moves a registered code `Stateless -> Active` on its first
    ///      confirmed chain record.
    function activateCode(uint32 code) external override onlyRole(REGISTRY_ROLE) {
        if (_codeOrg[code] == 0) revert CodeNotVaulted(code);

        CodeStatus current = _codeStatus[code];
        if (current != CodeStatus.Stateless) revert CodeNotStateless(code, current);

        _setCodeStatusStorage(code, CodeStatus.Active);
    }

    /// @inheritdoc IClueTreasury
    /// @dev Owning-organisation only. Moves a registered (`Stateless` or `Active`) code
    ///      to `Archived`; `Archived` is terminal.
    function archiveCode(uint32 code) external override {
        uint64 orgId = _codeOrg[code];
        if (orgId == 0) revert CodeNotVaulted(code);
        if (msg.sender != _organisations[orgId].contractAddress) {
            revert NotOwningOrganisation(code, msg.sender);
        }

        CodeStatus current = _codeStatus[code];
        if (current != CodeStatus.Stateless && current != CodeStatus.Active) {
            revert CodeNotArchivable(code, current);
        }

        _setCodeStatusStorage(code, CodeStatus.Archived);
    }

    /// @dev Writes the status and emits the event.
    ///
    ///      Lifecycle:
    ///        - {vaultCodeAndRegister}: Open -> Vault
    ///        - {registerStaticCode}/{registerRouteCode}: Vault -> Stateless
    ///        - {activateCode}: Stateless -> Active (registry, first record)
    ///        - {archiveCode}: Stateless | Active -> Archived (owning organisation)
    ///        - {withdrawCode}: Vault -> Open
    function _setCodeStatusStorage(uint32 code, CodeStatus newStatus) private {
        _codeStatus[code] = newStatus;
        emit CodeStatusSet(code, newStatus);
    }

    /// @dev Removes `code` from its organisation's list, filling its slot with the last code.
    function _removeVaultCode(uint64 orgId, uint32 code) private {
        uint256 indexPlusOne = _orgVaultCodeIndex[orgId][code];
        if (indexPlusOne == 0) return;

        uint32[] storage codes = _orgVaultCodes[orgId];
        uint256 index = indexPlusOne - 1;
        uint256 last = codes.length - 1;
        if (index != last) {
            uint32 moved = codes[last];
            codes[index] = moved;
            _orgVaultCodeIndex[orgId][moved] = index + 1;
        }
        codes.pop();
        delete _orgVaultCodeIndex[orgId][code];
    }

    /// @dev Removes `code` from the global vault list, filling its slot with the last code.
    function _removeVaultCodeGlobal(uint32 code) private {
        uint256 indexPlusOne = _vaultCodeIndex[code];
        if (indexPlusOne == 0) return;

        uint256 index = indexPlusOne - 1;
        uint256 last = _vaultCodes.length - 1;
        if (index != last) {
            uint32 moved = _vaultCodes[last];
            _vaultCodes[index] = moved;
            _vaultCodeIndex[moved] = index + 1;
        }
        _vaultCodes.pop();
        delete _vaultCodeIndex[code];
    }

    // Executors

    /// @notice Adds or updates the executor keyed by `executor_.account`.
    /// @dev The Ed25519 key must be unique across executors.
    function approveExecutor(Executor calldata executor_)
        external
        override
        onlyRole(EXECUTOR_MANAGER_ROLE)
    {
        address account = executor_.account;
        if (account == address(0)) revert InvalidExecutorAccount(account);
        if (bytes(executor_.name).length == 0) revert InvalidExecutorName();
        if (executor_.ed25519Key == bytes32(0)) revert InvalidExecutorKey(executor_.ed25519Key);

        address keyOwner = _executorByKey[executor_.ed25519Key];
        if (keyOwner != address(0) && keyOwner != account) {
            revert ExecutorKeyInUse(executor_.ed25519Key, keyOwner);
        }

        Executor storage stored = _executors[account];
        if (stored.account == address(0)) {
            _executorAccounts.push(account);
            _executorIndexPlusOne[account] = _executorAccounts.length;
        } else if (stored.ed25519Key != executor_.ed25519Key) {
            delete _executorByKey[stored.ed25519Key];
        }

        _executors[account] = executor_;
        _executorByKey[executor_.ed25519Key] = account;
        emit ExecutorApproved(account, executor_.name, executor_.ed25519Key, msg.sender);
    }

    /// @notice Removes `account` from the executor registry.
    function revokeExecutor(address account) external override onlyRole(EXECUTOR_MANAGER_ROLE) {
        Executor storage stored = _executors[account];
        if (stored.account == address(0)) revert ExecutorNotFound(account);

        delete _executorByKey[stored.ed25519Key];

        uint256 indexPlusOne = _executorIndexPlusOne[account];
        uint256 index = indexPlusOne - 1;
        uint256 last = _executorAccounts.length - 1;
        if (index != last) {
            address moved = _executorAccounts[last];
            _executorAccounts[index] = moved;
            _executorIndexPlusOne[moved] = index + 1;
        }
        _executorAccounts.pop();
        delete _executorIndexPlusOne[account];

        delete _executors[account];
        emit ExecutorRevoked(account, msg.sender);
    }

    // Minting

    function mint(address to, uint32 code) external override onlyRole(MINTER_ROLE) {
        _clueCode.mint(to, uint256(code));
    }

    function mintBatch(address to, uint32[] calldata codes)
        external
        override
        onlyRole(MINTER_ROLE)
    {
        uint256[] memory ids = new uint256[](codes.length);
        for (uint256 i; i < codes.length; ++i) {
            ids[i] = uint256(codes[i]);
        }
        _clueCode.mintBatch(to, ids);
    }

    // ERC-721 receiver

    /// @notice Accepts the Provider Code NFT only during a {vaultCodeAndRegister} transfer.
    function onERC721Received(address, address, uint256 tokenId, bytes calldata)
        external
        view
        override
        returns (bytes4)
    {
        if (
            msg.sender != address(_clueCode) || !_awaitingVaultTransfer
                || tokenId != _expectedVaultToken
        ) revert InvalidERC721Sender(msg.sender);
        return IERC721Receiver.onERC721Received.selector;
    }

    // AccessControl lifecycle

    /// @dev Reverts when removing `account` would leave the treasury without an admin.
    function _revokeRole(bytes32 role, address account)
        internal
        override(AccessControlEnumerable)
        returns (bool)
    {
        if (
            role == DEFAULT_ADMIN_ROLE && hasRole(role, account)
                && getRoleMemberCount(role) <= 1
        ) {
            revert CannotRemoveLastTreasuryAdmin(account);
        }
        return super._revokeRole(role, account);
    }

    // ERC-165

    function supportsInterface(bytes4 id)
        public
        view
        override(AccessControlEnumerable, IERC165)
        returns (bool)
    {
        return id == type(IClueTreasury).interfaceId
            || id == type(IClueTreasuryMinter).interfaceId
            || super.supportsInterface(id);
    }
}
