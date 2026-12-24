import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
const cli = fileURLToPath(new URL('../../scripts/contract_bundle_sdk.py', import.meta.url));
function call(args) {
  const result = spawnSync(process.env.INPINITY_PYTHON || 'python3', [cli, ...args], {encoding:'utf8', timeout:30000, maxBuffer:16*1024*1024, shell:false});
  if (result.error) throw result.error;
  if (result.status !== 0) throw new Error(result.stderr || 'Bundle review rejected');
  return JSON.parse(result.stdout);
}
export const init = (template, output) => call(['init',template,output]);
export const review = bundle => call(['review',bundle]);
export const simulate = (bundle, failures) => call(['simulate',bundle,...(failures?['--failures',failures]:[])]);
export const compare = (before,after) => call(['compare',before,after]);
