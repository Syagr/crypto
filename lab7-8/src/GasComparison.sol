// SPDX-License-Identifier: MIT
pragma solidity 0.8.20;

/// @notice Варіант 1: перевірка доступу через require з текстом
contract AccessWithRequire {
    address public owner;

    constructor() {
        owner = msg.sender;
    }

    function restricted() external view {
        require(msg.sender == owner, "Only owner can call this function!");
    }
}

/// @notice Варіант 2: перевірка доступу через кастомну помилку
contract AccessWithCustomError {
    address public owner;

    error Unauthorized();

    constructor() {
        owner = msg.sender;
    }

    function restricted() external view {
        if (msg.sender != owner) revert Unauthorized();
    }
}
