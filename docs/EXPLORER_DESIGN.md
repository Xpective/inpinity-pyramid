# INPinity Pyramid Explorer — Visual Design and Data Contract

> [Stand 20.12.2026 · Betrieb](PROJECT_STATUS_2026-12-20.md#betrieb)

## Purpose

The Explorer is an off-chain, read-only visualization of the deterministic Pi/Phi pyramid geometry and the committed genesis digit artifacts. It is not a wallet, transaction signer, validator, indexer, or source of consensus truth.

Run locally from the repository root:

    python3 -m http.server 8000

Then visit http://localhost:8000/explorer/. Static hosting must preserve the relative artifacts/genesis/ paths.

## Canonical digit mapping

- Row 1 uses integer digits: Pi = 3, Phi = 1.
- For row n >= 2 and one-based position p, the zero-based decimal index is (n - 1)^2 + p - 2.
- Row 2 Pi is [1, 4, 1]; row 2 Phi is [6, 1, 8].
- Pi row 2 is symmetric around the middle position. Phi row 2 is not.
- Mirror position is 2n - p. A mirror is a relation between two coordinates, not a second stored slot.
- Global slot index is zero-based: (n - 1)^2 + p - 1.

The sequence is never reversed or rearranged to make a visual symmetry. Symmetry is calculated by comparing the source digit at a position with the source digit at its mirror position.

## Seven visualization improvements

1. **Separate Pi and Phi channels.** Each cell presents Pi and Phi as distinct, consistently coloured values. Users can inspect both layers or isolate either constant. This prevents a combined display from obscuring which sequence a digit belongs to.
2. **Explicit symmetry overlay.** The centre axis is marked independently from mirror relationships. Mirror comparisons use source digits at p and 2n-p; no data is reordered and no duplicate state is implied.
3. **Coordinate inspector.** Selecting a cell exposes row, position, global index, decimal index, mirror coordinate, axis status, Pi/Phi digits, mirror matches, and cross-constant equality.
4. **Genesis integrity status.** The Explorer loads the manifest and compressed digit artifacts, checks their lengths and SHA-256 hashes in the browser, and labels full data as verified only when both hashes can be checked successfully.
5. **Honest progressive depth and row paging.** The grid renders at most 20 rows at once to avoid creating hundreds of thousands of DOM nodes. A separate start-row control pages through every complete row supported by the loaded digit data. If gzip decompression or full artifacts are unavailable, the UI falls back to the manifest first-ten-digit preview and clearly labels it as limited and unverified.
6. **Responsive and accessible interaction.** Cells are keyboard-focusable buttons with coordinate-based accessible names. The grid scrolls horizontally on narrow screens, controls are native form elements, and reduced-motion preferences are respected.
7. **Portable slot evidence.** The selected coordinate can be copied as JSON, including its indices and mirror facts. This is an off-chain inspection/export aid, not a Merkle proof, signed statement, or on-chain state proof.

## Seven implementation guardrails

- Never invent digits beyond the committed genesis artifacts.
- Never label local/off-chain data as live blockchain state.
- Never infer rarity, price, reward, validator power, or financial value from a mirror match.
- Never let the Explorer assign or reserve a consensus slot.
- Never treat the mirror coordinate as another physical state entry.
- Keep the data manifest hashes visible and independently reproducible.
- Future RPC integration must be read-only initially and identify chain ID, height, app version, and proof status separately from genesis-artifact verification.

## Current limitations

- The committed dataset contains 1,000,000 decimal digits for each constant and supports 1,000 complete pyramid rows (1,000,000 slots). The Explorer pages through those rows in windows of up to 20 rows.
- The Explorer currently visualizes geometry and genesis data only. It does not connect to a Cosmos SDK node.
- No on-chain x/pyramid keeper, slot allocation, rarity score, Merkle proof service, or live RPC status is claimed.
- The row-2 reference vectors are Pi = 1,4,1 and Phi = 6,1,8, exactly as recorded in artifacts/genesis/manifest.json.
