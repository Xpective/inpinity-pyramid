# Citizen-Lock und Validator-Eigenstake · 416–421

Stand 20.12.2026. Diese Studie verbindet Idee 140, die
[Claim-Spezifikation](SLOT_CLAIM_SPEC.md) und die
[Creator Registry](CREATOR_REGISTRY_MODEL_V1.md). Die drei zusätzlichen
Validator-Berechnungen beziehen sich auf Idee 136, den
[Poolentwurf 399](INPI_ECONOMY_ENGINE_V1.md) und die
[Staking-Planung](INPI_STAKING_MULTI_ASSET_AI_TREASURY_V1.md).
Die Testchain verwendet in chain/app/config.go standardmäßig stake.
Die ursprüngliche Studie berechnet nur Modellwerte. Der separate SDK-Test unten bucht stake in einer temporären App. Die laufende Chain bleibt unverändert.

### 416. Lückenlose Bindungszeit

Replay liest eine synthetische, vollständige Ereignisfolge eines Kontos
mit festem Anfangsbudget in ganzen INPI. Die 365 Tage beginnen beim ersten
Erreichen von 1.000 gebundenen Citizen-INPI. Aufstocken verlängert oder
verkürzt die Frist nicht. Unter 1.000 beginnt sie beim Wiedererreichen neu.
Gleiche Zeitstempel behalten ihre Eingabereihenfolge. Auch eine kurzzeitige
Unterschreitung innerhalb derselben Sekunde zählt als Unterbrechung.

### 417. Getrennte Belegung

Freie Mittel, Citizen-Bindung und Validator-Bindung ergeben zusammen das
Anfangsbudget. Eine Buchung kann nur aus verfügbaren Einheiten erfolgen.
Wer insgesamt 6.000 INPI hat, kann im Modell beispielsweise 1.000 für
Citizen und 5.000 für den Validator binden. Es gibt keine feste Obergrenze
von 1.000 für Validatoren und in dieser Studie kein Validator-Mindestgebot.
Eine Freigabe wird vereinfacht sofort verfügbar. Reales Unbonding, Slashing,
Verwahrung, Einheitenumrechnung und die Berechtigung zur Freigabe sind offen.
Das Modell schützt innerhalb einer Historie. Unabhängig erfundene Budgets
oder unvollständige Historien kann nur eine autoritative Quelle ausschließen.

### 418. Berechtigung bei Projektanträgen

OpenWithLocks prüft zum Antragszeitpunkt Kontozuordnung und Bindungsverlauf.
Ein mitgeliefertes Berechtigungsflag genügt nicht. Die bestehenden Prüfungen
für Claim, 30-Tage-Frist und ein reserviertes Projekt je Wallet bleiben aktiv.
Der Claim selbst bleibt eine vorausgesetzte Beobachtung. Die neue Funktion
gilt im isolierten Modell und ersetzt keine Signatur- oder Keeper-Prüfung.

### 419. Anteil an einem festen Validator-Pool

Vorschlag für eine Abrechnungsperiode mit vollständig qualifizierten
Teilnehmern. E ist Eigenstake, D die Delegation an diesen Validator,
A der Stake aller anderen Validatoren einschließlich deren Delegationen.
Bei Pool P erhält die Gruppe rechnerisch P × (E+D) / (E+D+A).
Für den Eigenanteil entfallen P × E / (E+D+A). Alle Brüche bleiben exakt.

| Eigenstake | Andere | Delegiert | Pool | Eigenanteil in INPI |
|---:|---:|---:|---:|---:|
| 1.000 | 99.000 | 0 | 450 | 4,50 |
| 5.000 | 99.000 | 0 | 450 | 21,63 |
| 10.000 | 99.000 | 0 | 450 | 41,28 |

Die Tabelle rundet nur zur Anzeige. 450 ist eine Beispielannahme.
Bei einem einzigen Validator ohne Delegationen bleibt sein Anteil am
festen Pool bei 100 Prozent, egal wie viel Eigenstake er hinzufügt.
Es gibt keine garantierte Rendite oder zusätzliche Emission.

### 420. Eigenanteil und Delegationsprovision

