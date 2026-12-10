// SPDX-License-Identifier: BSD-3-Clause
pragma solidity ^0.8.24;

import {IERC721} from "@openzeppelin/contracts/token/ERC721/IERC721.sol";
import {IClueConstrict} from "../zmodules/constrict/IClueConstrict.sol";

/**
 * @title IClueCode - Provider Code NFT
 * @notice Interface of the ClueCode ERC-721 (Provider Code ownership).
 *         ClueCode stores ownership, grade, canonical form and lockable metadata only.
 *         Custody, organisation registration and code status live in {ClueTreasury};
 *         capacity, zones and partitions live in ClueRegistry.
 * @dev Minting is gated by the constrict type registered under the name "Treasury".
 *      Administration is owner-gated in the implementation.
 */
interface IClueCode is IERC721, IClueConstrict {
    enum Grade {
        None,
        S,
        A,
        B
    }

    struct Trait {
        string traitType;
        string value;
    }

    struct Metadata {
        string name;
        string description;
        string image;
        string externalUrl;
        Trait[] traits;
    }

    // Events

    event MetadataUpdate(uint256 _tokenId); // ERC-4906
    event BatchMetadataUpdate(uint256 _fromTokenId, uint256 _toTokenId); // ERC-4906
    event MetadataSet(uint256 indexed code);
    event CodeMetadataFrozen(uint256 indexed code);
    event BaseURIUpdated(string newBaseURI);
    event MetadataFrozen();

    // Errors

    error CodeAlreadyMinted(uint256 code);
    error CodeNotMinted(uint256 code);
    error InvalidProviderCode(uint256 code);
    error MetadataIsFrozen();
    error CodeMetadataIsFrozen(uint256 code);
    error LengthMismatch();

    // Constants and state views

    function MAX_SUPPLY() external view returns (uint256);
    function totalMinted() external view returns (uint256);
    function baseURI() external view returns (string memory);
    function metadataFrozen() external view returns (bool);
    function codeFrozen(uint256 code) external view returns (bool);

    // Constrict administration (owner only)

    function grantConstrictRole(string calldata name, address account) external;
    function revokeConstrictRole(string calldata name, address account) external;

    /// @notice Permanently disables granting and revoking constrict roles.
    function lockConstrict() external;

    // Grade and canonical form

    function isValidCode(uint256 code) external pure returns (bool);
    function gradeOf(uint256 code) external pure returns (Grade);
    function canonical(uint256 code) external pure returns (string memory);

    /// @notice True when the Provider Code token has been minted.
    function isMinted(uint256 code) external view returns (bool);

    // Minting (constrict "Treasury" only)

    function mint(address to, uint256 code) external;
    function mintBatch(address to, uint256[] calldata codes) external;

    // Metadata (owner only)

    /// @notice Batch-set one Metadata record per code. `codes` and `meta` must
    ///         have the same length; `codes[i]` receives `meta[i]`.
    function setCodesMeta(uint32[] calldata codes, Metadata[] calldata meta) external;
    function setBaseURI(string calldata newBaseURI) external;
    function freezeCode(uint256 code) external;
    function freezeMetadata() external;

    // Metadata reads

    function metadataOf(uint32 code) external view returns (Metadata memory);
    function hasMetadata(uint32 code) external view returns (bool);
}
