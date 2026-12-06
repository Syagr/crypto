// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {Test} from "forge-std/Test.sol";
import {BatchCommitment} from "../src/BatchCommitment.sol";

contract BatchCommitmentTest is Test {
    BatchCommitment internal bc;
    address internal alice = address(0xA11CE);
    address internal bob = address(0xB0B);

    function setUp() public {
        bc = new BatchCommitment();
    }

    function _leaf(address from, address to, uint256 amount, uint256 nonce) internal pure returns (bytes32) {
        return keccak256(bytes.concat(keccak256(abi.encode(from, to, amount, nonce))));
    }

    function _pair(bytes32 a, bytes32 b) internal pure returns (bytes32) {
        return a < b ? keccak256(abi.encodePacked(a, b)) : keccak256(abi.encodePacked(b, a));
    }

    function test_CommitAndVerify() public {
        // Дерево з трьох записів: root = H(H(l0,l1), l2)
        bytes32 l0 = _leaf(alice, bob, 100, 0);
        bytes32 l1 = _leaf(alice, bob, 250, 1);
        bytes32 l2 = _leaf(bob, alice, 50, 0);
        bytes32 n01 = _pair(l0, l1);
        bytes32 root = _pair(n01, l2);
        bc.commitBatch(1, root, 3, 400);
        assertEq(bc.lastBatchId(), 1);
        bytes32[] memory proof = new bytes32[](2);
        proof[0] = l1;
        proof[1] = l2;
        assertTrue(bc.verifyRecord(1, alice, bob, 100, 0, proof));
        // Змінена сума – доказ не проходить
        assertFalse(bc.verifyRecord(1, alice, bob, 101, 0, proof));
        // Третій запис має доказ з одного елемента
        bytes32[] memory proof2 = new bytes32[](1);
        proof2[0] = n01;
        assertTrue(bc.verifyRecord(1, bob, alice, 50, 0, proof2));
    }

    function test_RevertWhen_NotOperator() public {
        vm.prank(alice);
        vm.expectRevert(BatchCommitment.NotOperator.selector);
        bc.commitBatch(1, keccak256("root"), 1, 1);
    }

    function test_RevertWhen_WrongBatchOrder() public {
        vm.expectRevert(abi.encodeWithSelector(BatchCommitment.UnexpectedBatchId.selector, 1, 2));
        bc.commitBatch(2, keccak256("root"), 1, 1);
    }

    function test_RevertWhen_UnknownBatch() public {
        bytes32[] memory proof = new bytes32[](0);
        vm.expectRevert(abi.encodeWithSelector(BatchCommitment.UnknownBatch.selector, 7));
        bc.verifyRecord(7, alice, bob, 1, 0, proof);
    }
}
