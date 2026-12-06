// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "forge-std/Test.sol";
import "../src/VulnerableVault.sol";
import "../src/SecureVault.sol";
import "../src/ReentrancyAttacker.sol";

contract VaultTest is Test {
    VulnerableVault public vulnerableVault;
    SecureVault public secureVault;
    ReentrancyAttacker public attacker;

    function setUp() public {
        vulnerableVault = new VulnerableVault();
        secureVault = new SecureVault();
        attacker = new ReentrancyAttacker(address(vulnerableVault));

        // Створення користувача, який поповнює сховища
        address depositor = makeAddr("depositor");
        // Надання користувачу коштів для поповнення сховищ
        vm.deal(depositor, 10 ether);
        // Поповнення вразливого сховища на 5 ETH
        vm.prank(depositor);
        vulnerableVault.deposit{value: 5 ether}();
        // Поповнення захищеного сховища на 5 ETH
        vm.prank(depositor);
        secureVault.deposit{value: 5 ether}();
        // Фінансування тестового контракту для проведення атаки
        vm.deal(address(this), 1 ether);
    }

    // Перевірка експлуатації вразливості повторного входу
    function testReentrancyAttack() public {
        attacker.attack{value: 1 ether}();
        assertEq(address(vulnerableVault).balance, 0, "Vault should be drained");
        assertEq(address(attacker).balance, 6 ether, "Attacker should receive 6 ETH");
    }

    // Перевірка захищеної версії сховища
    function testSecureVault() public {
        ReentrancyAttacker secureAttacker = new ReentrancyAttacker(address(secureVault));
        secureAttacker.attack{value: 1 ether}();
        assertEq(address(secureVault).balance, 5 ether, "Secure vault should retain funds");
        assertEq(address(secureAttacker).balance, 1 ether, "Attacker should receive only own deposit");
        assertEq(secureVault.balances(address(secureAttacker)), 0, "Attacker balance should be zero");
    }
}
