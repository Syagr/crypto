// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

/// @title BatchCommitment – зберігає спільні криптографічні докази (корені Меркла) партій,
///        сформованих off-chain сервісом.
contract BatchCommitment {
    struct BatchHeader {
        bytes32 merkleRoot;
        uint64 recordCount;
        uint128 totalAmount;
        uint64 committedAt;
    }

    address public immutable operator;
    uint256 public lastBatchId;
    mapping(uint256 => BatchHeader) public batches;

    event BatchCommitted(uint256 indexed batchId, bytes32 indexed merkleRoot, uint64 recordCount, uint128 totalAmount);

    error NotOperator();
    error UnexpectedBatchId(uint256 expected, uint256 actual);
    error EmptyRoot();
    error UnknownBatch(uint256 batchId);

    constructor() {
        operator = msg.sender;
    }

    /// @notice Записує корінь Меркла чергової партії.
    function commitBatch(uint256 batchId, bytes32 merkleRoot, uint64 recordCount, uint128 totalAmount) external {
        if (msg.sender != operator) revert NotOperator();
        if (batchId != lastBatchId + 1) revert UnexpectedBatchId(lastBatchId + 1, batchId);
        if (merkleRoot == bytes32(0)) revert EmptyRoot();
        // forge-lint: disable-next-line(unsafe-typecast)
        batches[batchId] = BatchHeader(merkleRoot, recordCount, totalAmount, uint64(block.timestamp));
        lastBatchId = batchId;
        emit BatchCommitted(batchId, merkleRoot, recordCount, totalAmount);
    }

    /// @notice Перевіряє, що запис входить до партії batchId.
    function verifyRecord(
        uint256 batchId,
        address from,
        address to,
        uint256 amount,
        uint256 nonce,
        bytes32[] calldata proof
    ) external view returns (bool) {
        bytes32 root = batches[batchId].merkleRoot;
        if (root == bytes32(0)) revert UnknownBatch(batchId);
        bytes32 leaf = keccak256(bytes.concat(keccak256(abi.encode(from, to, amount, nonce))));
        return processProof(leaf, proof) == root;
    }

    /// @notice Обчислює корінь за листком і доказом (упорядковане хешування пар).
    function processProof(bytes32 leaf, bytes32[] calldata proof) public pure returns (bytes32 computed) {
        computed = leaf;
        for (uint256 i = 0; i < proof.length; i++) {
            bytes32 p = proof[i];
            computed = computed < p ? keccak256(abi.encodePacked(computed, p)) : keccak256(abi.encodePacked(p, computed));
        }
    }
}
