# PoLT Explorer Test Vault V1 — synthetic candidate

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Curiosity local acceptance at 1db4cea: owner reported 15/15 Explorer tests,
full system check PASS, 34 candidate review tasks, 10 selected (60 estimated
minutes), no execution, promotion or activation. No private references copied.

This increment implements step 2 of AI_LEARNING_TEACHING_REWARDS_V1.md as a
fresh in-memory deterministic fixture. Initial 100 simulated INPI, reward 1,
daily limit 10 (UTC day buckets using synthetic seconds), expiry max 7 days.
Reservation, submission, review/clarification, rejection, cancellation,
expiry and settlement. State changes are staged on copies; errors do not
commit. Task ID binds the policy, question, rubric, expiry and fixed reward.
Event replay reconstructs the same report; this is not authenticated history
or persistent storage. Duplicate answer normalization is only a fixture check,
not a real anti-Sybil system. Fixture actor strings are not authentication.
No learning admission, actual Curiosity bounty issuance, real balances,
persistent rewards, bank/chain writes or signer access. No autonomous action.
The real AI and private ledger are not opened by the fixture.

GET /api/v1/ai/vault-demo is fixed, loopback and custom-header protected;
POST and query parameters remain rejected. The UI displays only the fixed
synthetic settlement, and every run starts fresh; no live payout button.

Local: python3 -B chain/explorer/reward_sim.py
Tests: python3 -B -m unittest discover -s chain/explorer -v (25 expected).
Restart Explorer only; open /explorer/ai.html#ai-vault and run simulation.
Expected final 99 available, 0 reserved, 1 paid, replay_verified true.
Next: contextual answer UI and explicit operator-reviewed sandbox ledger,
separate data-rights/admission checks and real persistent accounting.
DEC-008/025/026 remain open. No mainnet authority or economic activation.
