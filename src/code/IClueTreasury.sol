// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {IERC165} from "@openzeppelin/contracts/utils/introspection/IERC165.sol";
import {IClueConstrict} from "../zlibs/constrict/IClueConstrict.sol";

/**
 * @title IClueTreasury
 * @notice Provider Code custody and code-status surface.
 * @dev Implemented by the abstract {ClueTreasury} module and inherited by {ClueCode}.
 *      Constrict roles are keyed by `type(IClueRegistry).interfaceId`.
 */
interface IClueTreasury is IERC165, IClueConstrict {
    /// @notice Lifecycle of a vaulted Provider Code.
    enum CodeStatus {
        Open,
        Stateless,
        Active,
        Archived
    }

    // Events

    event CodeVaulted(uint32 indexed code, uint256 indexed orgId, address indexed initiator);
    event CodeReleased(uint32 indexed code, uint256 indexed orgId, address indexed receiver);
    event CodeStatusSet(uint32 indexed code, CodeStatus newStatus);

    // Errors

    error NotCodeOwner(uint32 code, address caller);
    error CodeAlreadyVaulted(uint32 code, uint256 existingOrgId);
    error CodeNotVaulted(uint32 code);
    error InvalidCodeStatusTransition(uint32 code, CodeStatus current, CodeStatus next);
    error CodeNotStateless(uint32 code, CodeStatus current);
    error CannotSetOpenViaStatus(uint32 code);
    error InvalidERC721Sender(address sender);
    error InvalidEntitiesAddress();

    // Views

    /// @notice Organisation that holds `code`; zero when the code is not vaulted.
    function codeOrg(uint32 code) external view returns (uint256);

    /// @notice Lifecycle status of `code`.
    function codeStatus(uint32 code) external view returns (CodeStatus);

    /// @notice Provider Codes currently held for `orgId`. Order is not stable after a release.
    function organisationVaultCodes(uint256 orgId) external view returns (uint32[] memory);

    /// @notice All Provider Codes currently vaulted in this contract, and their count.
    ///         Order is not stable after a release.
    function allVaultCodes() external view returns (uint32[] memory codes, uint32 total);

    // Mutations

    /// @notice Vaults an approved Provider Code. Caller must own the token and hold the
    ///         organisation's updater role.
    function vaultCode(uint32 code, uint256 orgId) external;

    /// @notice Releases a Stateless Provider Code to `msg.sender`. Caller must hold the
    ///         organisation's controller role.
    function releaseVaultCode(uint32 code) external;

    /// @notice The only external code-status setter. Caller must hold the constrict role
    ///         registered for `type(IClueRegistry).interfaceId`.
    function setCodeStatus(uint32 code, CodeStatus newStatus) external;

    // Administration

    /// @notice Grants an account the constrict role for a registered interface. Admin only.
    function grantConstrictRole(bytes4 interfaceId, address account) external;

    /// @notice Revokes the constrict role for a registered interface. Admin only.
    function revokeConstrictRole(bytes4 interfaceId, address account) external;
}
