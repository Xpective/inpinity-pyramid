export type Template = 'game-crafting' | 'nft-marketplace' | 'staking' | 'dex-quote' | 'dao-governance';
export interface OfflineReview {body: {bundle_pin: string; product: string; manifest_pin: string; profiles_pin: string; signing_authorized: false; execution_authorized: false; deployment_authorized: false}; report_sha256: string}
export function init(template: Template, output: string): {created:string; mode:'offline-draft'};
export function review(bundle: string): OfflineReview;
export function simulate(bundle: string, failures?: string): {bundle_review_pin:string; vm_executed:false; execution_authorized:false; simulation:unknown};
export function compare(before: string, after: string): unknown;
