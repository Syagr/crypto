// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "forge-std/Test.sol";
import "../src/ArtRegistry.sol";

contract ArtRegistryTest is Test {
    ArtRegistry registry;
    address gallery = address(0xA11);
    address collector = address(0xB22);
    address stranger = address(0xC33);

    event ArtworkRegistered(uint256 indexed id, string registryNumber, string title, address indexed owner);
    event OwnershipTransferred(uint256 indexed id, address indexed previousOwner, address indexed newOwner);

    function setUp() public {
        registry = new ArtRegistry();
    }

    function _register() internal returns (uint256) {
        vm.prank(gallery);
        return registry.registerArtwork("ART-2026-001", "Sunflowers", "V. van Gogh");
    }

    function test_RegisterArtwork() public {
        vm.expectEmit(true, true, false, true);
        emit ArtworkRegistered(1, "ART-2026-001", "Sunflowers", gallery);
        uint256 id = _register();

        assertEq(id, 1);
        assertEq(registry.artworksCount(), 1);
        assertTrue(registry.registryNumberExists("ART-2026-001"));
        ArtRegistry.Artwork memory a = registry.getArtwork(1);
        assertEq(a.registryNumber, "ART-2026-001");
        assertEq(a.title, "Sunflowers");
        assertEq(a.artist, "V. van Gogh");
        assertEq(a.owner, gallery);
        assertEq(uint256(a.status), uint256(ArtRegistry.ArtStatus.Active));
    }

    function test_RevertWhen_DuplicateRegistryNumber() public {
        _register();
        vm.prank(collector);
        vm.expectRevert("Artwork with this number already exists");
        registry.registerArtwork("ART-2026-001", "Copy", "Unknown");
    }

    function test_RevertWhen_EmptyFields() public {
        vm.expectRevert("Registry number cannot be empty");
        registry.registerArtwork("", "Title", "Artist");
        vm.expectRevert("Title cannot be empty");
        registry.registerArtwork("NFT-2026-002", "", "Artist");
    }

    function test_UpdateStatusLifecycle() public {
        _register();
        vm.startPrank(gallery);
        registry.updateArtworkStatus(1, ArtRegistry.ArtStatus.InMaintenance); // експертиза / реставрація
        assertEq(uint256(registry.getArtwork(1).status), 1);
        registry.updateArtworkStatus(1, ArtRegistry.ArtStatus.Decommissioned); // вибув з обліку
        assertEq(uint256(registry.getArtwork(1).status), 2);
        vm.expectRevert("Artwork is decommissioned");
        registry.updateArtworkStatus(1, ArtRegistry.ArtStatus.Active);
        vm.stopPrank();
    }

    function test_RevertWhen_NonOwnerUpdatesStatus() public {
        _register();
        vm.prank(stranger);
        vm.expectRevert("Only owner can perform this action");
        registry.updateArtworkStatus(1, ArtRegistry.ArtStatus.InMaintenance);
    }

    function test_RevertWhen_SameStatus() public {
        _register();
        vm.prank(gallery);
        vm.expectRevert("Status is already set to this value");
        registry.updateArtworkStatus(1, ArtRegistry.ArtStatus.Active);
    }

    function test_TransferOwnership() public {
        _register();
        vm.expectEmit(true, true, true, true);
        emit OwnershipTransferred(1, gallery, collector);
        vm.prank(gallery);
        registry.transferOwnership(1, collector);
        assertEq(registry.getArtwork(1).owner, collector);

        // старий власник більше не може змінювати статус
        vm.prank(gallery);
        vm.expectRevert("Only owner can perform this action");
        registry.updateArtworkStatus(1, ArtRegistry.ArtStatus.InMaintenance);
    }

    function test_RevertWhen_TransferDuringExpertise() public {
        _register();
        vm.startPrank(gallery);
        registry.updateArtworkStatus(1, ArtRegistry.ArtStatus.InMaintenance);
        vm.expectRevert("Only active artwork can be transferred");
        registry.transferOwnership(1, collector);
        vm.stopPrank();
    }

    function test_RevertWhen_ArtworkDoesNotExist() public {
        vm.expectRevert("Artwork does not exist");
        registry.getArtwork(42);
    }

    /// artworksCount лежить у слоті 0 сховища EVM
    function test_StorageSlotZero() public {
        _register();
        vm.prank(collector);
        registry.registerArtwork("NFT-2026-002", "Digital Dream", "Anon");
        bytes32 raw = vm.load(address(registry), bytes32(uint256(0)));
        assertEq(uint256(raw), 2);
    }

    function testFuzz_RegisterUniqueNumbers(uint8 n) public {
        n = uint8(bound(n, 1, 30));
        for (uint256 i = 1; i <= n; i++) {
            registry.registerArtwork(string.concat("ART-2026-", vm.toString(i)), "T", "A");
        }
        assertEq(registry.artworksCount(), n);
    }
}
