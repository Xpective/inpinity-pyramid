# AI Learning & Teaching Rewards — PoLT working draft V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Date: 2026-12-19. Status: project-owner suggestion recorded; specific parameters
and implementation NOT approved. PoLT is an application-level contribution
workflow, not a consensus proof, mint rule, or new AIC ID.

## Goal and existing catalog

The Genesis AI should identify knowledge gaps, ask humans meaningful questions,
reward reviewed contributions from an approved vault, and teach people with
source-aware explanations and exercises. Learning and teaching are distinct
from citizenship, governance and validator eligibility.

Reuse AIC-038 Curiosity Engine, AIC-039 Memory Pyramid, AIC-046 Hypothesis
Market, AIC-047 Skill Tree, AIC-050 AI University, AIC-051 Knowledge Bounties,
AIC-028/029 public service and work, AIC-002/007/011/012 approved grant,
validator-reward split and treasury policies. See AI_CITIZEN_ECONOMY.md,
AI_CITIZEN_MASTERPLAN.md, ECONOMICS_DRAFT.md and OPEN_DECISIONS.md.
DEC-008, DEC-025, DEC-026 and DEC-027 remain open. No existing decision is closed.

## Local V1 candidate — simulation only

Use a separate local test ledger, labelled SIMULATED INPI throughout the UI.
Suggested fixture: initial vault 100 simulated INPI, reward 1 simulated INPI
per accepted contribution, maximum 10 simulated INPI per day as an example
policy. These are configurable test proposals, not native denomination,
mainnet balances, or monetary claims. Integer units only; no external
wallet, signer, network broadcast, or mint. No conversion to real tokens.

1. Existing curiosity/practice modules propose bounded questions from actual
   learning gaps. Human operator approves the question, rubric and fixed reward.
2. Reserve the advertised reward from the available test vault before publishing.
   A question ID binds the rubric, policy version, expiration and budget.
3. Human submits an answer voluntarily and may provide a source or a correction.
   Submission alone does not write to the real learning ledger or pay.
4. Distinct authorized review approves/rejects or requests clarification.
   AI suggestions are advisory. A well-supported correction or counterexample
   is eligible under the rubric; agreement with the AI is not required.
5. The existing learning core is reused for explicit human-confirmed admission.
   Separate review of data rights, sources and conflicts is required; payment
   must not imply independent truth or competence. Test admission first on a
   synthetic ledger; do not extend real browser write privileges in this draft.
6. Settle the simulation once per approved question/contribution and record
   review, budget and settlement receipts. Reject replay, duplicate claims,
   self-payment, invalid state transitions and budget exhaustion.
   Expiration/cancellation releases unused reserves. Failed review pays nothing
   unless an independently approved participation stipend is specified.
   On-chain eventual settlement must be atomic; local cross-store failure
   recovery must be explicit, not falsely claimed atomic.
7. Teaching mode uses existing reviewed knowledge, examples, source references,
   and uncertainty. It asks questions, explains alternatives, offers voluntary
   quizzes and learns from explicitly reviewed corrections. Independent held-out
   evaluation remains separate from reward claims and teaching quality.

## Mainnet funding — separate approval

The current chain does not implement the proposed 100 INPI/block emission.
The draft split is 45% validators, 20% community, 10% chain creator,
15% token creator, 10% burn. Genesis AI has no automatic block reward or
privileged validator position. If a qualified, authorized operator later
runs a validator associated with the AI, an approved portion of existing
validator earnings may fund the policy-controlled AI treasury (AIC-007).
Alternatives: approved one-time grant or recurring community grant from
existing budget, voluntary donations, and independently reviewed services.
No additional emission or double counting. Example only: 1 INPI per block
allocated from an existing approved pool would fund at most one 1 INPI
contribution per block before costs, but is NOT an adopted allocation.
No autonomous financial control, new mint rights, self-remuneration,
or consensus-signer access. No guarantee of income.
Any actual spending requires DEC-008/026, native denomination, cap and
accounting review, authority and all spending-path checks. DEC-025 remains
a separate validator qualification gate with aggregate AI consensus power
strictly below one third and safety reserve. The 37/63 project-control
principle is not a token allocation or validator threshold.

## Proposed implementation order and gates

1. Read-only browser question queue and teaching previews based on existing
   AI modules. No automatic execution or local lesson mutations.
2. Synthetic reward ledger + review state machine; available/reserved/spent
   accounting and deterministic IDs, no production data.
3. Integrate explicit reviewed learning/teaching UI in local sandbox; compare
   pre/post ledger heads and distinguish admitted knowledge from reward approval.
4. Isolated testnet funding/escrow after approved economic and security specs;
   native coin settlement, signed human approvals, audit, privacy and recovery.
5. Mainnet activation only after independent review and explicit approvals.

Required tests: exact conservation, reservation/release, insufficient funds,
limit and expiration, wrong reviewer/recipient, duplicate or concurrent claims,
restart/replay, review correction, rejection, conflicts/poisoning, Sybil and
collusion scenarios, no self-payment, no mint or signer access, no private
answers/wallet mappings in public receipts, no payout for an AI self-score,
no impact on genesis/consensus. Review human consent, privacy and source
licences; do not require sensitive information as a condition of reward.
Public hashes are not anonymity guarantees.

## Current acceptance evidence

At c9777a2 the owner reported 13/13 Explorer tests and the local full system
check PASS, production-candidate chain with 1,000,000 slots, and a successful
read-only AI query without memory changes. This proves local integration,
not an active economic system, independent competence, or mainnet readiness.
No private lesson data, personal ledger heads or database contents recorded.
