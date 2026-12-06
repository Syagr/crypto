// SPDX-License-Identifier: MIT
pragma solidity 0.8.20;

/// @title Digital Vault з обмеженням доступу та можливістю блокування
contract DigitalVault {
    // Змінні стану
    address public owner;
    bool public isLocked;

    // Події
    event Deposited(address indexed sender, uint256 amount);
    event Withdrawn(address indexed to, uint256 amount);
    event LockStatusChanged(bool isLocked);

    // Кастомні помилки
    error Unauthorized();
    error VaultIsLocked();
    error InsufficientBalance(uint256 requested, uint256 available);
    error TransferFailed();

    // Модифікатори доступу
    modifier onlyOwner() {
        if (msg.sender != owner) {
            revert Unauthorized();
        }
        _;
    }

    modifier whenNotLocked() {
        if (isLocked) {
            revert VaultIsLocked();
        }
        _;
    }

    constructor() {
        owner = msg.sender;
        isLocked = false;
    }

    /// @notice Внесення коштів на баланс сховища
    function deposit() external payable whenNotLocked {
        if (msg.value == 0) revert InsufficientBalance(0, 0);
        emit Deposited(msg.sender, msg.value);
    }

    /// @notice Виведення коштів (лише власник)
    function withdraw(uint256 amount) external onlyOwner whenNotLocked {
        uint256 balance = address(this).balance;
        if (amount > balance) {
            revert InsufficientBalance(amount, balance);
        }
        emit Withdrawn(msg.sender, amount);
        (bool success, ) = payable(owner).call{value: amount}("");
        if (!success) {
            revert TransferFailed();
        }
    }

    /// @notice Зміна стану блокування сховища (лише власник)
    function setLock(bool _locked) external onlyOwner {
        isLocked = _locked;
        emit LockStatusChanged(_locked);
    }

    /// @notice Поточний баланс контракту
    function getBalance() external view returns (uint256) {
        return address(this).balance;
    }

    /// @notice Тимчасова функція для порівняння газу (текстовий require)
    function withdrawLegacy() external view {
        require(msg.sender == owner, "Only owner can call this function!");
    }
}
