// SPDX-License-Identifier: BSD-3-Clause
pragma solidity ^0.8.20;

import {ERC165Checker} from "@openzeppelin/contracts/utils/introspection/ERC165Checker.sol";
import {IClueConstrict} from "./IClueConstrict.sol";

/// @title ClueConstrict
/// @notice Lightweight trust layer for Clue contracts split across several
///         deployments to stay under the 24 KB (EIP-170) limit.
///         The "type" of a sibling is its ERC-165 interface id. An address
///         can only be granted a type if it answers `supportsInterface(id)`.
/// @dev The grant, revoke and role-check surface is addressed by name. The name is
///      bound to its ERC-165 interface id once through {registerContractInterface}.
///      Errors and events are declared once in {IClueConstrict} so clients can decode
///      them from the interface.
///
///      Granting and revoking can be permanently disabled in one global, one-way lock
///      via {_lockConstrict}. There is no unlock. Roles granted before the lock keep
///      working afterwards.
abstract contract ClueConstrict is IClueConstrict {
    using ERC165Checker for address;

    // ───────────── Storage ─────────────

    /// @dev Registered interface id => true.
    mapping(bytes4 => bool) private _constrictInterfaces;

    /// @dev keccak256(name) => registered interface id. Zero means the name is unregistered.
    mapping(bytes32 => bytes4) private _constrictInterfaceIdByName;

    /// @dev Registered interface id => account => role granted.
    mapping(bytes4 => mapping(address => bool)) private _constrictRoles;

    /// @inheritdoc IClueConstrict
    bool public override constrictLocked;

    // ───────────── Modifiers ─────────────

    /// @notice Reverts unless `account` was granted the role registered under `name`.
    /// @dev Usage: `hasConstrictRole("Treasury", msg.sender)`
    ///      Reverts with {ConstrictNameNotRegistered} when `name` was never registered.
    modifier hasConstrictRole(string memory name, address account) {
        _requireConstrictRole(name, account);
        _;
    }

    /// @notice Reverts once the one-way constrict lock has been engaged.
    modifier whenConstrictUnlocked() {
        if (constrictLocked) revert ConstrictIsLocked();
        _;
    }

    // ───────────── Internal functions ─────────────

    /// @notice Registers an interface as a valid constrict type.
    /// @dev Internal plumbing only: binds a human-readable name to its ERC-165 id once.
    /// @param name        Unique name used by {hasConstrictRole}, e.g. "Treasury".
    /// @param interfaceId ERC-165 id, e.g. `type(IClueTreasuryMinter).interfaceId`.
    function registerContractInterface(
        string memory name,
        bytes4 interfaceId
    ) internal {
        if (bytes(name).length == 0) revert ConstrictEmptyName();
        // 0x00000000 is meaningless; 0xffffffff is reserved invalid by ERC-165
        if (interfaceId == bytes4(0) || interfaceId == 0xffffffff) {
            revert ConstrictInvalidInterfaceId(interfaceId);
        }
        if (_constrictInterfaces[interfaceId]) {
            revert ConstrictInterfaceAlreadyRegistered(interfaceId);
        }
        bytes32 nameHash = keccak256(bytes(name));
        if (_constrictInterfaceIdByName[nameHash] != bytes4(0)) {
            revert ConstrictNameAlreadyRegistered(name);
        }

        _constrictInterfaces[interfaceId] = true;
        _constrictInterfaceIdByName[nameHash] = interfaceId;
        emit ContractInterfaceRegistered(interfaceId, name);
    }

    /// @notice Grants `account` the role registered under `name`, provided it reports
    ///         support for that interface via ERC-165.
    function grantConstrict(string memory name, address account)
        internal
        whenConstrictUnlocked
    {
        if (account == address(0)) revert ConstrictZeroAddress();
        bytes4 interfaceId = _constrictIdOf(name);
        if (!account.supportsInterface(interfaceId)) {
            revert ConstrictInterfaceNotSupported(interfaceId, account);
        }

        _constrictRoles[interfaceId][account] = true;
        emit ConstrictGranted(interfaceId, account);
    }

    /// @notice Revokes the role registered under `name` from `account`.
    /// @dev Reverts when `account` does not currently hold the role, so a mistyped
    ///      revocation cannot silently succeed.
    function revokeConstrict(string memory name, address account)
        internal
        whenConstrictUnlocked
    {
        bytes4 interfaceId = _constrictIdOf(name);
        if (!_constrictRoles[interfaceId][account]) {
            revert ConstrictRoleNotGranted(interfaceId, account);
        }

        _constrictRoles[interfaceId][account] = false;
        emit ConstrictRevoked(interfaceId, account);
    }

    /// @notice Permanently disables {grantConstrict} and {revokeConstrict}.
    /// @dev One-way: there is no unlock. Call from an owner/admin-gated function.
    function _lockConstrict() internal {
        if (constrictLocked) revert ConstrictIsLocked();
        constrictLocked = true;
        emit ConstrictLocked();
    }

    /// @dev Resolves `name` to its registered interface id; reverts when unregistered.
    function _constrictIdOf(string memory name) private view returns (bytes4 interfaceId) {
        interfaceId = _constrictInterfaceIdByName[keccak256(bytes(name))];
        if (interfaceId == bytes4(0)) revert ConstrictNameNotRegistered(name);
    }

    /// @dev Reverts unless `account` holds the role registered under `name`.
    function _requireConstrictRole(string memory name, address account) private view {
        bytes4 interfaceId = _constrictIdOf(name);
        if (!_constrictRoles[interfaceId][account]) {
            revert ConstrictMissingRole(interfaceId, account);
        }
    }
}
