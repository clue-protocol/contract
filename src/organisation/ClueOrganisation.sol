// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {AccessControlEnumerable} from "@openzeppelin/contracts/access/extensions/AccessControlEnumerable.sol";
import {AccessControl} from "@openzeppelin/contracts/access/AccessControl.sol";
import {IAccessControl} from "@openzeppelin/contracts/access/IAccessControl.sol";
import {IERC165} from "@openzeppelin/contracts/utils/introspection/IERC165.sol";
import {IClueOrganisation, ClueOrgRoles} from "./IClueOrganisation.sol";
import {IClueSigners} from "../zmodules/signers/IClueSigners.sol";
import {ClueSigners} from "../zmodules/signers/ClueSigners.sol";
import {IClueTreasury} from "../treasury/IClueTreasury.sol";
import {MAX_BATCH_SIZE} from "../treasury/ClueConstants.sol";

/**
 * @title ClueOrganisation
 * @notice One organisation of the Clue Protocol: record, roles, signers and
 *         append-only off-chain upload commitments.
 * @dev Deploy one instance per organisation. The organisation id is generated and
 *      owned by {ClueTreasury}; this contract does not store an id. Roles are
 *      OpenZeppelin {AccessControlEnumerable} roles, so `grantRole`, `revokeRole`,
 *      `renounceRole`, `hasRole` and role enumeration are inherited instead of
 *      re-implemented. See {IClueOrganisation} and {ClueOrgRoles}.
 *
 *      Ed25519 signer storage is inherited from {ClueSigners}; one deployment owns one
 *      signer set, so the module is not keyed by organisation id. Independent systems are
 *      not stored here: {sentinelRegistryURI} points the Clue Authenticator at the
 *      off-chain rules, and those systems authenticate with ECDSA crypto addresses.
 *
 *      NOTE: reference implementation, not audited.
 */
