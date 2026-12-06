// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

/// @title DistributionManager – розподіл ETH між групою отримувачів (варіант 8, вразлива версія).
/// @notice Масова виплата виконує зовнішній виклик для кожного отримувача в циклі (calls-loop):
///         один отримувач, що відхиляє ETH, або надто довгий список блокують усю виплату (DoS).
contract DistributionManager {
    address public immutable owner;
    address[] public recipients;
    mapping(address => uint256) public shares;

    error NotOwner();

    constructor() {
        owner = msg.sender;
    }

    modifier onlyOwner() {
        if (msg.sender != owner) revert NotOwner();
        _;
    }

    /// @notice Додати отримувача з фіксованою сумою виплати.
    function addRecipient(address recipient, uint256 amount) external onlyOwner {
        require(recipient != address(0), "Zero address");
        require(amount > 0, "Zero amount");
        if (shares[recipient] == 0) {
            recipients.push(recipient);
        }
        shares[recipient] += amount;
    }

    /// @notice Поповнення фонду виплат.
    function fund() external payable onlyOwner {}

    /// @notice Масова виплата: перебір усього списку із зовнішнім викликом для кожної адреси.
    function distribute() external onlyOwner {
        for (uint256 i = 0; i < recipients.length; i++) {
            address recipient = recipients[i];
            uint256 amount = shares[recipient];
            shares[recipient] = 0;
            (bool success, ) = recipient.call{value: amount}("");
            require(success, "Transfer failed");
        }
        delete recipients;
    }

    function recipientCount() external view returns (uint256) {
        return recipients.length;
    }
}
