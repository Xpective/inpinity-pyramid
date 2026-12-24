import { review, simulate, type OfflineReview } from './index.mjs';
export function inspectProduct(path: string) {
  const result: OfflineReview = review(path);
  return { product: result.body.product, review: result.report_sha256, simulation: simulate(path) };
}
