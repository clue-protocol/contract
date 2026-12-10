// SPDX-License-Identifier: BSD-3-Clause
pragma solidity ^0.8.24;

/**
 * @title IClueTreasuryMinter
 * @notice The minting surface {ClueCode} binds to the constrict type named "Treasury".
 * @dev Kept deliberately minimal so the treasury can grow without changing the
 *      interface id {ClueCode} registers in its constructor. {ClueTreasury} is the
 *      implementation and advertises this id through ERC-165.
 */
interface IClueTreasuryMinter {
    /// @notice The ClueCode NFT contract controlled by this treasury.
    function clueCode() external view returns (address);

    /// @notice Mints one Provider Code to `to`.
    function mint(address to, uint32 code) external;

    /// @notice Mints each code in `codes` to `to`.
    function mintBatch(address to, uint32[] calldata codes) external;
}
