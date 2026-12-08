// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;
import {IntegrityRegistry} from "../src/IntegrityRegistry.sol";
contract IntegrityRegistryTest {
    function testRecordAndVerify() public {
        IntegrityRegistry r = new IntegrityRegistry();
        bytes32 c = keccak256(abi.encode("sentry-lab-test", bytes32(uint256(123))));
        require(!r.exists(c)); r.record(c); require(r.exists(c));
        (bool duplicate,) = address(r).call(abi.encodeCall(r.record,(c))); require(!duplicate);
        (bool zero,) = address(r).call(abi.encodeCall(r.record,(bytes32(0)))); require(!zero);
    }
}
