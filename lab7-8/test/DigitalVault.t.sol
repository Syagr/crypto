// SPDX-License-Identifier: MIT
pragma solidity 0.8.20;

import "forge-std/Test.sol";
import "../src/DigitalVault.sol";

contract DigitalVaultTest is Test {
    DigitalVault public vault;

    address public owner = address(0x111);
    address public user = address(0x222);

    function setUp() public {
        vm.prank(owner);
        vault = new DigitalVault();
        vm.deal(user, 10 ether);
        vm.deal(owner, 10 ether);
    }

    // --- ПОЗИТИВНІ ТЕСТИ ---

    function test_InitialState() public view {
        assertEq(vault.owner(), owner, "Owner address mismatch");
        assertFalse(vault.isLocked(), "Vault should not be locked initially");
    }

    function test_DepositSuccess() public {
        vm.prank(user);
        vault.deposit{value: 2 ether}();
        assertEq(vault.getBalance(), 2 ether, "Vault balance should be 2 ETH");
    }

    function test_WithdrawSuccessByOwner() public {
        vm.prank(user);
        vault.deposit{value: 5 ether}();

        uint256 ownerBalanceBefore = owner.balance;
        vm.prank(owner);
        vault.withdraw(2 ether);

        assertEq(vault.getBalance(), 3 ether, "Vault balance should remain 3 ETH");
        assertEq(owner.balance, ownerBalanceBefore + 2 ether, "Owner should receive 2 ETH");
    }

    // --- НЕГАТИВНІ ТЕСТИ ---

    function test_RevertWhen_NonOwnerTriesToWithdraw() public {
        vm.prank(user);
        vault.deposit{value: 3 ether}();

        vm.prank(user);
        vm.expectRevert(DigitalVault.Unauthorized.selector);
        vault.withdraw(1 ether);
    }

    function test_RevertWhen_WithdrawAmountExceedsBalance() public {
        vm.prank(user);
        vault.deposit{value: 1 ether}();

        vm.prank(owner);
        vm.expectRevert(
            abi.encodeWithSelector(DigitalVault.InsufficientBalance.selector, 5 ether, 1 ether)
        );
        vault.withdraw(5 ether);
    }

    function test_RevertWhen_VaultIsLocked() public {
        vm.prank(owner);
        vault.setLock(true);

        vm.prank(user);
        vm.expectRevert(DigitalVault.VaultIsLocked.selector);
        vault.deposit{value: 1 ether}();
    }

    // --- ПОРІВНЯННЯ ГАЗУ: require з текстом ---

    function test_RevertWhen_NonOwnerCallsLegacy() public {
        vm.prank(user);
        vm.expectRevert(bytes("Only owner can call this function!"));
        vault.withdrawLegacy();
    }

    // --- ФАЗЗІНГ ---

    /// @notice Будь-яка сума, більша за баланс, завжди відхиляється
    function testFuzz_RevertWhen_AmountExceedsBalance(uint256 deposit, uint256 amount) public {
        deposit = bound(deposit, 1, 10 ether);
        vm.prank(user);
        vault.deposit{value: deposit}();

        vm.assume(amount > deposit);

        vm.prank(owner);
        vm.expectRevert(
            abi.encodeWithSelector(DigitalVault.InsufficientBalance.selector, amount, deposit)
        );
        vault.withdraw(amount);

        assertEq(vault.getBalance(), deposit, "Balance must not change");
    }
}
