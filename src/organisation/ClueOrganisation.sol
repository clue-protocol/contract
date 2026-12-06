// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {AccessControlEnumerable} from "@openzeppelin/contracts/access/extensions/AccessControlEnumerable.sol";
import {AccessControl} from "@openzeppelin/contracts/access/AccessControl.sol";
import {IAccessControl} from "@openzeppelin/contracts/access/IAccessControl.sol";
import {IERC165} from "@openzeppelin/contracts/utils/introspection/IERC165.sol";
import {IClueOrganisation, ClueOrgRoles} from "./IClueOrganisation.sol";
import {IClueSigners} from "../zmodules/signers/IClueSigners.sol";
import {ClueSigners} from "../zmodules/signers/ClueSigners.sol";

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

    /// @dev Off-chain sentinel registry rules read by the Clue Authenticator. Empty = disabled.
    string private _sentinelRegistryURI;

    constructor(
        address initialOwner,
        string memory name,
        string memory website,
        bytes32 emailHash,
        bytes32 signer
    ) {
        if (initialOwner == address(0)) revert InvalidOrganisationOwner();
        if (signer == bytes32(0)) revert InvalidSigner();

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

        _setRoleAdmin(ClueOrgRoles.ORG_CONTROLLER_ROLE, DEFAULT_ADMIN_ROLE);
        _setRoleAdmin(ClueOrgRoles.ORG_UPDATER_ROLE, DEFAULT_ADMIN_ROLE);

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

    function setOrganisationStatus(OrgStatus newStatus)
        external
        override
        onlyRole(DEFAULT_ADMIN_ROLE)
    {
        if (newStatus == OrgStatus.None) revert InvalidOrganisationStatus(newStatus);

        OrgStatus current = _record.status;
        if (current == newStatus) return;

        _record.status = newStatus;
        emit OrganisationStatusSet(address(this), newStatus, msg.sender);
    }

    function archiveOrganisation() external override onlyRole(DEFAULT_ADMIN_ROLE) {
        if (_record.status == OrgStatus.Archived) return;

        _record.status = OrgStatus.Archived;
        emit OrganisationStatusSet(address(this), OrgStatus.Archived, msg.sender);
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
        if (hash == bytes32(0)) revert InvalidUploadHash();
        if (_hashedUploads[code][version] != bytes32(0)) {
            revert UploadAlreadyHashed(code, version);
        }

        _hashedUploads[code][version] = hash;
        emit CodeUploadHashed(code, version, hash, msg.sender);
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
        return super._revokeRole(role, account);
    }

    // ClueSigners hooks

    function _requireActiveOrg() internal view override {
        OrgStatus status = _record.status;
        if (status != OrgStatus.Active) revert OrganisationNotActive(status);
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
