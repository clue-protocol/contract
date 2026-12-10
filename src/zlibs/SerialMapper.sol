// SPDX-License-Identifier: BSD-3-Clause
pragma solidity ^0.8.20;

/// @title SerialMapper
/// @notice Linear mapping between an account SMT position and a nine-digit
///         Clue serial. Position 1 -> serial 111,111,111, position 2 ->
///         serial 111,111,112, ... position 888,888,889 -> serial 999,999,999.
/// @dev Mirrors the Go reference in package pack. Both must share test vectors.
library SerialMapper {
    uint32 internal constant SERIAL_MIN = 111_111_111;
    uint32 internal constant SERIAL_MAX = 999_999_999;

    uint64 internal constant POSITION_MIN = 1;
    // SERIAL_MAX - SERIAL_MIN + 1
    uint64 internal constant POSITION_MAX = 888_888_889;
    uint64 internal constant MAX_SERIALS = POSITION_MAX;

    // SERIAL_MIN - POSITION_MIN
    uint64 internal constant OFFSET = 111_111_110;

    error PositionOutOfRange(uint64 position);
    error SerialOutOfRange(uint32 serial);

    function isValidPosition(uint64 position) internal pure returns (bool) {
        return position >= POSITION_MIN && position <= POSITION_MAX;
    }

    function isValidSerial(uint32 serial) internal pure returns (bool) {
        return serial >= SERIAL_MIN && serial <= SERIAL_MAX;
    }

    /// @notice SMT position -> nine-digit serial. Reverts if out of range.
    function positionToSerial(uint64 position) internal pure returns (uint32) {
        if (!isValidPosition(position)) revert PositionOutOfRange(position);
        // position + OFFSET <= 999,999,999 < 2^32, so the cast is safe.
        return uint32(position + OFFSET);
    }

    /// @notice Nine-digit serial -> SMT position. Reverts if out of range.
    function serialToPosition(uint32 serial) internal pure returns (uint64) {
        if (!isValidSerial(serial)) revert SerialOutOfRange(serial);
        return uint64(serial) - OFFSET;
    }
}
