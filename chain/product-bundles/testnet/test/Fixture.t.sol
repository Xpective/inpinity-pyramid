// SPDX-License-Identifier: MIT
pragma solidity 0.8.28;
import {FixtureResource, FixtureForge} from "../src/Fixture.sol";
contract FixtureTest {
    function testCraftAndRevert() public {
        FixtureResource resource = new FixtureResource();
        FixtureForge forge = new FixtureForge(resource);
        resource.setForge(address(forge));
        resource.seed(address(this),100);
        require(forge.craft(40)==1);
        require(resource.units(address(this))==60 && forge.owner(1)==address(this));
        (bool success,) = address(forge).call(abi.encodeCall(forge.craft,(61)));
        require(!success && resource.units(address(this))==60 && forge.nextId()==1);
        (success,) = address(resource).call(abi.encodeCall(resource.consume,(address(this),1)));
        require(!success && resource.units(address(this))==60);
    }
}
