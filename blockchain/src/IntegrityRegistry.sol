// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;
/// @notice Educational commitment registry. Never submit passwords, user IDs, raw vault hashes or private keys.
/// @dev Use a fresh high-entropy nonce and domain-separated commitment off-chain. Public transaction metadata is visible.
contract IntegrityRegistry {
    mapping(bytes32 => bool) private registered;
    event CommitmentRecorded(bytes32 indexed commitment);
    error InvalidCommitment();
    error AlreadyRegistered();
    function record(bytes32 commitment) external {
        if (commitment == bytes32(0)) revert InvalidCommitment();
        if (registered[commitment]) revert AlreadyRegistered();
        registered[commitment] = true;
        emit CommitmentRecorded(commitment);
    }
    function exists(bytes32 commitment) external view returns (bool) {return registered[commitment];}
}
