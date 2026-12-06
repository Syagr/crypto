// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

contract VulnerableVault {
    mapping(address => uint256) public balances;

    // Внесення коштів
    function deposit() external payable {
        require(msg.value > 0, "Amount must be positive");
        balances[msg.sender] += msg.value;
    }

    // Зняття коштів
    function withdraw() external {
        uint256 amount = balances[msg.sender];
        require(amount > 0, "Insufficient balance");

        // Зовнішній виклик виконується
        // до оновлення внутрішнього балансу
        (bool success, ) = msg.sender.call{value: amount}("");
        require(success, "Transfer failed");

        // Оновлення балансу після переказу
        balances[msg.sender] = 0;
    }

    // Перевірка балансу контракту
    function getContractBalance() external view returns (uint256) {
        return address(this).balance;
    }
}
