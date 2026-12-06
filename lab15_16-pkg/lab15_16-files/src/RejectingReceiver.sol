// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

interface IPull {
    function withdraw() external;
}

/// @notice Тестовий отримувач, який відхиляє будь-який вхідний переказ ETH.
contract RejectingReceiver {
    receive() external payable {
        revert("I reject ETH");
    }

    function tryWithdraw(address pull) external {
        IPull(pull).withdraw();
    }
}
