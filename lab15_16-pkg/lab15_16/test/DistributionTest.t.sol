// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "forge-std/Test.sol";
import "../src/DistributionManager.sol";
import "../src/DistributionManagerPull.sol";
import "../src/RejectingReceiver.sol";

/// @notice Варіант 8: зовнішні виклики в циклі (calls-loop) і модель Pull Payment.
contract DistributionTest is Test {
    DistributionManager internal push;
    DistributionManagerPull internal pull;
    RejectingReceiver internal rejecter;
    address internal alice = makeAddr("alice");
    address internal bob = makeAddr("bob");
    address internal carol = makeAddr("carol");

    function setUp() public {
        push = new DistributionManager();
        pull = new DistributionManagerPull();
        rejecter = new RejectingReceiver();
        vm.deal(address(this), 100 ether);
    }

    // 1. Вразлива версія працює, поки всі отримувачі приймають ETH
    function test_Push_DistributesWhenAllAccept() public {
        push.addRecipient(alice, 1 ether);
        push.addRecipient(bob, 2 ether);
        push.fund{value: 3 ether}();
        push.distribute();
        assertEq(alice.balance, 1 ether);
        assertEq(bob.balance, 2 ether);
    }

    // 2. DoS: один отримувач, що відхиляє ETH, блокує виплату всім іншим
    function test_Push_DoS_ByRejectingRecipient() public {
        push.addRecipient(alice, 1 ether);
        push.addRecipient(address(rejecter), 1 ether);
        push.addRecipient(bob, 1 ether);
        push.fund{value: 3 ether}();
        vm.expectRevert(bytes("Transfer failed"));
        push.distribute();
        assertEq(alice.balance, 0, "Alice received nothing");
        assertEq(bob.balance, 0, "Bob received nothing");
        assertEq(address(push).balance, 3 ether, "Funds are stuck in the contract");
    }

    // 3. Pull Payment: кожен виводить сам, проблемний отримувач впливає лише на себе
    function test_Pull_OthersWithdrawDespiteRejectingRecipient() public {
        address[] memory r = new address[](3);
        r[0] = alice; r[1] = address(rejecter); r[2] = bob;
        uint256[] memory a = new uint256[](3);
        a[0] = 1 ether; a[1] = 1 ether; a[2] = 1 ether;
        pull.allocate{value: 3 ether}(r, a);

        vm.prank(alice);
        pull.withdraw();
        vm.prank(bob);
        pull.withdraw();
        assertEq(alice.balance, 1 ether);
        assertEq(bob.balance, 1 ether);

        vm.expectRevert(bytes("Transfer failed"));
        rejecter.tryWithdraw(address(pull));
        assertEq(pull.pendingWithdrawals(address(rejecter)), 1 ether, "Rejecter keeps its own allocation");
        assertEq(address(pull).balance, 1 ether);
    }

    // 4. Повторне виведення неможливе (CEI)
    function test_Pull_NoDoubleWithdraw() public {
        address[] memory r = new address[](1);
        r[0] = carol;
        uint256[] memory a = new uint256[](1);
        a[0] = 2 ether;
        pull.allocate{value: 2 ether}(r, a);
        vm.prank(carol);
        pull.withdraw();
        vm.prank(carol);
        vm.expectRevert(bytes("Nothing to withdraw"));
        pull.withdraw();
        assertEq(carol.balance, 2 ether);
    }

    // 5. Сума ETH має дорівнювати нарахуванню
    function test_Pull_RevertWhen_ValueMismatch() public {
        address[] memory r = new address[](1);
        r[0] = alice;
        uint256[] memory a = new uint256[](1);
        a[0] = 1 ether;
        vm.expectRevert(bytes("ETH sent must equal total allocation"));
        pull.allocate{value: 2 ether}(r, a);
    }

    // 6. Зростання газу distribute() зі збільшенням кількості отримувачів
    function test_Push_GasGrowsWithRecipients() public {
        uint256[3] memory sizes = [uint256(10), 50, 100];
        for (uint256 k = 0; k < sizes.length; k++) {
            DistributionManager d = new DistributionManager();
            for (uint256 i = 0; i < sizes[k]; i++) {
                // forge-lint: disable-next-line(unsafe-typecast)
                d.addRecipient(address(uint160(0x1000 + k * 1000 + i)), 0.01 ether);
            }
            d.fund{value: sizes[k] * 0.01 ether}();
            uint256 g = gasleft();
            d.distribute();
            uint256 used = g - gasleft();
            console.log("recipients:", sizes[k], "gas used by distribute():", used);
        }
    }
}
