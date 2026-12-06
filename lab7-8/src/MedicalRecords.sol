// SPDX-License-Identifier: MIT
pragma solidity 0.8.20;

/// @title MedicalRecords - медична картка пацієнта з доступом лікарів
/// @notice Власник (пацієнт) надає або відкликає доступ лікарю за адресою.
///         Записувати діагнози може лише лікар із чинним доступом.
contract MedicalRecords {
    struct Diagnosis {
        address doctor;
        string text;
        uint256 timestamp;
    }

    // Змінні стану
    address public owner;                          // пацієнт
    mapping(address => bool) public hasAccess;     // лікар => чи є доступ
    mapping(address => bool) public wasRevoked;    // лікар => чи відкликано доступ
    Diagnosis[] private diagnoses;

    // Події
    event AccessGranted(address indexed doctor);
    event AccessRevoked(address indexed doctor);
    event DiagnosisAdded(address indexed doctor, uint256 indexed id);

    // Кастомні помилки
    error Unauthorized();
    error InvalidAddress();
    error AlreadyHasAccess(address doctor);
    error NoAccess(address doctor);
    error AccessWasRevoked(address doctor);
    error EmptyDiagnosis();

    modifier onlyOwner() {
        if (msg.sender != owner) revert Unauthorized();
        _;
    }

    modifier onlyDoctor() {
        if (!hasAccess[msg.sender]) {
            if (wasRevoked[msg.sender]) revert AccessWasRevoked(msg.sender);
            revert NoAccess(msg.sender);
        }
        _;
    }

    constructor() {
        owner = msg.sender;
    }

    /// @notice Надати лікарю доступ до картки (лише власник)
    function grantAccess(address doctor) external onlyOwner {
        if (doctor == address(0)) revert InvalidAddress();
        if (hasAccess[doctor]) revert AlreadyHasAccess(doctor);
        hasAccess[doctor] = true;
        wasRevoked[doctor] = false;
        emit AccessGranted(doctor);
    }

    /// @notice Відкликати доступ лікаря (лише власник)
    function revokeAccess(address doctor) external onlyOwner {
        if (!hasAccess[doctor]) revert NoAccess(doctor);
        hasAccess[doctor] = false;
        wasRevoked[doctor] = true;
        emit AccessRevoked(doctor);
    }

    /// @notice Записати діагноз (лише лікар із доступом)
    function addDiagnosis(string calldata text) external onlyDoctor {
        if (bytes(text).length == 0) revert EmptyDiagnosis();
        diagnoses.push(Diagnosis(msg.sender, text, block.timestamp));
        emit DiagnosisAdded(msg.sender, diagnoses.length - 1);
    }

    /// @notice Кількість записаних діагнозів
    function getDiagnosesCount() external view returns (uint256) {
        return diagnoses.length;
    }

    /// @notice Отримати діагноз за номером
    function getDiagnosis(uint256 id) external view returns (address, string memory, uint256) {
        Diagnosis storage d = diagnoses[id];
        return (d.doctor, d.text, d.timestamp);
    }
}
