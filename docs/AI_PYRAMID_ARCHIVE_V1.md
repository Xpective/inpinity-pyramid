# Local Pyramid Research Archive V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Baseline 539436a: operator reported 884 AI and 45 Explorer tests PASS, live
height 4443, four research questions and matching control report digest.
New archive is separate from lessons, links and numeric index:
~/.inpinity-ai/pyramid-research/archive.sqlite. Reuses private SQLite
file helpers. Explicit prepare computes the full fixed 9999-trial report
internally; no arbitrary report import. Identical report insertion is
idempotent. Status/show read only; no rerunning simulations.
At most eight reports and four decisions per report, 512 KiB per record.
Commitments detect inconsistent records but are not signatures or protection
against a malicious local writer able to recompute hashes.

CLI from chain/ai-engine:
  python -B ai_core.py pyramid-archive prepare
  python -B ai_core.py pyramid-archive status
  python -B ai_core.py pyramid-archive show --report-id FULL_HASH
  python -B ai_core.py pyramid-archive review --report-id FULL_HASH --question-id FULL_HASH --decision confirmed_observation --note 'own review' --confirm

Review choices: confirmed_observation, needs_revision, rejected. Local
operator confirmation, no identity authentication or independent validation.
Immutable first decision, identical retry allowed; no edit/revision workflow
yet. Review is a recorded human assessment, not knowledge admission.
Plaintext local notes; avoid sensitive information. No autonomous action,
network, signing, reward, ledger or chain change. No browser endpoint yet.
Five tests added; expected 889 AI tests. Next: read-only Explorer archive
view and explicit human review interface, keeping language memory separate.
