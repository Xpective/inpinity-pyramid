# Explorer AI Studio V1

> [Stand 20.12.2026 · Bildwerkstatt](PROJECT_STATUS_2026-12-20.md#bildwerkstatt)

Extends the accepted local Explorer bridge at 68ace1a with a dedicated AI page. Run the existing server using the local AI virtual environment; visit `/explorer/ai.html`. It does not need a running chain. No production AI module wiring, new model, registration, training or consensus changes.

The adapter executes only `memory`, `audit` and structured `ask --task sense --dictionary` from the existing `ai_core.py` with the current Python interpreter and fixed local data home. Existing learning ledger required; no synthetic fallback. Inputs are bounded, no shell, single concurrent AI call, timeout 40s. Results may contain private local information and must not be published. GET AI routes require a custom header; POST is only a read-only query with exact local Host/Origin and JSON body. Existing static/RPC allowlists remain. No CORS. This is local single-user software, not authentication against other processes on the same host. Do not expose via tunnels or public hosting.

The UI distinguishes abstention, learned answer and dictionary candidates. Memory and audit are separate reads; inconsistent heads are rejected. No writes from the browser. Confirmed learning remains in the explicit terminal dialogue. Test with `python -B -m unittest discover -s chain/explorer -v`. Mock CLI tests are not live AI acceptance. Local acceptance: compare memory versions and ledger heads before and after a word query; check real candidate output; verify existing live chain and blocked routes still work.
