// SPDX-License-Identifier: BSD-3-Clause
pragma solidity ^0.8.24;

import {ERC721} from "@openzeppelin/contracts/token/ERC721/ERC721.sol";
import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";
import {Strings} from "@openzeppelin/contracts/utils/Strings.sol";
import {IERC165} from "@openzeppelin/contracts/utils/introspection/IERC165.sol";
import {IClueCode} from "./IClueCode.sol";
import {IClueTreasuryMinter} from "../treasury/IClueTreasuryMinter.sol";
import {ClueConstrict} from "../zmodules/constrict/ClueConstrict.sol";
import {IClueConstrict} from "../zmodules/constrict/IClueConstrict.sol";

/**
 * @title ClueCode
 * @notice ERC-721 representing ownership of a Provider Code of the Clue Protocol.
 * @dev The Provider Code NFT layer only: ownership, minting, grade, canonical form
 *      and lockable metadata. Organisation registration, custody, code status and
 *      the executor registry are handled by {ClueTreasury}.
 *
 *      Minting is gated by {ClueConstrict}: an address may mint only while it holds
 *      the role of the constrict type registered under the name "Treasury". The owner
 *      can permanently freeze the grant/revoke surface with {lockConstrict}.
 *
 *      Metadata is stored on-chain as a {Metadata} record and returned as-is by
 *      {metadataOf}. {tokenURI} is a traditional URI: `baseURI + canonical(code)`.
 *
 *      NOTE: reference implementation, not audited.
 */
