// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {EnumerableSet} from "@openzeppelin/contracts/utils/structs/EnumerableSet.sol";
import {IClueCode} from "../code/IClueCode.sol";
import {IClueTreasury} from "../code/IClueTreasury.sol";
import {ClueOrgRoles} from "../entities/IClueOrganisation.sol";
import {IClueEntities} from "../entities/IClueEntities.sol";

/// @title ClueProvider
/// @notice Static specification of vaulted Provider Codes, split by provider type, plus the
///         link records that connect a Route code to the Static codes it serves.
/// @dev    Holds the provider configuration and the configuration entry points.
abstract contract ClueProvider {
    using EnumerableSet for EnumerableSet.UintSet;

    /// @dev Provider Code NFT, source of grade, ownership and vault state.
    IClueCode public immutable clueCode;

    /// @dev Participant contract, source of organisation-role state.
    IClueEntities public immutable clueEntities;

    // ---------------------------------------------------------------------
    // Types
    // ---------------------------------------------------------------------

    /// @dev Operational mode of a Provider Code. Matches IClueRegistry's providerType.
    enum ProviderType {
        Static,
        Route
    }

    /// @dev How a linked Static code partitions the Route's address space.
    enum PartitionType {
        None,
        Domain,
        Alloc
    }

    /// @notice Configuration of a vaulted Static Provider Code.
    struct StaticProvider {
        bool    configured;
        uint256 orgId;         // Organisation that owns this code
        bytes32 nameHash;      // keccak256 of the normalized resolved name
        bytes32 networkHash;   // keccak256 of the normalized network
        string  name;          // Resolved name, e.g. "USDC Clue Ethereum"
        string  network;       // e.g. "bsc", "eth"
        string  token;         // Token symbol; empty if the code targets the network itself
        bytes   tokenAddress;  // 20 bytes for EVM, 32 bytes for Solana; empty if token is empty
        uint32  allocationLimit;    // Derived from grade: STATIC_ALLOCATION_GRADE_*
    }

    /// @notice Input for configuring a vaulted Static code.
    struct StaticConfig {
        uint32 code;
        string baseName;        // Provider name without the network, e.g. "USDC Clue"
        string network;         // Blockchain network, e.g. "ethereum"
        string tokenSymbol;           // Token symbol; empty if the code targets the network itself
        bytes  tokenAddress;    // Token address bytes; empty iff tokenSymbol is empty
    }

    /// @notice Input for configuring a vaulted Route code.
    struct RouteConfig {
        uint32 code;
        string name;                  // Resolved route name, e.g. "USDC Clue Global"
        PartitionType partitionType;  // None, Domain or Alloc
        uint32 domainStart;           // Domain partition only; zero otherwise
        uint32 domainEnd;             // Domain partition only; zero otherwise
    }

    /// @notice Partition of a Route's address space.
    struct PartitionSpec {
        PartitionType partitionType;
        uint32        domainStart;
        uint32        domainEnd;
    }

    /// @notice Configuration of a vaulted Route Provider Code.
    struct RouteProvider {
        bool    configured;
        uint256 orgId;         // Organisation that owns this code
        bytes32 nameHash;      // keccak256 of the normalized resolved name
        string  name;          // Resolved name, e.g. "USDC Clue Global"
        uint32  allocationLimit;    // Route allocation limit
        PartitionSpec partition;    // Partition of the route's address space
        uint256 linkId;        // 1:1 with this route code; 0 means no link yet
    }

    /// @notice Per-static link record hanging off a Route's single link.
    struct LinkStatic {
        uint32        staticCode;
        uint32        d;            // Static direct ceiling at link time
        uint32        capacity;     // Domain size, or alloc capacity
        uint32        linkedCount;  // Live linked serials for this static
    }

    // ---------------------------------------------------------------------
    // Constants
    // ---------------------------------------------------------------------

    uint256 internal constant MAX_NAME_LENGTH = 48;

    uint32 internal constant STATIC_ALLOCATION_GRADE_S = 500_000_000;
    uint32 internal constant STATIC_ALLOCATION_GRADE_A = 300_000_000;
    uint32 internal constant STATIC_ALLOCATION_GRADE_B = 150_000_000;

    uint32 internal constant ROUTE_ALLOCATION_S = 300_000_000;
    uint32 internal constant ROUTE_ALLOCATION_A = 150_000_000;

    // ---------------------------------------------------------------------
    // Storage
    // ---------------------------------------------------------------------

    /// @dev Code => Static provider configuration.
    mapping(uint32 code => StaticProvider provider) internal _staticProvider;

    /// @dev Code => Route provider configuration.
    mapping(uint32 code => RouteProvider provider) internal _routeProvider;

    /// @dev keccak256(normalized resolved name) => code owner. Zero means unclaimed.
    mapping(bytes32 nameHash => uint32 code) internal _nameOwner;

    /// @dev Next link id to hand out. Starts at 1; 0 means "no link".
    uint64 public nextLinkId = 1;

    /// @dev Link id => statics under that route's link.
    mapping(uint256 linkId => EnumerableSet.UintSet staticCodes) internal _linkStatics;

    /// @dev Link id => route code that owns the link. Reverse of RouteProvider.linkId.
    mapping(uint256 linkId => uint32 routeCode) internal _linkRoute;

    /// @dev Static code => its link record while linked to a route.
    mapping(uint32 staticCode => LinkStatic link) internal _staticLinks;

    /// @dev Static code => link id. A static links to at most one route; 0 means unlinked.
    mapping(uint32 staticCode => uint256 linkId) public linkOfStatic;

    /// @dev Route code => keccak256(normalized network) => used.
    mapping(uint32 routeCode => mapping(bytes32 networkHash => bool used)) internal _networkUsed;

    // ---------------------------------------------------------------------
    // Errors and events
    // ---------------------------------------------------------------------

    /// @dev `code` is not vaulted into an organisation.
    error CodeNotVaulted(uint32 code);

    /// @dev `account` does not hold the required role in `orgId`.
    error UnauthorizedOrgRole(uint256 orgId, bytes32 role, address account);

    /// @dev `code` already has a provider configuration.
    error AlreadyConfigured(uint32 code);

    /// @dev The network is the reserved "global" name.
    error InvalidNetwork();

    /// @dev Token symbol and token address are inconsistent.
    error InvalidToken();

    /// @dev A name is empty, too long, or has invalid characters or spacing.
    error InvalidName();

    /// @dev Another code already owns the resolved name.
    error NameTaken(string name);

    /// @dev `code` has no Route provider configuration.
    error RouteNotConfigured(uint32 code);

    /// @dev `code` has no Static provider configuration.
    error StaticNotConfigured(uint32 code);

    /// @dev Only Grades S and A can be Route codes.
    error InvalidRouteGrade(uint32 code, uint8 grade);

    /// @dev A Domain partition needs `domainEnd >= domainStart`; other partitions need both zero.
    error InvalidPartition();

    /// @dev `staticCode` is already linked to a Route.
    error StaticAlreadyLinked(uint32 staticCode, uint256 linkId);

    /// @dev `staticCode` is not linked to a Route.
    error StaticNotLinked(uint32 staticCode);

    /// @dev Route and Static codes must belong to the same organisation to be linked.
    error RouteOrganisationMismatch(uint32 routeCode, uint32 staticCode);

    /// @dev The Route already serves a Static code on this network.
    error RouteNetworkAlreadyUsed(uint32 routeCode, string network);

    /// @dev A code was configured with its resolved name and organisation.
    event ProviderConfigured(
        uint32 indexed code, ProviderType providerType, string name, uint256 orgId
    );

    /// @dev A Static code was linked to a Route's link record.
    event StaticLinked(uint32 indexed routeCode, uint32 indexed staticCode, uint256 indexed linkId);

    /// @dev A Static code was unlinked from its Route.
    event StaticUnlinked(uint32 indexed routeCode, uint32 indexed staticCode, uint256 indexed linkId);

    // ---------------------------------------------------------------------
    // Constructor
    // ---------------------------------------------------------------------

    constructor(IClueCode clueCode_, IClueEntities clueEntities_) {
        clueCode = clueCode_;
        clueEntities = clueEntities_;
    }

    // ---------------------------------------------------------------------
    // Configuration
    // ---------------------------------------------------------------------

    /**
     * @notice Configures a vaulted Static code: its resolved name and target.
     * @dev The resolved name is `baseName + " " + network`. A token target needs a token
     *      address; a network target has none. Names are ASCII, case-insensitive and unique
     *      across all codes. The allocation limit is not caller-supplied: it is the
     *      STATIC_ALLOCATION_GRADE_* value for the code's grade. Caller must be an org
     *      controller of the vaulted code.
     * @param cfg Static configuration; `cfg.code` must be vaulted and not yet configured.
     */
    function configureStaticCode(StaticConfig calldata cfg) external {
        uint256 orgId = IClueTreasury(address(clueCode)).codeOrg(cfg.code);
        if (orgId == 0) revert CodeNotVaulted(cfg.code);
        if (
            !clueEntities.hasOrgRole(
                orgId, ClueOrgRoles.ORG_CONTROLLER_ROLE, msg.sender
            )
        ) {
            revert UnauthorizedOrgRole(orgId, ClueOrgRoles.ORG_CONTROLLER_ROLE, msg.sender);
        }
        if (_staticProvider[cfg.code].configured || _routeProvider[cfg.code].configured) {
            revert AlreadyConfigured(cfg.code);
        }

        IClueCode.Grade grade = clueCode.gradeOf(cfg.code);

        bytes32 networkHash = keccak256(_normalize(cfg.network));
        if (networkHash == keccak256("global")) revert InvalidNetwork();

        bool hasToken = bytes(cfg.tokenSymbol).length != 0;
        if (hasToken) {
            _normalize(cfg.tokenSymbol); // validates characters only
            if (cfg.tokenAddress.length == 0) revert InvalidToken();
        } else if (cfg.tokenAddress.length != 0) {
            revert InvalidToken();
        }

        string memory resolved = string.concat(cfg.baseName, " ", cfg.network);
        bytes32 nameHash = _claimName(cfg.code, resolved);

        _staticProvider[cfg.code] = StaticProvider({
            configured: true,
            orgId: orgId,
            nameHash: nameHash,
            networkHash: networkHash,
            name: resolved,
            network: cfg.network,
            token: cfg.tokenSymbol,
            tokenAddress: cfg.tokenAddress,
            allocationLimit: _staticAllocation(grade)
        });

        emit ProviderConfigured(cfg.code, ProviderType.Static, resolved, orgId);
    }

    /**
     * @notice Configures a vaulted Route code: its resolved name and address-space partition.
     * @dev Route codes are limited to Grades S and A. The name is ASCII, case-insensitive
     *      and unique across all codes. The allocation limit is the ROUTE_ALLOCATION_*
     *      value for the code's grade. Caller must be an org controller of the vaulted code.
     * @param cfg Route configuration; `cfg.code` must be vaulted and not yet configured.
     */
    function configureRouteCode(RouteConfig calldata cfg) external {
        uint256 orgId = IClueTreasury(address(clueCode)).codeOrg(cfg.code);
        if (orgId == 0) revert CodeNotVaulted(cfg.code);
        if (
            !clueEntities.hasOrgRole(
                orgId, ClueOrgRoles.ORG_CONTROLLER_ROLE, msg.sender
            )
        ) {
            revert UnauthorizedOrgRole(orgId, ClueOrgRoles.ORG_CONTROLLER_ROLE, msg.sender);
        }
        if (_staticProvider[cfg.code].configured || _routeProvider[cfg.code].configured) {
            revert AlreadyConfigured(cfg.code);
        }

        IClueCode.Grade grade = clueCode.gradeOf(cfg.code);
        if (grade == IClueCode.Grade.B) {
            revert InvalidRouteGrade(cfg.code, uint8(grade));
        }

        _validatePartition(cfg.partitionType, cfg.domainStart, cfg.domainEnd);

        bytes32 nameHash = _claimName(cfg.code, cfg.name);

        _routeProvider[cfg.code] = RouteProvider({
            configured: true,
            orgId: orgId,
            nameHash: nameHash,
            name: cfg.name,
            allocationLimit: _routeAllocation(grade),
            partition: PartitionSpec({
                partitionType: cfg.partitionType,
                domainStart: cfg.domainStart,
                domainEnd: cfg.domainEnd
            }),
            linkId: 0
        });

        emit ProviderConfigured(cfg.code, ProviderType.Route, cfg.name, orgId);
    }

    /**
     * @notice Links a configured Static code to a configured Route code.
     * @dev Both codes must belong to the same organisation and the caller must hold that
     *      organisation's controller role. A Static links to at most one Route; a Route
     *      cannot serve two Static codes on the same network. The first link allocates the
     *      Route's link id from {nextLinkId}.
     */
    function linkStaticToRoute(uint32 routeCode, uint32 staticCode) external {
        RouteProvider storage route = _routeProvider[routeCode];
        if (!route.configured) revert RouteNotConfigured(routeCode);

        StaticProvider storage stat = _staticProvider[staticCode];
        if (!stat.configured) revert StaticNotConfigured(staticCode);

        if (route.orgId != stat.orgId) {
            revert RouteOrganisationMismatch(routeCode, staticCode);
        }
        if (
            !clueEntities.hasOrgRole(
                route.orgId, ClueOrgRoles.ORG_CONTROLLER_ROLE, msg.sender
            )
        ) {
            revert UnauthorizedOrgRole(
                route.orgId, ClueOrgRoles.ORG_CONTROLLER_ROLE, msg.sender
            );
        }

        uint256 existingLink = linkOfStatic[staticCode];
        if (existingLink != 0) revert StaticAlreadyLinked(staticCode, existingLink);
        if (_networkUsed[routeCode][stat.networkHash]) {
            revert RouteNetworkAlreadyUsed(routeCode, stat.network);
        }

        uint256 linkId = route.linkId;
        if (linkId == 0) {
            linkId = nextLinkId++;
            route.linkId = linkId;
            _linkRoute[linkId] = routeCode;
        }

        _staticLinks[staticCode] = LinkStatic({
            staticCode: staticCode,
            d: stat.allocationLimit,
            capacity: _linkCapacity(route),
            linkedCount: 0
        });
        _linkStatics[linkId].add(staticCode);
        linkOfStatic[staticCode] = linkId;
        _networkUsed[routeCode][stat.networkHash] = true;

        emit StaticLinked(routeCode, staticCode, linkId);
    }

    /**
     * @notice Unlinks a Static code from its Route.
     * @dev Caller must be an org controller of the organisation that owns the Static.
     *      The Route's link id is cleared when its last Static is removed.
     */
    function unlinkStaticFromRoute(uint32 staticCode) external {
        uint256 linkId = linkOfStatic[staticCode];
        if (linkId == 0) revert StaticNotLinked(staticCode);

        StaticProvider storage stat = _staticProvider[staticCode];
        if (
            !clueEntities.hasOrgRole(
                stat.orgId, ClueOrgRoles.ORG_CONTROLLER_ROLE, msg.sender
            )
        ) {
            revert UnauthorizedOrgRole(
                stat.orgId, ClueOrgRoles.ORG_CONTROLLER_ROLE, msg.sender
            );
        }

        uint32 routeCode = _linkRoute[linkId];

        _linkStatics[linkId].remove(staticCode);
        delete _staticLinks[staticCode];
        delete linkOfStatic[staticCode];
        _networkUsed[routeCode][stat.networkHash] = false;

        if (_linkStatics[linkId].length() == 0) {
            delete _linkRoute[linkId];
            _routeProvider[routeCode].linkId = 0;
        }

        emit StaticUnlinked(routeCode, staticCode, linkId);
    }

    // ---------------------------------------------------------------------
    // Views
    // ---------------------------------------------------------------------

    /// @notice Link record of `staticCode` while linked to a Route; zero-valued when unlinked.
    function staticLinkOf(uint32 staticCode) external view returns (LinkStatic memory) {
        return _staticLinks[staticCode];
    }

    // ---------------------------------------------------------------------
    // Internal helpers
    // ---------------------------------------------------------------------

    /// @dev Static allocation for a grade: S=500M, A=300M, B=150M.
    function _staticAllocation(IClueCode.Grade grade) internal pure returns (uint32) {
        if (grade == IClueCode.Grade.S) return STATIC_ALLOCATION_GRADE_S;
        if (grade == IClueCode.Grade.A) return STATIC_ALLOCATION_GRADE_A;
        return STATIC_ALLOCATION_GRADE_B;
    }

    /// @dev Route allocation for a grade: S=300M, A=150M. Grade B is rejected earlier.
    function _routeAllocation(IClueCode.Grade grade) internal pure returns (uint32) {
        if (grade == IClueCode.Grade.S) return ROUTE_ALLOCATION_S;
        if (grade == IClueCode.Grade.A) return ROUTE_ALLOCATION_A;
        return 0;
    }

    /// @dev Domain partitions need a closed range; the other partition types need zero bounds.
    function _validatePartition(PartitionType partitionType, uint32 domainStart, uint32 domainEnd)
        private
        pure
    {
        if (partitionType == PartitionType.Domain) {
            if (domainEnd < domainStart) revert InvalidPartition();
        } else if (domainStart != 0 || domainEnd != 0) {
            revert InvalidPartition();
        }
    }

    /// @dev Maximum live serials a Static may use under `route`'s partition.
    function _linkCapacity(RouteProvider storage route) private view returns (uint32) {
        PartitionSpec storage p = route.partition;
        if (p.partitionType == PartitionType.Domain) {
            return p.domainEnd - p.domainStart + 1;
        }
        if (p.partitionType == PartitionType.Alloc) return route.allocationLimit;
        return 0;
    }

    /// @dev Reserves the normalized resolved name for `code`. Reverts if another code has it.
    function _claimName(uint32 code, string memory resolved)
        internal
        returns (bytes32 nameHash)
    {
        nameHash = keccak256(_normalize(resolved));
        if (_nameOwner[nameHash] != 0) revert NameTaken(resolved);
        _nameOwner[nameHash] = code;
    }

    /**
     * @dev Normalizes a name: ASCII letters fold to lowercase; digits and single inner
     *      spaces are kept; anything else reverts. A name has 1 to MAX_NAME_LENGTH bytes
     *      and no leading, trailing or doubled space.
     */
    function _normalize(string memory s) internal pure returns (bytes memory out) {
        bytes memory b = bytes(s);
        uint256 len = b.length;
        if (len == 0 || len > MAX_NAME_LENGTH) revert InvalidName();

        out = new bytes(len);
        bool prevSpace = true; // true at the start, so a leading space is rejected
        for (uint256 i; i < len; ++i) {
            bytes1 c = b[i];
            if (c >= 0x41 && c <= 0x5A) c = bytes1(uint8(c) + 32); // A-Z to a-z

            if (c == 0x20) {
                if (prevSpace) revert InvalidName();
                prevSpace = true;
            } else if ((c >= 0x61 && c <= 0x7A) || (c >= 0x30 && c <= 0x39)) {
                prevSpace = false;
            } else {
                revert InvalidName();
            }
            out[i] = c;
        }
        if (prevSpace) revert InvalidName(); // trailing space
    }
}