Der Betreiber erhält im Modell den Eigenanteil plus die Provision aus dem
delegierten Anteil. Bei E=1.000, D=2.000, A=6.000 und P=450 entfallen
50 auf eigenen Stake, 10 auf eine beispielhafte Provision von 10 Prozent
und 90 auf Delegierende. Die Quote des Eigenstakes in der Gruppe ist 1/3.
Betriebskosten, reale Gebühren, Verfügbarkeit und Strafen sind ausgeklammert.

### 421. Konzentration sichtbar machen

AtLeastThird markiert einen rechnerischen Gruppenanteil ab einem Drittel.
Die Anzeige dient der Beobachtung. Sie misst weder die tatsächliche
CometBFT-Stimmkraft noch zusammengehörige Betreiber oder AI-Kontrolle.
Für DEC-025 gelten weiterhin die separaten strengeren Grenzen.
Keine zusätzlichen Citizen-Stimmen, Projektplätze oder Sonderrechte
durch höheren Stake. Der PoC-Multiplikator aus Idee 148 bleibt offen.

| ID | Status | Prüfpfad | Grenze |
|---|---|---|---|
| 416 | [x] Bindungszeit modelliert | chain/x/citizen/lock/lock_test.go | Vollständige Testhistorie |
| 417 | [x] Belegung getrennt | TestAllocationIsolation | Banktest unten, produktive Verwahrung offen |
| 418 | [x] Registry angebunden | chain/x/creator/registry/locks_test.go | MsgClaimSlot in temporärer App |
| 419 | [x] Fester Pool modelliert | chain/x/validator/study/share_test.go | Keine Auszahlung |
| 420 | [x] Provision aufgeschlüsselt | TestCommission | Beispielwerte |
| 421 | [x] Anteil markiert | TestPoolAndConcentration | Keine BFT-Regel |

```bash
cd chain
GOMAXPROCS=2 go test ./x/citizen/... ./x/creator/... ./x/validator/... -count=1 -v
```

