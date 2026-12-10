// SPDX-License-Identifier: BSD-3-Clause
pragma solidity ^0.8.20;

/**
 * @title IClueConstrict
 * @notice ABI surface of the {ClueConstrict} trust layer: registered interface types
 *         and the accounts granted a role for each type. The role operations themselves
 *         are internal to the inheriting contract and are addressed by name.
 * @dev The one-way lock freezes granting and revoking forever once engaged; roles that
 *      were already granted keep working.
 */
interface IClueConstrict {
    // Errors

    error ConstrictEmptyName();
    error ConstrictNameAlreadyRegistered(string name);
    error ConstrictNameNotRegistered(string name);
    error ConstrictInvalidInterfaceId(bytes4 interfaceId);
    error ConstrictInterfaceAlreadyRegistered(bytes4 interfaceId);
    error ConstrictInterfaceNotRegistered(bytes4 interfaceId);
    error ConstrictZeroAddress();
    error ConstrictInterfaceNotSupported(bytes4 interfaceId, address account);
    error ConstrictMissingRole(bytes4 interfaceId, address account);
    error ConstrictRoleNotGranted(bytes4 interfaceId, address account);
    error ConstrictIsLocked();

    // Events

    event ContractInterfaceRegistered(bytes4 indexed interfaceId, string name);
    event ConstrictGranted(bytes4 indexed interfaceId, address indexed account);
    event ConstrictRevoked(bytes4 indexed interfaceId, address indexed account);
    event ConstrictLocked();

    // Views

    /// @notice True once granting and revoking have been permanently disabled.
    function constrictLocked() external view returns (bool);
}
