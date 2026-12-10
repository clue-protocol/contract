// SPDX-License-Identifier: BSD-3-Clause
pragma solidity ^0.8.24;

// Maximum number of codes accepted by one batch registration or link call.
// Also bounds the O(n^2) duplicate and network checks of a batch.
uint256 constant MAX_BATCH_SIZE = 50;

/**
 * @title ClueConstants
 * @notice Shared public constants and the approved-network registry of the Clue Protocol.
 * @dev Abstract so it is inherited, never deployed on its own. Keeping the limits here
 *      gives every inheriting contract and every off-chain client one source for the
 *      same numbers.
 *
 *      Serial allocation caps how many Clue serials a Provider Code of a given grade may
 *      allocate. Route link caps how many Static Provider Codes may be linked to a Route
 *      Provider Code of a given grade.
 *
 *      The approved-network registry is keyed by the full blockchain name and stores the
 *      short name used by Provider Codes, so both spellings have one on-chain source.
 *      {addNetwork} is internal; the inheriting contract exposes a guarded entry point.
 *
 *      NOTE: reference implementation, not audited.
 */
abstract contract ClueConstants {
    // Types

    /// @notice An approved blockchain network.
    /// @param blockchain Full blockchain name, used as the registry key (e.g. "Ethereum").
    /// @param shortName Short name used by Provider Codes and Routes (e.g. "ETH").
    struct Network {
        string blockchain;
        string shortName;
    }

    // Events

    /// @notice Emitted when `blockchain` is added to the approved-network registry.
    event NetworkAdded(string blockchain, string shortName, address sender);

    // Errors

    /// @notice The blockchain name or the short name is empty.
    error InvalidNetwork();

    /// @notice `blockchain` is already in the approved-network registry.
    error NetworkAlreadyAdded(string blockchain);

    // Serial allocation, by Provider Code grade

    /// @notice Maximum serial allocation of a Grade S Provider Code.
    uint32 public constant MAX_SERIAL_ALLOCATION_GRADE_S = 500_000_000;

    /// @notice Maximum serial allocation of a Grade A Provider Code.
    uint32 public constant MAX_SERIAL_ALLOCATION_GRADE_A = 300_000_000;

    /// @notice Maximum serial allocation of a Grade B Provider Code.
    uint32 public constant MAX_SERIAL_ALLOCATION_GRADE_B = 150_000_000;

    // Static links per Route Provider Code, by Route grade

    /// @notice Maximum Static Provider Codes a Grade S Route may link.
    uint32 public constant MAX_LINKED_STATICS_GRADE_S = 40;

    /// @notice Maximum Static Provider Codes a Grade A Route may link.
    uint32 public constant MAX_LINKED_STATICS_GRADE_A = 15;

    // Storage

    /// @dev keccak256(bytes(blockchain)) => approved network. An empty short name means
    ///      the blockchain is not approved.
    mapping(bytes32 blockchainHash => Network record) private _networks;

    // Constructor

    /// @dev Seeds the major blockchain networks so a fresh deployment can register
    ///      Static codes immediately. The registry is create-only; the inheriting
    ///      contract exposes a guarded entry point for further networks.
    constructor() {
        addNetwork(Network({blockchain: "Ethereum", shortName: "ETH"}));
        addNetwork(Network({blockchain: "Binance", shortName: "BNB"}));
        addNetwork(Network({blockchain: "Polygon", shortName: "POL"}));
        addNetwork(Network({blockchain: "Arbitrum", shortName: "ARB"}));
        addNetwork(Network({blockchain: "Optimism", shortName: "OP"}));
        addNetwork(Network({blockchain: "Base", shortName: "BASE"}));
        addNetwork(Network({blockchain: "Avalanche", shortName: "AVAX"}));
        addNetwork(Network({blockchain: "Solana", shortName: "SOL"}));
        addNetwork(Network({blockchain: "Tron", shortName: "TRX"}));
        addNetwork(Network({blockchain: "Bitcoin", shortName: "BTC"}));
    }

    // Approved networks

    /// @notice Adds `network` to the approved-network registry.
    /// @dev Internal create path. The inheriting contract exposes the guarded external
    ///      entry point. The blockchain name is the key, so it can be added once and
    ///      cannot be overwritten; both names must be non-empty.
    function addNetwork(Network memory network) internal {
        if (bytes(network.blockchain).length == 0 || bytes(network.shortName).length == 0) {
            revert InvalidNetwork();
        }

        bytes32 blockchainHash = keccak256(bytes(network.blockchain));
        if (bytes(_networks[blockchainHash].shortName).length != 0) {
            revert NetworkAlreadyAdded(network.blockchain);
        }

        _networks[blockchainHash] = network;
        emit NetworkAdded(network.blockchain, network.shortName, msg.sender);
    }

    /// @notice True when `blockchain` is in the approved-network registry.
    function isNetwork(string calldata blockchain) public view returns (bool) {
        return bytes(_networks[keccak256(bytes(blockchain))].shortName).length != 0;
    }

    /// @notice Alias of {isNetwork}.
    function approvedNetwork(string calldata blockchain) public view returns (bool) {
        return isNetwork(blockchain);
    }

    /// @notice The approved network for `blockchain`, or an empty struct when unknown.
    function networkOf(string calldata blockchain) public view returns (Network memory) {
        return _networks[keccak256(bytes(blockchain))];
    }
}
