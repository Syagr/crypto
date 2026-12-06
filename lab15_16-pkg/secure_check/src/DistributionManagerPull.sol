// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

/// @title DistributionManagerPull – розподіл ETH за моделлю Pull Payment (варіант 8, виправлена версія).
/// @notice Власник лише нараховує суми (без зовнішніх викликів у циклі),
///         а кожен отримувач самостійно виводить свої кошти функцією withdraw().
contract DistributionManagerPull {
    address public immutable owner;
    mapping(address => uint256) public pendingWithdrawals;
    uint256 public totalAllocated;

    event Allocated(address indexed recipient, uint256 amount);
    event Withdrawn(address indexed recipient, uint256 amount);

    error NotOwner();

    constructor() {
        owner = msg.sender;
    }

    modifier onlyOwner() {
        if (msg.sender != owner) revert NotOwner();
        _;
    }

    /// @notice Нарахування сум групі отримувачів. Цикл змінює лише внутрішній стан.
    function allocate(address[] calldata recipients, uint256[] calldata amounts) external payable onlyOwner {
        require(recipients.length == amounts.length, "Length mismatch");
        uint256 sum = 0;
        for (uint256 i = 0; i < recipients.length; i++) {
            require(recipients[i] != address(0), "Zero address");
            pendingWithdrawals[recipients[i]] += amounts[i];
            sum += amounts[i];
            emit Allocated(recipients[i], amounts[i]);
        }
        require(msg.value == sum, "ETH sent must equal total allocation");
        totalAllocated += sum;
    }

    /// @notice Самостійне виведення коштів отримувачем (Checks-Effects-Interactions).
    function withdraw() external {
        // CHECKS
        uint256 amount = pendingWithdrawals[msg.sender];
        require(amount > 0, "Nothing to withdraw");
        // EFFECTS (зміна стану та подія до зовнішнього виклику)
        pendingWithdrawals[msg.sender] = 0;
        totalAllocated -= amount;
        emit Withdrawn(msg.sender, amount);
        // INTERACTIONS
        (bool success, ) = msg.sender.call{value: amount}("");
        require(success, "Transfer failed");
    }
}