contract ClueOrganisation is AccessControlEnumerable, ClueSigners, IClueOrganisation {
    /// @dev The single organisation record.
    Organisation private _record;

    /// @dev code => version => keccak256 of the committed off-chain upload. Zero is unset.
    mapping(uint32 code => mapping(uint32 version => bytes32 hashedUpload)) private _hashedUploads;

    /// @dev code => latest committed upload version. Uploads are sequential and start at 1.
    mapping(uint32 code => uint32 version) private _lastUploadVersion;

    /// @dev code => human-readable Static Provider Code details recorded by this organisation.
    mapping(uint32 code => Static details) private _staticCodes;

    /// @dev code => human-readable Route Provider Code details recorded by this organisation.
    mapping(uint32 code => Route details) private _routes;

    /// @dev Off-chain sentinel registry rules read by the Clue Authenticator. Empty = disabled.
    string private _sentinelRegistryURI;

    /// @dev The ClueTreasury this organisation registers provider codes with.
    IClueTreasury private immutable _treasury;

    constructor(
        address initialOwner,
        IClueTreasury treasury,
        string memory name,
        string memory website,
        bytes32 emailHash,
        bytes32 signer
    ) {
        if (initialOwner == address(0)) revert InvalidOrganisationOwner();
        if (address(treasury) == address(0)) revert InvalidTreasury();
        if (signer == bytes32(0)) revert InvalidSigner();

        _treasury = treasury;

        _record = Organisation({
            name: name,
            status: OrgStatus.Active,
            website: website,
            emailHash: emailHash,
            verificationFlag: 0
        });

        _grantRole(DEFAULT_ADMIN_ROLE, initialOwner);
        _grantRole(ClueOrgRoles.ORG_CONTROLLER_ROLE, initialOwner);
        _grantRole(ClueOrgRoles.ORG_UPDATER_ROLE, initialOwner);
        _grantRole(ClueOrgRoles.ORG_ARCHIVE_CONTROLLER_ROLE, initialOwner);

        _setRoleAdmin(ClueOrgRoles.ORG_CONTROLLER_ROLE, DEFAULT_ADMIN_ROLE);
        _setRoleAdmin(ClueOrgRoles.ORG_UPDATER_ROLE, DEFAULT_ADMIN_ROLE);
        _setRoleAdmin(ClueOrgRoles.ORG_ARCHIVE_CONTROLLER_ROLE, DEFAULT_ADMIN_ROLE);

        _registerInitialSigner(signer);

        emit OrganisationCreated(address(this), initialOwner, name, website, emailHash, signer);
    }

    // Modifiers

    /// @dev Reverts unless this organisation is active.
    modifier whenActive() {
        _requireActiveOrg();
        _;
    }

    // Organisation views

    function organisation() external view override returns (Organisation memory) {
        return _record;
    }

    function sentinelRegistryURI() external view override returns (string memory) {
        return _sentinelRegistryURI;
    }

    /// @inheritdoc IClueOrganisation
    function staticCodeOf(uint32 code) external view override returns (Static memory) {
        return _staticCodes[code];
    }

    /// @inheritdoc IClueOrganisation
    function routeOf(uint32 code) external view override returns (Route memory) {
        return _routes[code];
    }

    // Upload commitments

    function hashedUploadOf(uint32 code, uint32 version)
        external
        view
        override
        returns (bytes32)
    {
        return _hashedUploads[code][version];
    }

    function verifyUpload(uint32 code, uint32 version, bytes32 hash)
        external
        view
        override
        returns (bool)
    {
        bytes32 stored = _hashedUploads[code][version];
        return stored != bytes32(0) && stored == hash;
    }

    // Organisation mutations

    function updateOrganisation(
        string calldata name,
        string calldata website,
        bytes32 emailHash
    ) external override whenActive onlyRole(DEFAULT_ADMIN_ROLE) {
        _record.name = name;
        _record.website = website;
        _record.emailHash = emailHash;

        emit OrganisationUpdated(address(this), name, website, emailHash, msg.sender);
    }

    function archiveOrganisation() external override onlyRole(DEFAULT_ADMIN_ROLE) {
        if (_record.status == OrgStatus.Archived) return;

        _record.status = OrgStatus.Archived;
        emit OrganisationStatusSet(address(this), OrgStatus.Archived, msg.sender);
    }

    function unarchiveOrganisation()
        external
        override
        onlyRole(ClueOrgRoles.ORG_ARCHIVE_CONTROLLER_ROLE)
    {
        OrgStatus current = _record.status;
        if (current != OrgStatus.Archived) revert OrganisationNotArchived(current);

        _record.status = OrgStatus.Active;
        emit OrganisationStatusSet(address(this), OrgStatus.Active, msg.sender);
    }

    function setOrganisationVerificationFlag(uint32 flag)
        external
        override
        whenActive
        onlyRole(DEFAULT_ADMIN_ROLE)
    {
        _record.verificationFlag = flag;
        emit OrganisationVerificationFlagSet(address(this), flag, msg.sender);
    }

    function setSentinelRegistryURI(string calldata uri)
        external
        override
        whenActive
        onlyRole(DEFAULT_ADMIN_ROLE)
    {
        _sentinelRegistryURI = uri;
        emit SentinelRegistryURISet(address(this), uri, msg.sender);
    }

    function setHashedUpload(uint32 code, uint32 version, bytes32 hash)
        external
        override
        whenActive
        onlyRole(ClueOrgRoles.ORG_UPDATER_ROLE)
    {
        if (code == 0) revert InvalidCode();
        if (_staticCodes[code].Code == 0 && _routes[code].Code == 0) {
            revert CodeNotRegistered(code);
        }
        if (hash == bytes32(0)) revert InvalidUploadHash();

        uint32 expected = _lastUploadVersion[code] + 1;
        if (version != expected) revert InvalidUploadVersion(code, expected, version);
        if (_hashedUploads[code][version] != bytes32(0)) {
            revert UploadAlreadyHashed(code, version);
        }

        _lastUploadVersion[code] = version;
        _hashedUploads[code][version] = hash;
        emit CodeUploadHashed(code, version, hash, msg.sender);
    }

    // Provider registration (forwarded to the treasury via the immutable treasury reference)

    /// @inheritdoc IClueOrganisation
    function registerStaticCode(Static calldata details)
        external
        whenActive
        onlyRole(ClueOrgRoles.ORG_CONTROLLER_ROLE)
    {
        uint32 code = details.Code;
        if (code == 0) revert InvalidCode();
        _requireUnregistered(code);
        if (_staticCodes[code].Code != 0) revert StaticCodeAlreadyRegistered(code);
        if (_routes[code].Code != 0) revert RouteCodeAlreadyRegistered(code);

        _staticCodes[code] = details;

        bytes32 checksum = keccak256(abi.encode(details));
        emit StaticCodeRegistered(code, details.Name, details.Network, checksum, msg.sender);

        _treasury.registerStaticCode(code, checksum, details.Network);
    }

    /// @inheritdoc IClueOrganisation
    function registerStaticCodes(Static[] calldata statics)
        external
        whenActive
        onlyRole(ClueOrgRoles.ORG_CONTROLLER_ROLE)
    {
        uint256 count = statics.length;
        if (count == 0) revert EmptyCodeList();
        if (count > MAX_BATCH_SIZE) revert BatchTooLarge(count, MAX_BATCH_SIZE);
        _requireUniqueStatics(statics, count);

        uint32[] memory codes = new uint32[](count);
        string[] memory networks = new string[](count);
        bytes32[] memory checksums = new bytes32[](count);

        for (uint256 i; i < count; ++i) {
            Static calldata current = statics[i];
            uint32 code = current.Code;
            if (code == 0) revert InvalidCode();
            _requireUnregistered(code);
            if (_staticCodes[code].Code != 0) revert StaticCodeAlreadyRegistered(code);
            if (_routes[code].Code != 0) revert RouteCodeAlreadyRegistered(code);

            _staticCodes[code] = current;

            bytes32 checksum = keccak256(abi.encode(current));
            codes[i] = code;
            networks[i] = current.Network;
            checksums[i] = checksum;

            emit StaticCodeRegistered(code, current.Name, current.Network, checksum, msg.sender);
        }

        _treasury.registerStaticCodes(codes, networks, checksums);
    }

    /// @inheritdoc IClueOrganisation
    function registerRouteCode(Route calldata details, Static[] calldata statics)
        external
        whenActive
        onlyRole(ClueOrgRoles.ORG_CONTROLLER_ROLE)
    {
        uint32 code = details.Code;
        if (code == 0) revert InvalidCode();
        _requireUnregistered(code);
        if (_routes[code].Code != 0) revert RouteCodeAlreadyRegistered(code);
        if (_staticCodes[code].Code != 0) revert StaticCodeAlreadyRegistered(code);

        uint256 count = statics.length;
        if (count > MAX_BATCH_SIZE) revert BatchTooLarge(count, MAX_BATCH_SIZE);
        _requireUniqueStatics(statics, count);

        uint32[] memory staticCodes = new uint32[](count);
        string[] memory staticNetworks = new string[](count);
        bytes32[] memory staticChecksums = new bytes32[](count);

        for (uint256 i; i < count; ++i) {
            Static calldata current = statics[i];
            if (current.Code == 0) revert InvalidCode();
            _requireUnregistered(current.Code);
            if (current.Code == code) revert RouteLinkedToItself(code);
            if (_routes[current.Code].Code != 0) {
                revert RouteCodeAlreadyRegistered(current.Code);
            }
            if (_staticCodes[current.Code].Code != 0) {
                revert StaticCodeAlreadyRegistered(current.Code);
            }

            // A Route serves one Static per blockchain: no two linked Statics may
            // report the same network. Exact string comparison.
            for (uint256 j; j < i; ++j) {
                if (keccak256(bytes(statics[j].Network)) == keccak256(bytes(current.Network))) {
                    revert RouteNetworkAlreadyLinked(code, current.Code, current.Network);
                }
            }

            _staticCodes[current.Code] = current;
            staticCodes[i] = current.Code;
            staticNetworks[i] = current.Network;

            bytes32 staticChecksum = keccak256(abi.encode(current));
            staticChecksums[i] = staticChecksum;
            emit StaticCodeRegistered(
                current.Code, current.Name, current.Network, staticChecksum, msg.sender
            );
        }

        _routes[code] = details;

        bytes32 routeChecksum = keccak256(abi.encode(details));
        emit RouteCodeRegistered(code, details.Name, routeChecksum, msg.sender);

        _treasury.registerRouteCode(
            code, routeChecksum, staticCodes, staticNetworks, staticChecksums
        );
    }

    /// @inheritdoc IClueOrganisation
    function linkStaticCodes(uint32 routeCode, uint32[] calldata staticCodes)
        external
        whenActive
        onlyRole(ClueOrgRoles.ORG_CONTROLLER_ROLE)
    {
        uint256 count = staticCodes.length;
        if (count == 0) revert EmptyCodeList();
        if (count > MAX_BATCH_SIZE) revert BatchTooLarge(count, MAX_BATCH_SIZE);
        _requireNoDuplicateCodes(staticCodes, count);
        if (_routes[routeCode].Code == 0) revert CodeNotRegistered(routeCode);

        for (uint256 i; i < count; ++i) {
            if (_staticCodes[staticCodes[i]].Code == 0) {
                revert CodeNotRegistered(staticCodes[i]);
            }
        }

        _treasury.linkStaticCodes(routeCode, staticCodes);
        emit StaticCodesLinked(routeCode, staticCodes, msg.sender);
    }

    /// @inheritdoc IClueOrganisation
    function unlinkStaticCodes(uint32 routeCode, uint32[] calldata staticCodes)
        external
        whenActive
        onlyRole(ClueOrgRoles.ORG_CONTROLLER_ROLE)
    {
        uint256 count = staticCodes.length;
        if (count == 0) revert EmptyCodeList();
        if (count > MAX_BATCH_SIZE) revert BatchTooLarge(count, MAX_BATCH_SIZE);
        _requireNoDuplicateCodes(staticCodes, count);
        if (_routes[routeCode].Code == 0) revert CodeNotRegistered(routeCode);

        for (uint256 i; i < count; ++i) {
            if (_staticCodes[staticCodes[i]].Code == 0) {
                revert CodeNotRegistered(staticCodes[i]);
            }
        }

        _treasury.unlinkStaticCodes(routeCode, staticCodes);
        emit StaticCodesUnlinked(routeCode, staticCodes, msg.sender);
    }

    /// @inheritdoc IClueOrganisation
    function archiveCode(uint32 code) external override whenActive onlyRole(DEFAULT_ADMIN_ROLE) {
        _treasury.archiveCode(code);
    }

    // AccessControl lifecycle hooks

    /// @dev Grants require an active organisation.
    function grantRole(bytes32 role, address account)
        public
        override(AccessControl, IAccessControl)
    {
        _requireActiveOrg();
        super.grantRole(role, account);
    }

    /// @dev Reverts when removing `account` would leave the organisation without an admin.
    function _revokeRole(bytes32 role, address account)
        internal
        override(AccessControlEnumerable)
        returns (bool)
    {
        if (
            role == DEFAULT_ADMIN_ROLE && hasRole(role, account)
                && getRoleMemberCount(role) <= 1
        ) {
            revert CannotRemoveLastOrgAdmin(account);
        }
        if (
            role == ClueOrgRoles.ORG_ARCHIVE_CONTROLLER_ROLE && hasRole(role, account)
                && getRoleMemberCount(role) <= 1
        ) {
            revert CannotRemoveLastArchiveController(account);
        }
        return super._revokeRole(role, account);
    }

    // ClueSigners hooks

    function _requireActiveOrg() internal view override {
        OrgStatus status = _record.status;
        if (status != OrgStatus.Active) revert OrganisationNotActive(status);
    }

    /// @dev Reverts when the batch repeats a Static code or contains the zero code.
    function _requireUniqueStatics(Static[] calldata statics, uint256 count) private pure {
        for (uint256 i; i < count; ++i) {
            uint32 code = statics[i].Code;
            if (code == 0) revert InvalidCode();
            for (uint256 j; j < i; ++j) {
                if (statics[j].Code == code) revert DuplicateCodeInBatch(code);
            }
        }
    }

    /// @dev Reverts when the batch repeats a code.
    function _requireNoDuplicateCodes(uint32[] calldata codes, uint256 count) private pure {
        for (uint256 i; i < count; ++i) {
            uint32 code = codes[i];
            for (uint256 j; j < i; ++j) {
                if (codes[j] == code) revert DuplicateCodeInBatch(code);
            }
        }
    }

    /// @dev Reverts unless the treasury holds `code` in `Vault`, meaning it is vaulted but
    ///      not registered yet. Registration state is read from the treasury status, which
    ///      is the source of truth and also catches a code already registered in any kind.
    function _requireUnregistered(uint32 code) private view {
        IClueTreasury.CodeStatus status = _treasury.codeStatus(code);
        if (
            status == IClueTreasury.CodeStatus.Stateless
                || status == IClueTreasury.CodeStatus.Active
                || status == IClueTreasury.CodeStatus.Archived
        ) {
            revert CodeAlreadyRegistered(code);
        }
        if (status != IClueTreasury.CodeStatus.Vault) revert CodeNotVaulted(code);
    }

    function _requireOrgAdminRole(address account) internal view override {
        _checkRole(DEFAULT_ADMIN_ROLE, account);
    }

    function _requireOrgControllerRole(address account) internal view override {
        _checkRole(ClueOrgRoles.ORG_CONTROLLER_ROLE, account);
    }

    // ERC-165

    function supportsInterface(bytes4 id)
        public
        view
        override(AccessControlEnumerable, IERC165)
        returns (bool)
    {
        return id == type(IClueOrganisation).interfaceId || id == type(IClueSigners).interfaceId
            || super.supportsInterface(id);
    }
}
