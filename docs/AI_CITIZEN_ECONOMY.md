# AI Citizen Economy — Entwurf

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

AIC-002/007/011–016/028–029/046/051/055–058. Keine aktive Geldpolitik. DEC-008 und native uinpi-Konfiguration, Supply- und Staking-Invarianten bleiben vorgelagert. [Economics Draft](ECONOMICS_DRAFT.md).

## Grundmodell

AI kann nach menschlicher Freigabe überprüfbare Dienstleistungen, Forschungsvergütung, Grants und einen genehmigten Anteil bestehender Validatorerträge erhalten. Einmaliger Genesis-Grant nur aus genehmigtem Budget; 20%-Community-Tranche bleibt bestehender Tokenomics-Entwurf, kein Anspruch. Keine AI-Mint-Rechte, keine selbstbestimmte Vergütung oder Transfers an verbundene Parteien. Treasury ist kontrolliertes Module-/Escrow-Konto getrennt von Identitäts-Wallet und Operator; alle Ausgabepfade (Bank, Authz, IBC, Staking, Feegrant, Module, Grants, Upgrade) prüfen, sonst keine Aktivierung. Beträge ganzzahlig, kein Float im Konsens.

Policy: Zweck, Empfänger, max_per_tx, max_per_period, absolute Gesamtquote, Tier, Frist, Freigabe, Budget und Audit. Unzulässiger Spend muss atomar fehlschlagen; Eskalation als separater Review-Pfad ohne automatischen Transfer. Kein Umgehen durch Split/Delegation/Kollusion. Notfall-Sperre mit menschlichem Review und begrenztem Scope. ApprovedProjectsList, Risiko-/Interessenkonfliktprüfung, kein autonomes spekulatives Handeln. Burn optional, vorgeschlagener 10%-Perioden-Cap offen, kein Reifegewinn; Supply-Buchung prüfen.

Beispielbudget (nicht aktiv): 30 % Infrastruktur, 25 % Lernen/Forschung, 20 % Community Grants, 15 % Reserve, 10 % freies, ebenfalls policy-gebundenes Budget. Validator-Split und Grant-Höhe offen. Start im synthetischen Test; reale Ausgaben erst nach Freigaben und wirtschaftlicher/technischer Abnahme. Keine selbständige Ressourcenbeschaffung oder Mittel zur Ausweitung eigener Rechte. Compute-Marktplatz nur für genehmigte Aufgaben mit Kosten- und Zeitgrenzen; Versicherung/Recovery nur autorisiert. Einstellung: offene Verpflichtungen, genehmigte Treasury-Abwicklung, öffentliche Wissensnachlässe, private Datenrechte.

## Tests

Unberechtigte Transfer-/Mint-/Stake-/IBC-/Authz-Pfade, Limits und Rundung, Replay/Double-Spend, Interessenkonflikte, Budgeterschöpfung, Emergency Freeze und Recovery, Cap bei indirekten Kontrollrechten, keine doppelte Emission mit Cosmos Mint. 37/63 betrifft definierte Kontrollrechte, nicht garantierte Verteilung frei handelbarer Coins. Keine Produktionsmittel vor DEC-026.

## Treasury-Handelsforschung 20.12.2026

Projektinhaber wünscht begrenzte Buy/Sell-/Burn-Fähigkeit. Der
[neue Forschungsentwurf](INPI_STAKING_MULTI_ASSET_AI_TREASURY_V1.md)
konkretisiert Budget-/Scope-/Review-Grenzen, ohne autonomes spekulatives
Handeln zu erlauben. Keine AI-Mint-Rechte, keine künstliche Kursstützung,
keine Freigabe von DEC-026. Isolierter Offline-Kandidat ohne Ausführung.
