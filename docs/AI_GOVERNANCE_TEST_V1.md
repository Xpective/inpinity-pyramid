# Governance execution of the first AI receipt

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Run `GOMAXPROCS=2 bash scripts/test_ai_knowledge_tx.sh --app` from the
repository root. The tagged TestKnowledgeGovernance uses the existing
temporary application overlay, an in-memory database and test receipt 1.
No default module configuration or node data is modified.

One synthetic bonded validator is placed in the staking power index.
The fixture funds its test account from the mint module with the current
minimum deposit. Each case runs in a separate discarded SDK cache.
The outer MsgSubmitProposal and MsgVote go through the application message
router. The governance keeper checks the inner message signer. Advancing
the test clock past the stored voting deadline lets the governance end
blocker tally and execute the proposal.

| Case | Expected outcome |
| --- | --- |
| pass | Full yes vote, receipt stored at execution height 11 |
| reject | Full no vote, no receipt |
| rollback | Two identical registrations, second fails, first rolled back |
| wrong_authority | Inner message names voter as authority, submission rejected |

The test checks the deposit debit and refund for the three voting cases
and verifies that the early end block leaves the AI registry empty.
The failure case must report the duplicate record error.
The base test state must still have no registered receipt after all cases.

This covers message dispatch and governance execution with synthetic voting
power. It bypasses outer signature and fee processing. It does not test
validator creation, multiple validators, live staking economics or a real
network. Activation and store migration remain separate decisions.
