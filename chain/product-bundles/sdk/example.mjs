// Edit the bundle path or the JSON itself; never submits a transaction.
import { review, simulate } from './index.mjs';
import { fileURLToPath } from 'node:url';
const bundle = process.argv[2] || fileURLToPath(new URL('../examples/game-crafting.json', import.meta.url));
const result = review(bundle);
console.log(JSON.stringify({product:result.body.product, review:result.report_sha256, simulation:simulate(bundle)},null,2));
