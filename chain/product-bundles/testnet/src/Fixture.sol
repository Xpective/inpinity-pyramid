// SPDX-License-Identifier: MIT
pragma solidity 0.8.28;

// Disposable test contracts only; not ERC standards or production assets.
contract FixtureResource {
    address public immutable operator;
    mapping(address => uint256) public units;
    address public forge;
    constructor() { operator = msg.sender; }
    function setForge(address target) external {
        require(msg.sender == operator && forge == address(0) && target.code.length > 0);
        forge = target;
    }
    function seed(address account, uint256 amount) external {
        require(msg.sender == operator);
        units[account] += amount;
    }
    function consume(address account, uint256 amount) external {
        require(msg.sender == forge && amount > 0);
        units[account] -= amount;
    }
}
contract FixtureForge {
    FixtureResource public immutable resource;
    uint256 public nextId;
    mapping(uint256 => address) public owner;
    event Crafted(address indexed account, uint256 indexed itemId, uint256 amount);
    constructor(FixtureResource r) { resource = r; }
    function craft(uint256 amount) external returns (uint256 itemId) {
        resource.consume(msg.sender,amount);
        itemId = ++nextId;
        owner[itemId] = msg.sender;
        emit Crafted(msg.sender,itemId,amount);
    }
}
