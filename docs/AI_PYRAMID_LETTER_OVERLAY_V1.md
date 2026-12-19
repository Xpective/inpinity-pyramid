# Letter overlay for exact research paths V1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Baseline 31c2288: operator reported 902 AI and 50 Explorer tests passed.
Actual Halo example: 811215, slots 75,92,111,132,155,180. H=8, A=1,
L=12 spans 111/132, O=15 spans 155/180. User requested letters in or
above the blocks.

Shared frontend derives letter groups from existing backend encoding
(normalized Greek/Hebrew letters or ordinal spelling). Annotate only
when concatenated values equal the exact target; never assign letters
from additive sum alone. Label each participating digit with its letter,
value, and ordinal within that letter. Alternate colors by letter group;
labels and digit reading order also distinguish adjacent groups without
relying on color. Multiple word interpretations selectable in path view.
Lab, numeric lookup, full scan and indexed discovery pass exact word
candidates. Main pyramid receives optional bounded letter groups in
existing path URL, checks their concatenation and separately validates
digits against Genesis; URL labels are not authenticated linguistic
proof. Old numeric links still work. No changes to Python, chain, archive
or knowledge. Node regression covers HALO, Greek, sum rejection,
multiple interpretations, malformed annotation and plain legacy links.
Mac/browser acceptance pending.
