// SPDX-License-Identifier: MIT
pragma solidity 0.8.20;

import "forge-std/Test.sol";
import "../src/GasComparison.sol";

contract GasComparisonTest is Test {
    AccessWithRequire public withRequire;
    AccessWithCustomError public withError;

    address public owner = address(0x111);
    address public attacker = address(0x999);

    function setUp() public {
        vm.startPrank(owner);
        withRequire = new AccessWithRequire();
        withError = new AccessWithCustomError();
        vm.stopPrank();
    }

    function test_RevertGas_Require() public {
        vm.prank(attacker);
        vm.expectRevert(bytes("Only owner can call this function!"));
        withRequire.restricted();
    }

    function test_RevertGas_CustomError() public {
        vm.prank(attacker);
        vm.expectRevert(AccessWithCustomError.Unauthorized.selector);
        withError.restricted();
    }
}