contract ClueCode is ERC721, Ownable, ClueConstrict, IClueCode {
    uint256 public constant MAX_SUPPLY = 90_999;

    uint256 public totalMinted;

    /// @notice Fallback base, used to build `tokenURI` as `baseURI + canonical(code)`.
    string public baseURI;

    /// @notice Once true, no metadata or baseURI can ever change again.
    bool public metadataFrozen;

    mapping(uint256 => Metadata) private _metadata;
    mapping(uint256 => bool) private _hasMetadata;
    mapping(uint256 => bool) public codeFrozen;

    constructor(address initialOwner, string memory initialURI)
        ERC721("Clue Provider Code", "CPC")
        Ownable(initialOwner)
    {
        registerContractInterface("Treasury", type(IClueTreasuryMinter).interfaceId);
        baseURI = initialURI;
    }

    // Constrict administration (owner only)

    function grantConstrictRole(string calldata name, address account)
        external
        onlyOwner
    {
        grantConstrict(name, account);
    }

    function revokeConstrictRole(string calldata name, address account)
        external
        onlyOwner
    {
        revokeConstrict(name, account);
    }

    /// @notice Permanently disables granting and revoking constrict roles.
    /// @dev Once locked, the set of minters can never change again.
    function lockConstrict() external onlyOwner {
        _lockConstrict();
    }

    // Grade and canonical form

    function _grade(uint256 c) private pure returns (Grade) {
        if (c >= 1 && c <= 99) return Grade.S;
        if (c >= 100 && c <= 999) return Grade.A;
        if (c >= 10000 && c <= 99999) return Grade.B;
        return Grade.None;
    }

    function isValidCode(uint256 code) public pure returns (bool) {
        return _grade(code) != Grade.None;
    }

    function gradeOf(uint256 code) public pure returns (Grade g) {
        g = _grade(code);
        if (g == Grade.None) revert InvalidProviderCode(code);
    }

    function canonical(uint256 code) public pure returns (string memory) {
        Grade g = gradeOf(code);
        uint256 width = g == Grade.S ? 2 : g == Grade.A ? 3 : 5;
        bytes memory digits = bytes(Strings.toString(code));
        bytes memory out = new bytes(width);
        uint256 pad = width - digits.length;
        for (uint256 i; i < pad; ++i) out[i] = "0";
        for (uint256 i; i < digits.length; ++i) out[pad + i] = digits[i];
        return string(out);
    }

    // Minting (constrict "Treasury" only)

    /// @notice True if `code` has been minted.
    function isMinted(uint256 code) public view returns (bool) {
        return _ownerOf(code) != address(0);
    }

    function mint(address to, uint256 code)
        external
        hasConstrictRole("Treasury", msg.sender)
    {
        _mintCode(to, code);
    }

    function mintBatch(address to, uint256[] calldata codes)
        external
        hasConstrictRole("Treasury", msg.sender)
    {
        for (uint256 i; i < codes.length; ++i) {
            _mintCode(to, codes[i]);
        }
    }

    function _mintCode(address to, uint256 code) private {
        gradeOf(code);
        if (_ownerOf(code) != address(0)) revert CodeAlreadyMinted(code);

        _mint(to, code);
        unchecked {
            ++totalMinted;
        }
    }

    // Metadata storage (owner only)

    /// @notice Batch-set one Metadata record per code.
    /// @dev `codes[i]` receives `meta[i]`. Both arrays must have the same length.
    ///      Every code must be minted and writable; a frozen code reverts the batch.
    function setCodesMeta(uint32[] calldata codes, Metadata[] calldata meta)
        external
        onlyOwner
    {
        if (codes.length != meta.length) revert LengthMismatch();
        for (uint256 i; i < codes.length; ++i) {
            uint256 code = uint256(codes[i]);
            _checkWritable(code);
            _store(code, meta[i]);
        }
    }

    function _checkWritable(uint256 code) private view {
        gradeOf(code);
        if (!isMinted(code)) revert CodeNotMinted(code);
        if (metadataFrozen) revert MetadataIsFrozen();
        if (codeFrozen[code]) revert CodeMetadataIsFrozen(code);
    }

    function _store(uint256 code, Metadata calldata md) private {
        Metadata storage s = _metadata[code];
        s.name = md.name;
        s.description = md.description;
        s.image = md.image;
        s.externalUrl = md.externalUrl;
        delete s.traits;
        for (uint256 i; i < md.traits.length; ++i) {
            s.traits.push(Trait(md.traits[i].traitType, md.traits[i].value));
        }
        _hasMetadata[code] = true;
        emit MetadataSet(code);
        emit MetadataUpdate(code);
    }

    function setBaseURI(string calldata newBaseURI) external onlyOwner {
        if (metadataFrozen) revert MetadataIsFrozen();
        baseURI = newBaseURI;
        emit BaseURIUpdated(newBaseURI);
        emit BatchMetadataUpdate(1, MAX_SUPPLY);
    }

    /// @notice Permanently lock one code's metadata.
    function freezeCode(uint256 code) external onlyOwner {
        gradeOf(code);
        if (!isMinted(code)) revert CodeNotMinted(code);
        codeFrozen[code] = true;
        emit CodeMetadataFrozen(code);
    }

    /// @notice Permanently lock all metadata and the base URI.
    function freezeMetadata() external onlyOwner {
        metadataFrozen = true;
        emit MetadataFrozen();
    }

    // Metadata reads

    /// @notice The raw stored metadata for `code`.
    function metadataOf(uint32 code) external view returns (Metadata memory) {
        return _metadata[uint256(code)];
    }

    function hasMetadata(uint32 code) external view returns (bool) {
        return _hasMetadata[uint256(code)];
    }

    /// @notice Traditional token URI: `baseURI + canonical(code)`.
    /// @dev Returns an empty string when no base URI is configured.
    function tokenURI(uint256 code) public view override returns (string memory) {
        _requireOwned(code);
        if (bytes(baseURI).length == 0) return "";
        return string.concat(baseURI, canonical(code));
    }

    // ERC-165 (includes ERC-4906)

    function supportsInterface(bytes4 id)
        public
        view
        override(ERC721, IERC165)
        returns (bool)
    {
        return id == bytes4(0x49064906) || id == type(IClueCode).interfaceId
            || id == type(IClueConstrict).interfaceId
            || super.supportsInterface(id);
    }
}
