// SPDX-License-Identifier: BSD-3-Clause
pragma solidity ^0.8.24;

/**
 * @title IClueSigners
 * @notice Signer surface: append-only Ed25519 keys and their breach status.
 * @dev The functions are implemented by {ClueSigners}. One deployment owns one signer
 *      set, so no organisation id is passed. Events and errors live here so clients
 *      can decode them from the interface alone.
 */
interface IClueSigners {
    /// @notice Status of an Ed25519 signer registered for an organisation.
    enum SignerStatus {
        None,
        Active,
        Breached
    }

    // Events

    event SignerAdded(bytes32 indexed signer, address indexed sender);
    event SignerBreached(bytes32 indexed signer, address indexed sender);

    // Errors

    error InvalidSigner();
    error InvalidSignerKey(bytes32 signer);
    error SignerAlreadyAdded(bytes32 signer);
    error SignerNotFound(bytes32 signer);
    error SignerIndexOutOfBounds(uint256 index);

    // Views

    /// @notice All Ed25519 signers of this organisation. ORG_CONTROLLER_ROLE only.
    function signersOf() external view returns (bytes32[] memory);

    /// @notice Number of registered signers. ORG_CONTROLLER_ROLE only.
    function signerCount() external view returns (uint256);

    /// @notice The signer at `index`. ORG_CONTROLLER_ROLE only.
    function signerAt(uint256 index) external view returns (bytes32);

    /// @notice A page of signers starting at `offset`, at most `limit` entries.
    ///         ORG_CONTROLLER_ROLE only.
    function signersPage(uint256 offset, uint256 limit)
        external
        view
        returns (bytes32[] memory);

    function signerExists(bytes32 signer) external view returns (SignerStatus);

    // Mutations

    function addSigner(bytes32 signer) external;

    function markSignerBreached(bytes32 signer) external;
}
