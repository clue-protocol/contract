// SPDX-License-Identifier: BSD-3-Clause
pragma solidity ^0.8.24;

import {IClueSigners} from "./IClueSigners.sol";

/**
 * @title ClueSigners
 * @notice Signer module: append-only Ed25519 keys and breach flags.
 * @dev Abstract base intended to be inherited by the organisation module. One
 *      deployment owns one signer set, so storage is not keyed by organisation id.
 *      The inheriting contract supplies status and role checks through the three
 *      internal hooks below.
 *
 *      Signers are append-only. A signer can be added and permanently marked as
 *      breached, but never removed. The full list is readable by controllers only.
 */
abstract contract ClueSigners is IClueSigners {
    // Storage

    /// @dev Ed25519 signers of this organisation. Append-only.
    bytes32[] internal _signers;

    /// @dev signer => true when the private key is known to be exposed.
    mapping(bytes32 signer => bool) internal _breachedSigners;

    // Hooks supplied by the inheriting organisation module

    /// @dev Reverts unless the organisation is active.
    function _requireActiveOrg() internal view virtual;

    /// @dev Reverts unless `account` holds the organisation admin role.
    function _requireOrgAdminRole(address account) internal view virtual;

    /// @dev Reverts unless `account` holds the organisation controller role.
    function _requireOrgControllerRole(address account) internal view virtual;

    // Views

    function signersOf() external view virtual override returns (bytes32[] memory) {
        _requireOrgControllerRole(msg.sender);
        return _signers;
    }

    function signerCount() external view virtual override returns (uint256) {
        _requireOrgControllerRole(msg.sender);
        return _signers.length;
    }

    function signerAt(uint256 index) external view virtual override returns (bytes32) {
        _requireOrgControllerRole(msg.sender);
        if (index >= _signers.length) revert SignerIndexOutOfBounds(index);
        return _signers[index];
    }

    function signersPage(uint256 offset, uint256 limit)
        external
        view
        virtual
        override
        returns (bytes32[] memory page)
    {
        _requireOrgControllerRole(msg.sender);
        uint256 len = _signers.length;
        if (offset > len) revert SignerIndexOutOfBounds(offset);

        uint256 remaining = len - offset;
        uint256 count = limit < remaining ? limit : remaining;
        page = new bytes32[](count);
        for (uint256 i; i < count; ++i) {
            page[i] = _signers[offset + i];
        }
    }

    function signerExists(bytes32 signer)
        external
        view
        virtual
        override
        returns (SignerStatus)
    {
        if (!_isSigner(signer)) return SignerStatus.None;
        return _breachedSigners[signer] ? SignerStatus.Breached : SignerStatus.Active;
    }

    // Mutations

    function addSigner(bytes32 signer) external virtual override {
        _requireOrgAdminRole(msg.sender);
        _requireActiveOrg();

        _addSigner(signer);
    }

    function markSignerBreached(bytes32 signer) external virtual override {
        _requireOrgAdminRole(msg.sender);
        if (!_isSigner(signer)) revert SignerNotFound(signer);

        _breachedSigners[signer] = true;
        emit SignerBreached(signer, msg.sender);
    }

    // Internal helpers

    /// @dev Adds `signer` after validating it. Reverts on the zero key or a duplicate.
    ///      Access control is the caller's responsibility.
    function _addSigner(bytes32 signer) internal {
        if (signer == bytes32(0)) revert InvalidSignerKey(signer);
        if (_isSigner(signer)) revert SignerAlreadyAdded(signer);

        _signers.push(signer);
        emit SignerAdded(signer, msg.sender);
    }

    /// @dev Stores the initial signer of a newly created organisation without emitting
    ///      {SignerAdded}; the creation event already carries the signer.
    function _registerInitialSigner(bytes32 signer) internal {
        _signers.push(signer);
    }

    /// @dev True when `signer` is registered, whether active or breached.
    function _isSigner(bytes32 signer) internal view returns (bool) {
        uint256 len = _signers.length;
        for (uint256 i = 0; i < len; ++i) {
            if (_signers[i] == signer) return true;
        }
        return false;
    }
}
