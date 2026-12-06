// SPDX-License-Identifier: MIT
pragma solidity 0.8.20;

import "forge-std/Test.sol";
import "../src/MedicalRecords.sol";

contract MedicalRecordsTest is Test {
    MedicalRecords public records;

    address public patient = address(0x111); // власник картки
    address public doctor = address(0x222);
    address public stranger = address(0x333);

    function setUp() public {
        vm.prank(patient);
        records = new MedicalRecords();
    }

    // --- ПОЗИТИВНІ ТЕСТИ ---

    function test_InitialState() public view {
        assertEq(records.owner(), patient, "Owner must be the patient");
        assertFalse(records.hasAccess(doctor), "Doctor must have no access initially");
        assertEq(records.getDiagnosesCount(), 0);
    }

    function test_GrantAccess() public {
        vm.prank(patient);
        records.grantAccess(doctor);
        assertTrue(records.hasAccess(doctor));
    }

    function test_DoctorAddsDiagnosis() public {
        vm.prank(patient);
        records.grantAccess(doctor);

        vm.prank(doctor);
        records.addDiagnosis("Flu");

        assertEq(records.getDiagnosesCount(), 1);
        (address who, string memory text, ) = records.getDiagnosis(0);
        assertEq(who, doctor);
        assertEq(text, "Flu");
    }

    function test_RevokeAccess() public {
        vm.startPrank(patient);
        records.grantAccess(doctor);
        records.revokeAccess(doctor);
        vm.stopPrank();

        assertFalse(records.hasAccess(doctor));
        assertTrue(records.wasRevoked(doctor));
    }

    // --- НЕГАТИВНІ ТЕСТИ ---

    /// @notice Обов'язкова перевірка варіанта 8
    function test_RevertWhen_DoctorWritesAfterRevoke() public {
        vm.startPrank(patient);
        records.grantAccess(doctor);
        records.revokeAccess(doctor);
        vm.stopPrank();

        vm.prank(doctor);
        vm.expectRevert(abi.encodeWithSelector(MedicalRecords.AccessWasRevoked.selector, doctor));
        records.addDiagnosis("Fake diagnosis");

        assertEq(records.getDiagnosesCount(), 0, "Nothing must be written");
    }

    function test_RevertWhen_StrangerGrantsAccess() public {
        vm.prank(stranger);
        vm.expectRevert(MedicalRecords.Unauthorized.selector);
        records.grantAccess(stranger);
    }

    function test_RevertWhen_NoAccessWritesDiagnosis() public {
        vm.prank(stranger);
        vm.expectRevert(abi.encodeWithSelector(MedicalRecords.NoAccess.selector, stranger));
        records.addDiagnosis("Fake");
    }

    function test_RevertWhen_GrantTwice() public {
        vm.startPrank(patient);
        records.grantAccess(doctor);
        vm.expectRevert(abi.encodeWithSelector(MedicalRecords.AlreadyHasAccess.selector, doctor));
        records.grantAccess(doctor);
        vm.stopPrank();
    }

    function test_RevertWhen_EmptyDiagnosis() public {
        vm.prank(patient);
        records.grantAccess(doctor);

        vm.prank(doctor);
        vm.expectRevert(MedicalRecords.EmptyDiagnosis.selector);
        records.addDiagnosis("");
    }

    function test_RevertWhen_GrantZeroAddress() public {
        vm.prank(patient);
        vm.expectRevert(MedicalRecords.InvalidAddress.selector);
        records.grantAccess(address(0));
    }

    // --- ФАЗЗІНГ ---

    /// @notice Будь-який лікар після відкликання доступу не може записати жоден діагноз
    function testFuzz_RevertWhen_WriteAfterRevoke(address anyDoctor, string calldata text) public {
        vm.assume(anyDoctor != address(0));
        vm.assume(bytes(text).length > 0);

        vm.startPrank(patient);
        records.grantAccess(anyDoctor);
        records.revokeAccess(anyDoctor);
        vm.stopPrank();

        vm.prank(anyDoctor);
        vm.expectRevert(abi.encodeWithSelector(MedicalRecords.AccessWasRevoked.selector, anyDoctor));
        records.addDiagnosis(text);

        assertEq(records.getDiagnosesCount(), 0);
    }
}
