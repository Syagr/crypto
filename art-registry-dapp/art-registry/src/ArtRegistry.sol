// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

/// @title ArtRegistry - децентралізований реєстр прав власності на твори мистецтва
/// @notice Варіант 8: картини, скульптури, колекційні предмети (ART-2026-001, NFT-2026-002)
contract ArtRegistry {
    /// Active         - походження підтверджене, власника зареєстровано
    /// InMaintenance  - експертиза, реставрація або перевірка права власності
    /// Decommissioned - об'єкт вибув з обліку, право власності анульовано (остаточно)
    enum ArtStatus {
        Active,
        InMaintenance,
        Decommissioned
    }

    struct Artwork {
        uint256 id;
        string registryNumber;   // ідентифікаційний номер: ART-2026-001, NFT-2026-002
        string title;            // назва твору
        string artist;           // автор
        address owner;           // власник (той, хто зареєстрував або отримав право)
        ArtStatus status;
        uint256 updatedAt;
    }

    // Слот 0 сховища EVM: загальна кількість зареєстрованих творів
    uint256 public artworksCount;
    // Слот 1: id => твір (дані у слотах keccak256(id . 1))
    mapping(uint256 => Artwork) private artworks;
    // Слот 2: унікальність реєстраційного номера
    mapping(string => bool) public registryNumberExists;

    event ArtworkRegistered(uint256 indexed id, string registryNumber, string title, address indexed owner);
    event ArtworkStatusUpdated(uint256 indexed id, ArtStatus oldStatus, ArtStatus newStatus, address indexed updatedBy);
    event OwnershipTransferred(uint256 indexed id, address indexed previousOwner, address indexed newOwner);

    modifier exists(uint256 _id) {
        require(_id > 0 && _id <= artworksCount, "Artwork does not exist");
        _;
    }

    modifier onlyOwnerOf(uint256 _id) {
        require(artworks[_id].owner == msg.sender, "Only owner can perform this action");
        _;
    }

    /// Реєстрація нового твору; власником стає msg.sender, статус - Active
    function registerArtwork(
        string calldata _registryNumber,
        string calldata _title,
        string calldata _artist
    ) external returns (uint256) {
        require(bytes(_registryNumber).length > 0, "Registry number cannot be empty");
        require(bytes(_title).length > 0, "Title cannot be empty");
        require(!registryNumberExists[_registryNumber], "Artwork with this number already exists");

        artworksCount++;
        uint256 newId = artworksCount;
        artworks[newId] = Artwork({
            id: newId,
            registryNumber: _registryNumber,
            title: _title,
            artist: _artist,
            owner: msg.sender,
            status: ArtStatus.Active,
            updatedAt: block.timestamp
        });
        registryNumberExists[_registryNumber] = true;

        emit ArtworkRegistered(newId, _registryNumber, _title, msg.sender);
        return newId;
    }

    /// Зміна статусу (лише власник). Decommissioned - остаточний стан.
    function updateArtworkStatus(uint256 _id, ArtStatus _newStatus)
        external
        exists(_id)
        onlyOwnerOf(_id)
    {
        Artwork storage art = artworks[_id];
        require(art.status != ArtStatus.Decommissioned, "Artwork is decommissioned");
        require(art.status != _newStatus, "Status is already set to this value");

        ArtStatus oldStatus = art.status;
        art.status = _newStatus;
        art.updatedAt = block.timestamp;
        emit ArtworkStatusUpdated(_id, oldStatus, _newStatus, msg.sender);
    }

    /// Передача права власності (лише чинний власник і лише для Active)
    function transferOwnership(uint256 _id, address _newOwner)
        external
        exists(_id)
        onlyOwnerOf(_id)
    {
        require(_newOwner != address(0), "New owner is zero address");
        Artwork storage art = artworks[_id];
        require(art.status == ArtStatus.Active, "Only active artwork can be transferred");
        require(_newOwner != art.owner, "Already the owner");

        address previous = art.owner;
        art.owner = _newOwner;
        art.updatedAt = block.timestamp;
        emit OwnershipTransferred(_id, previous, _newOwner);
    }

    /// Читання інформації про твір (view - через eth_call, без газу)
    function getArtwork(uint256 _id) external view exists(_id) returns (Artwork memory) {
        return artworks[_id];
    }
}
