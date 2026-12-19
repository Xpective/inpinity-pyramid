# M02 / P numeric exploration on S09 groups

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

From chain/ai-engine run python -B alignment_numbers_lab.py twice. The CLI
checks the pinned 4952e392 batch and all seven local report commitments and
group ordering under ~/.inpinity-ai/sense-alignments. It reads no SQLite data.
A different snapshot needs separate review. Output goes to alignment-numbers.
Existing files are compared by persist. No genesis, consensus or learning changes.

The numeric calculation uses only proposed spellings, including groups with
partial lexical support. It does not depend on the number of shared labels.
German and English use A=1 to Z=26. Hebrew and Greek use the existing HE/GR
additive tables and normalization. Compare only within the stated conventions.
Both sums and decimal concatenations of letter values are searched. The latter
are ambiguous encodings. Each query counts overlapping start positions within
one row, forward or backward, in pi, phi or hybrid (either digit at each slot,
one count per matching window). First 30 rows, 900 slots including the integer
digits. Samples keep at most three matches and their one-based slot numbers.

All 7 x 4 x 2 x 2 x 3 = 336 queries, including duplicates, form one family.
The control shuffles whole pi/phi pairs over the same slots 9,999 times using
Python random.Random(1), reusing each shuffle across queries. The one-sided
Monte Carlo estimate is (1 + controls_at_least_observed) / 10000.
Bonferroni adjusted numerator is min(10000, 336 * (1 + controls_at_least_observed)).
Compare against 0.05 after dividing by adjusted_denominator. The null assumes
exchangeable digit pairs. Results are exploratory and apply only to these
windows and encodings. No linguistic, historical or theological conclusions
follow. This does not correct for choices outside this experiment.

Reference computation on repository groups and genesis with the supplied batch
ID yielded 152 queries with hits, zero passing the adjusted threshold. All 336
counts checked against knowledge_search.search. Report commitment
4e66899c1dc23f4d76137e76bc2efdacac1aa4e721b6fc8f8bb5f575482fcd3f.
Local end-to-end verification of the private report files remains pending.
