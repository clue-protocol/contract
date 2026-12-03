// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {ClueAuthorizer} from "../zlibs/authorizers/ClueAuthorizer.sol";

/// @title ClueChainNetwork
/// @notice Registry of blockchain networks supported by the Clue Protocol.
/// @dev A network is keyed by its canonical name, e.g. "ethereum". Reads are open,
///      registration is restricted to a {ClueAuthorizer} authorizer.
abstract contract ClueChainNetwork is ClueAuthorizer {
    // ---------------------------------------------------------------------
    // Types
    // ---------------------------------------------------------------------

    /// @notice A registered blockchain network.
    struct Network {
        bool   registered;
        string name; // Canonical network name, e.g. "ethereum", "bitcoin"
        string symbol; // Canonical short name of the network, e.g. "eth", "btc"
    }

    // ---------------------------------------------------------------------
    // Constants
    // ---------------------------------------------------------------------

    uint256 internal constant MAX_NETWORK_NAME_LENGTH = 64;

    // ---------------------------------------------------------------------
    // Storage
    // ---------------------------------------------------------------------

    /// @dev keccak256(normalized name) => network.
    mapping(bytes32 nameHash => Network network) internal _networks;

    /// @notice Number of networks registered so far.
    uint256 public networkCount;

    // ---------------------------------------------------------------------
    // Errors and events
    // ---------------------------------------------------------------------

    /// @dev A network name is empty, too long, or has invalid characters.
    error InvalidNetworkName();

    /// @dev A network with this name is already registered.
    error NetworkAlreadyRegistered(string name);

    /// @dev No network is registered under this name.
    error NetworkNotFound(string name);

    /// @dev A network was registered under its name.
    event NetworkRegistered(bytes32 indexed nameHash, string name);

    // ---------------------------------------------------------------------
    // Registration
    // ---------------------------------------------------------------------

    /// @notice Registers a network under `name`.
    /// @dev Caller must be an authorizer. Names are ASCII, case-insensitive and unique.
    /// @return nameHash The key the network is stored under.
    function registerNetwork(string calldata name, string calldata sym)
        external
        virtual
        onlyAuthorizer
        returns (bytes32 nameHash)
    {
        nameHash = _registerNetwork(name, sym);
    }

    /// @dev Registers a network without an authorizer check; callers must gate writes.
    function _registerNetwork(string calldata name, string calldata sym ) internal returns (bytes32 nameHash) {
        nameHash = keccak256(_normalizeName(name));
        if (_networks[nameHash].registered) revert NetworkAlreadyRegistered(name);

        _networks[nameHash] = Network({registered: true, name: name, symbol: sym});
        ++networkCount;

        emit NetworkRegistered(nameHash, name);
    }

    // ---------------------------------------------------------------------
    // Views
    // ---------------------------------------------------------------------

    /// @notice Network registered under `name`. Reverts if there is none.
    function networkOf(string calldata name) external view returns (Network memory) {
        Network storage net = _networks[keccak256(_normalizeName(name))];
        if (!net.registered) revert NetworkNotFound(name);
        return net;
    }

    /// @notice True when a network is registered under `name`.
    function isNetworkRegistered(string calldata name) external view returns (bool) {
        return _networks[keccak256(_normalizeName(name))].registered;
    }

    // ---------------------------------------------------------------------
    // Internal helpers
    // ---------------------------------------------------------------------

    /// @dev Normalizes a name: ASCII letters fold to lowercase; digits and single inner
    ///      spaces are kept; anything else reverts. A name has 1 to MAX_NETWORK_NAME_LENGTH
    ///      bytes and no leading, trailing or doubled space.
    function _normalizeName(string calldata s) internal pure returns (bytes memory out) {
        bytes calldata b = bytes(s);
        uint256 len = b.length;
        if (len == 0 || len > MAX_NETWORK_NAME_LENGTH) revert InvalidNetworkName();

        out = new bytes(len);
        bool prevSpace = true; // true at the start, so a leading space is rejected
        for (uint256 i; i < len; ++i) {
            bytes1 c = b[i];
            if (c >= 0x41 && c <= 0x5A) c = bytes1(uint8(c) + 32); // A-Z to a-z

            if (c == 0x20) {
                if (prevSpace) revert InvalidNetworkName();
                prevSpace = true;
            } else if ((c >= 0x61 && c <= 0x7A) || (c >= 0x30 && c <= 0x39)) {
                prevSpace = false;
            } else {
                revert InvalidNetworkName();
            }
            out[i] = c;
        }
        if (prevSpace) revert InvalidNetworkName(); // trailing space
    }
}