[GitHub Actions auf e57cb3d](https://github.com/Xpective/inpinity-pyramid/actions/runs/50633941057/job/156238822892)
bestätigte Go-Tests, Modulprüfung, Vet und Build.

Betreiberlauf auf `4ed7cbd` am 20.12.2026 bestanden. Alle Tests der
Ideen 416–421 sowie 92 Python-Tests, Go-Suite, Vet, Build und Modulprüfung
waren erfolgreich. Der Einzelnode-Vergleich umfasste Header 12.631–12.730.
Letzte gemeldete Höhe 12.731. Fortsetzung in [422–424](VALIDATOR_WINDOW_V1.md).

## Citizen-Einzahlung in der temporären SDK-App auf 36f6aa2 (historisch)

`chain/app/citizen_bank_test.go` nutzt eine eigene Datenbank, ein neues
Schlüsselpaar und 5.000 Basiseinheiten stake. Der Testbetrag von 1.000
stake prüft die Buchungsmechanik. Er legt weder den INPI-Nennwert noch
die Umrechnung in Basiseinheiten fest. Keine Zahlungen an Testadressen senden.

- [x] 140 und 416. Eine SDK-signierte MsgSend an das vom Absender
  abgeleitete Testkonto löst die Bankprüfung in
  `chain/x/citizen/escrow/keeper.go` aus. Der Store citizen_fixture
  enthält je 20-Byte-Absender die erste Einzahlungszeit als acht Bytes
  Big Endian. Ein zweiter Eintrag für dieselbe Adresse ist ausgeschlossen.
- [x] 417 und 212. Der Test prüft zu wenig Gas, zwei Einzahlungen in
  einer Transaktion und die Wiederholung der erfolgreichen Transaktion.
  Ein Fehler der zweiten Nachricht verwirft den ersten Transfer und den
  Lock-Eintrag im SDK-Cache. Ante-Effekte wie Sequenzänderungen sind
  davon getrennt. Nach der gültigen Buchung verbleiben 4.000 am Ursprung
  und 1.000 im Testkonto. Nach jedem Commit werden alle Bankbestände
  gegen die Supply geprüft.
- [x] 132 und 418. Nach Wiederherstellung der App-Datenbank von Höhe 6
  liest der Claim-Test Zeitpunkt und Deckung erneut. Eine Sekunde vor
  Ablauf von 365 Tagen, bei einer fehlenden Einheit im Testkonto und
  bei fehlender Signatur scheitert der Antrag. An der Grenze erhält
  Slot 2 die aus dem Schlüssel abgeleitete Adresse.

Die SDK-Bankprüfung läuft vor der Abbuchung und benötigt deshalb den
Transaktionscache. Eine fremde Zahlung allein erzeugt keine Berechtigung.
Das Modell prüft die aktuelle Deckung und den erfassten Einzahlungszeitpunkt.
Es erkennt keine zwischenzeitliche Entnahme mit anschließender Auffüllung.
Vor einer Aktivierung müssen alle Abflüsse, Freigaben, Unterbrechungen
und die Behandlung fremder Einzahlungen verbindlich geregelt werden.
Der Test stellt keine Auszahlungsfunktion bereit.

Nur der Kontext des isolierten Claim-Tests springt um ein Jahr weiter.
Die App verarbeitet sechs Blöcke. Der Claim selbst läuft im SDK-Cache
ohne öffentliches Routing und ohne weiteren ABCI-Commit.

Aus dem Verzeichnis chain

```bash
GOMAXPROCS=2 go test ./app -run '^TestCitizenBankClaim$' -count=1 -v
```

[Go-Test auf e6c5a9e](https://github.com/Xpective/inpinity-pyramid/actions/runs/50668508430/job/156347019411)
mit TestCitizenBankClaim bestanden. Der vorherige CI-Lauf auf 068ed49
scheiterte beim Kompilieren dreier Coin-Vergleiche. Der Folgelauf
vergleicht die SDK-Werte direkt.

## Rückzahlung und erneute Bindung im SDK-Test

Am 20.12.2026 bestätigte der Betreiberlauf auf 36f6aa2 die signierte
Einzahlung mit 65.788 Gas sowie den Upgrade-Test bei Höhe 102. Die
lokale Chain lief separat bis 14.299. Die folgenden Erweiterungen
vom 21.12.2026 betreffen ausschließlich die temporäre Test-App.

- [x] 140 und 416. Der Keeper speichert je Konto eine Folge von
  acht Byte langen Zeitstempeln in Big Endian. Einzahlung und vollständige
  Freigabe wechseln sich ab. Ein zweiter Schlüssel verbindet die 32 Byte
  lange Verwahradresse mit dem 20 Byte langen Eigentümer. Die Test-App
  startet mit einer frischen Datenbank. Alte Testabbilder ohne diese
  Zuordnung benötigen vor einer Freigabe eine gesonderte Migration.
- [x] 417 und 212. MsgReleaseCitizen gibt nach mindestens 365 Tagen
  genau 1.000 stake an den ursprünglichen Einzahler zurück. Das ist
  eine Testannahme. Die Nachricht hat kein Empfänger- oder Betragsfeld.
  Die Bankprüfung sperrt direkte SendCoins-Abflüsse aus registrierten
  Verwahrkonten. Nur der Rückzahlungspfad setzt die interne Freigabe.
  Eine zweite Rückzahlung in derselben Transaktion verwirft beide.
- [x] 132 und 418. Nach erneuter Einzahlung beginnt die Wartezeit von
  vorn. Die historische Berechtigung für Slot 2 bleibt nachweisbar.
  Der Test lädt die Datenbank nach Block 17 erneut. Eine Sekunde vor
  Fristende scheitert der Antrag für Slot 4. Bei Fristende in Block 19
  wird er übernommen. Die Blockzeiten sind simuliert.

Der zweite Testpfad startet mit einer Kopie von Höhe 6. Er verarbeitet
signierte [SDK-Nachrichten](SLOT_CLAIM_SPEC.md) mit FinalizeBlock und
Commit. Der erste Pfad prüft weiterhin die getrennte Claim-Signatur.
Der Schutz gilt für den geprüften Bankpfad. Andere Modulzugriffe,
Fremdeinzahlungen, die endgültige INPI-Skalierung und die Folgen
einer Freigabe für bestehende Projekte sind offen. Keine Aktivierung
in chaind und keine Auszahlung realer Guthaben.

[CI auf 1dadc08](https://github.com/Xpective/inpinity-pyramid/actions/runs/50693340666/job/156425422726) mit SDK-Claim, Freigabe und erneuter Bindung bestanden. Weitere Negativtests prüfen fremde Schlüssel und eine simulierte Unterdeckung um eine Einheit.

Der erweiterte [SDK-Test](SLOT_CLAIM_SPEC.md) verwendet zwei Konten mit je 5.000 stake und das Produktions-Genesis der Pyramide. Er prüft die Reihenfolge bis Block 22. Ein Claim und eine anschließende Rückzahlung desselben Kontos in derselben Sekunde werden im Test getrennt. Bei Kombination in einer Transaktion verwirft der SDK-Cache beide Änderungen.

## Entwicklungsnachtrag 136–143

OperatorProfile/AnalyzeOperators in chain/x/validator/study/ambassador.go:
Beobachtete positive Power, Region und deklarierte Kontrollgruppe;
exakte Brüche, unbekannte Gruppen separat, Warnung ab 1/3. Keine
geografische Unabhängigkeitsgarantie, keine Zulassung oder Power-Änderung.
Guardian qualification.go replays Citizen-Lock-Historie, fordert fünf
Jahre ununterbrochene Bindung und vollständige deklarierte Slash-Abdeckung,
bindet Member/Key/Netz/Zeiten an Evidence-Digest. Optionaler Creator-
Passport ist Kontext, keine zusätzliche Guardian-Voraussetzung.
Kein authentifizierter Slash-/Lock-Proof, keine Ernennung. Vierjährige
Rotation/Quorum bleiben unverändert. Neue Tests und Abnahme offen.

### K3.1 entry review (24.12.2026)

See [K2.5B entry gate](CRITICAL_PRODUCTION_MASTERPLAN_V1.md). Existing escrow.Deposit() uses 1000 SDK default-denom BASE units solely for the test fixture. It must not be interpreted as the native 1000-INPI study: 1000 * 10^18 = 1000000000000000000000 uinpi. Continuous eligibility 365 days remains the existing model, not an activated production lock. Reuse signed MsgSend/claim/release tests and current keeper; isolate exact native unit conversion, distinct bank account bindings, current balance and refund deltas, foreign signer, replay, interruption and recovery. No changes to running chain or test balances. K3.1 code work waits for remaining K2 extended CI.

### K2 final candidate acceptance / K3.1A native Citizen fixture (24.12.2026)

Both K2 workflows on a6e8830 completed success: Go-CI 51513545253 six of six jobs, repository-checks 51513545161 four of four. Documentation follow-up ae7c7a9 also both workflows completed success (51514528013, 51514528077). K2 candidate development gate closed, NOT production release. F1–F6 and H1–H10 still require their independent evidence and explicit activation. Preserve all agreed economic ideas, including exact Genesis, 100B gross cap, 15B liquidity capacity, maximum 30% of new funded Growth Vault additions for shared rewards, time-weighted staking, exchange mandates and personal creator credit.

K3.1A extends the existing escrow.Keeper with explicit isolated native fixture profile (separate store citizen_native_fixture and deterministic vault namespace); original legacy default fixture API and existing 1000 base-unit tests unchanged. Exact 1000 whole INPI = 10^21 uinpi; use 18-decimal SDK coin, never uint64 for bank amounts. Reuse lock.Replay for whole-unit eligibility only. New native history checks length, chronology, historical refund maturity and bounded diagnostic 4096 events; exact owner/vault delta, preservation of excess balance and supply checked before commit. Profile bound to expected chain and initialized dedicated store; reverse binding checked before every operation. Explicit deposit/refund in SDK cache with private transfer permit; no automatic native deposit recognition. Native fixture send restriction conservatively denies all unrelated 32-byte sender addresses and direct self-vault sends; not a production bank policy. No Msg registration, real signer authorization, actual chain-time progression or global bank-path protection asserted. Calls require externally authenticated owner; next K3.1B integrates signed disposable transactions, policy bound message routing and committed restart. Existing Creator release/claim restrictions must remain integrated before any activation.

Actual local Go1.23.2 executed native.go/native_test.go against exact original lock.go blob 8a6d2d0244606bfa521d4258c788ae3028cf2e41: 2/2 functions passed, go vet passed. Tested new pure blobs ff2091c2d0699777d74eeb9db2247fe2a84dda7f and 33e848b3c34eebba3b17e6ac1aac3ae556df7729. Race test not confirmed this turn. SDK BankKeeper fixture authored: actual existing SDK bank genesis coins in isolated ordinary app, synthetic native denomination, excess donation without entitlement, direct send rejection, underfunding/wrong chain, injected error after actual bank send, duplicate lock, maturity, corrupted binding, exact refund and unchanged supply, re-lock and no publication of parent cache. No new SDK execution claimed until CI. Test is an unpublished future-time cache, not signed transaction, committed 365-day history, or native release node. No live migration, actual funds, changed production permissions or production gate closure.

### K3.1B — signed native Citizen and funded claim recovery fixture (24.12.2026)

Base `80a7bca1c641a0c1e76b5f52175ef5c2f9350151`. Both complete workflows passed: Go-CI 51534633044 (6/6) and repository-checks 51534633014 (4/4). This confirms K3.1A actual BankKeeper custody in the unpublished SDK fixture, not a running native release chain.

Extend the existing test-only citizen Protobuf descriptor and fixtureServer with MsgLockNativeCitizen (canonical 20-byte owner, SDK signer annotation). Existing ClaimSlot and ReleaseCitizen handlers and Creator funded release guard reused; the new lock handler calls only explicit native keeper operation, which rejects legacy/uninitialized/wrong-chain profiles. No production Msg or app registration. New signed ABCI lifecycle test on an isolated ordinary SDK app with synthetic pre-funded uinpi and separate stake denomination: two-message lock rollback, wrong chain and wrong signing key, underfunding despite foreign-denom funds, unsolicited donation without entitlement, direct native self-vault send rejected, signed lock, signed replay and premature refund rejection; persist at height 10 and restore via existing recovery image; claim one second before maturity fails, same-second claim/refund rolls back, mature claim succeeds with owner/height receipt; double refund rolls back, exact principal refund leaves donation, relock resets maturity; second restore, verify prior receipt and re-lock state, one-second-short second maturity rejected and next claim accepted. Check actual native bank supply and principal balances throughout plus preserved Pyramid Genesis. Fixture initialization occurs after initial committed block as existing creator tests do, then commits with subsequent blocks. No new mint, real assets, production permissions or live migration. This tests real SDK signatures/ante and ABCI commits but uses synthetic block times and ordinary app (not native-release/CometBFT consensus), not actual elapsed years or production-ready custody. Full new pinned SDK CI pending; authored tests not executed locally. Native transfer restriction and bounded history remain candidate-only; production bank coverage and chain binding remain open. Next verify CI and fix regressions before K3.2 signed Creator project registration/management. All K2 policies and agreed Creator Credit rules retained.

### K3.2A — funded signed project opening (24.12.2026)

Base `8726f5687c9d9fc9e672372f68f9048b497ed091`. Both complete workflows confirmed success: Go-CI 51561436401 (6/6, including job 159357391928) and repository-checks 51561436691 (4/4). K3.1 signed native Citizen and funded claim lifecycle is confirmed in its isolated SDK candidate scope. No production gate closed.

Add OpenProjectFromSDK to the existing creator Keeper. Caller is the externally SDK-authenticated owner, never caller-supplied lock history, claimed time or bank balance. Require exact fixed AssetRoot, canonical handles, current funded Citizen eligibility, append-only extension of previous claim lock history, and nonretroactive time. Reuse registry.OpenFromHistory and Store.Manage bind in one enclosing SDK cache; existing registry is sole state owner. Existing claim ownership, 30-day claim/archive cooldown, one reserved project per owner and retired-denomination rules remain unchanged. New project remains pending, not automatically activated, and no token supply or mint authority is created. For this fixture use one canonical handle as project identifier and factory subdenom; separate creator handle retained. Actual bank denomination collision remains checked at subsequent TokenFactory registration, not certified by opening. Existing charter and bound event retain provenance; independent operation receipt including transaction/message indices remains future K3.2 work.

Extend the existing test-only Msg service with MsgOpenCreatorProject, explicit owner signer annotation, root, slot, name, creator, cap and uint32 decimals checked before uint8 conversion. No production Msg registration. Found a cross-module ordering hazard: historical lock replay applies releases before project openings at equal timestamps. Extend ReleaseFromSDK to reject refund at or before a recorded opening second (including archived bindings); existing claim-second guard unchanged. Adjust legacy test to verify rejection then allow refund one second later. No new lock duration or production fee.

Extend the already tested signed native lifecycle from 19 to 29 disposable ABCI blocks, with a direct negative check of stale historical claim after actual refund, one-second-short project wait, foreign signing key, unowned slot, wrong asset root, decimals narrowing, rollback of refund/open and open/refund in either order, valid signed pending charter, transaction replay, second project rejection, third database image restore, original claim receipt and charter preservation, native supply unchanged and zero factory supply, pending token authority rejected. Synthetic chain times and ordinary SDK app only. Authored new tests; no local SDK execution or new green CI claim. Next K3.2B authenticated lifecycle actions, activation/pause/roles and provenance receipt, after checking the new CI. Preserve K2 policies and agreed Creator Credit rules. No live migration, actual funds, new mint or production permissions.

### K3.2B.1 — open project entry and Citizen multi-launch redesign (24.12.2026)

User decision supersedes the earlier requirement that every project must start with a mature Citizen deposit and the earlier global one-project-per-owner model. Project start must be available to authenticated wallets without Citizen; qualified Citizens may launch multiple projects. Distinguish project preparation, independent launch approval, charter reservation, token creation, minting, and funded incentives. Interpretation for the first-launch candidate: one independently approved self-funded launch without Citizen; additional launches require current Citizen qualification. This first-launch funding condition and counting archived launches conservatively toward lifetime history are proposed safeguards, not independently approved economic terms. No numeric Citizen project ceiling chosen. Project registration does not itself grant funding, credit, native rewards, mint rights, or a Pyramid claim. Existing 365-day Citizen eligibility, 30-day claim-linked cooldown, separate credit eligibility after 365 days and personal 13-point allocation repayment rule remain unchanged for their applicable paths; do not impose claim cooldown on public draft creation.

Evidence: preceding e0ddb95 complete Go-CI 51566954021 six jobs and repository-checks 51566954154 four jobs all passed. New ProjectDraft records in existing creator Store Genesis/projectData optional Drafts field (legacy empty encoding unchanged), wallet-scoped names, chain identity, time, height, tx and msg indices, canonical ordered uniqueness. Test-only MsgStartCreatorProject uses SDK owner signer. No Citizen, deposit, token charter, global namespace reservation or claim needed; no bank calls. Bounded 4096-record diagnostic fixture, not user quota. Authored signed SDK regression extends previous lifecycle: non-Citizen peer project start at height 2, no bank movement or token authority, persisted draft through existing recovery images, same draft name in different wallets, duplicate, foreign signer and two-message rollback. Existing funded project path unchanged; drafts do not automatically promote into charter. Future explicit promotion must bind same wallet/name and immutable draft receipt, not introduce duplicate project authority.

Add isolated ReviewLaunchAccess candidate policy: independently authenticated prior launch count and current qualification, own funding and approval required for launch, count overflow rejected. First launch without Citizen passes; additional launches require Citizen, not repeated 1000-INPI deposits. No automatic economic permission, lifetime history is not yet a persisted authenticated launch count. Actual local Go 1.23.2 test TestLaunchAccessFirstAndAdditional passed all 9 cases; go vet passed. Tested blobs 1ab0f9fd8eb1cc044467ec37af2a7a6943c7c2bc and 60386b93fd1b11357250066d6a841c4d84e6404f. SDK tests authored, new CI pending.

Mandatory next K3.2B.2: versioned multi-project registry/index migration replacing ByOwner single-denom with deterministic owner-to-project/denom set, explicit project/slot binding, unique global project and denom indices, per-project archive/cooldown and immutable retired-denom history; maintain backwards compatibility and atomicity. Update directory replay, Store.Manage bind and archive, tokenfactory policy Create and ReviewTokenAuthority together. Preserve per-project claim/provenance where applicable; first non-Citizen launch needs explicit non-claim origin rather than a fabricated claim/Genesis slot. Bind immutable public launch history and exact admission evidence to the SDK transaction, guard first-launch replay/archiving/owner rotation, prove qualification for additional launches, and retain separate shared budget/credit checks. No extra entitlement from multiple projects or repeated use of one claim/reward receipt. Existing v2 one-charter guard remains intentionally enforced until migration and integration tests pass. Do not mark multi-launch runtime or first public token launch implemented merely because the detached access policy passes. Next signed lifecycle management, project provenance, TokenFactory integration. No live migration, actual funds, new mint or production permissions. All K2 policies remain unchanged.

### K3.2B.2c — signed multi-project lifecycle and legacy archive migration (24.12.2026)

Base `52d69b2c734149f1bf30f7e709f72b2f3ec678dc`. Actual Go-CI 51599152551 job 159483304988 regular Go tests, vet and build succeeded, including V3 registry/store tests. Regular and memo networks, P2P state sync and independent SDK snapshot recovery succeeded; extended four-validator outage/catch-up and AI multi-epoch jobs in progress at inspection. Repository-checks 51599152627 completed success (4/4). No production gate closed.

Add narrow ManageFundedProjectFromSDK to the existing creator Keeper and test-only MsgManageCreatorProject to the existing SDK signer-annotated fixture service. The host authenticates the canonical owner, and the bridge restricts signed actions to activate, resume, pause and archive. For activate/resume, require actual current native Citizen escrow coverage, original creator/controller match, no pending controller nomination, append-only lock history and nonretroactive time; update historical evidence and project action together in one cache. Pause/archive retain the existing project-role checks without requiring active Citizen coverage so protective actions remain available after refund. This original-controller restriction is a conservative isolated-fixture choice; future rotated controller and independent approval policies need explicit review. No new mint or bank permission, no public project launch authorization, no production route. Existing Store.Manage remains a fixture method, not a separately authenticated public entry point.

Extend the existing signed native SDK lifecycle from 33 to 42 ABCI blocks. Explicit host-only pinned V2-to-V3 migration after committed height 33, subsequently persisted by blocks; not a signed migration or registered upgrade. Reject reused live slot and preserve migrated export on failure, open a second claim-linked project with the same already-funded Citizen vault, reject foreign signer and a two-action activation with late failure, activate both distinct projects, verify current funded exact-project token authority and reject mismatched denom, archive first while second stays eligible, preserve historical portfolio, fourth database image restore at height 39 and exact export equality. Refund principal after maturity, verify remaining project loses funded token authority, allow protective pause but reject resume without current custody. Native supply and account conservation throughout, both factory supplies zero, Pyramid Genesis unchanged. This is a signed ordinary SDK fixture using synthetic balances and advanced block times, not an actual public launch, native release chain or real contract deployment. Authored tests, fresh pinned CI required; no local execution claimed.

Additional migration regression starts with existing archived V2 project and migrates exact archive history. Check retained per-slot cooldown, rejection one second before expiry, immediate separate mature-slot reservation, reuse of archived slot with fresh denomination at maturity, historical and live owner sets. No new product wait periods or numeric Citizen project quota. Preserve public project drafts without Citizen, proposed first independently approved self-funded launch, one Citizen lock for multiple projects, independently bounded personal credit and reward budgets. K3.2B.3 remains next: explicit non-claim public launch origin, independently authenticated funding/approval, actual atomic registration and lifetime count consumption; then K3.2B.4 qualified additional token registrations, signed TokenFactory lifecycle, project transaction provenance and credit integration. SC.1b isolated EVM dependency/build gate remains open; no go.mod change or runtime activation. All K2 policies remain unchanged. No live migration, actual funds, new mint or formal production acceptance.
