// Usage:
//   RPC_URL=https://<l2-rpc> PRIVATE_KEY=0x.. [CHAIN_ID=..] \
//   ADMIN=0x.. MINTER=0x.. ADMIN_DELAY=86400 INITIAL_URI=https://.. \
//   npx hardhat run scripts/deploy.ts --network l2
// The `l2` network is defined in hardhat.config.ts from RPC_URL / CHAIN_ID / PRIVATE_KEY.
import { ethers, network } from "hardhat";

async function main() {
  const signers = await ethers.getSigners();
  if (signers.length === 0) throw new Error("No deployer account: set PRIVATE_KEY");
  const [deployer] = signers;
  const chain = await ethers.provider.getNetwork();
  console.log(`Network: ${network.name} (chainId ${chain.chainId}), deployer ${deployer.address}`);

  const admin = process.env.ADMIN || deployer.address;
  const minter = process.env.MINTER || deployer.address;
  const delay = Number(process.env.ADMIN_DELAY || 86400);
  const initialURI = process.env.INITIAL_URI || "";

  const entitiesFactory = await ethers.getContractFactory("ClueEntities");
  const entities = await entitiesFactory.deploy(admin, delay);
  await entities.waitForDeployment();
  const entitiesAddress = await entities.getAddress();

  const codeFactory = await ethers.getContractFactory("ClueCode");
  const code = await codeFactory.deploy(entitiesAddress, admin, delay, minter, initialURI);
  await code.waitForDeployment();
  const codeAddress = await code.getAddress();

  console.log("ClueCode:", codeAddress);
  console.log("ClueEntities:", entitiesAddress);
  console.log({
    chainId: Number(chain.chainId),
    rpc: process.env.RPC_URL ?? "(hardhat in-process)",
    admin,
    minter,
    adminDelay: delay,
    initialURI: initialURI || "(none)",
    clueCode: codeAddress,
    clueEntities: entitiesAddress,
  }); // record in the deployment manifest
}

main().catch((e) => {
  console.error(e);
  process.exitCode = 1;
});
