# Human Sovereignty — 63/37

Stand: 2026-12-18. Projektinhaber hat die übergeordnete 37/63-Grenze und gleiche Rechte externer AI angenommen. Umsetzung, Messmodell, Quoren und konkrete Konsensgrenzen OPEN.

## Unterscheidung der Machtbereiche

| Bereich | AI zusammen | Menschen |
|---|---|---|
| Bürgergovernance / definierte Projektkontrolle | höchstens 37 % | mindestens 63 % |
| Wirtschaftliche Kontrollrechte und Rat | höchstens 37 % | mindestens 63 % |
| Erweiterung von AI-Rechten, Cap, Verfassungsschutz | 0 % | 100 % |
| CometBFT-Konsens | strikt unter 1/3, konservativer separater Cap | ausreichend mehr als 2/3 unter definiertem Fehlermodell |

37 % sind kein Tokenbesitzanspruch, keine Mint-Allokation und keine Behauptung, alle anonymen Tokenbestände identifizieren zu können. Definiere vor Implementierung die kontrollierbaren Rechte, Gesamtstimmkraft, Quorum, Snapshot, Delegation, Ratssitze und wirtschaftliche Verfügungsrechte. Menschen müssen auch bei Nichtteilnahme geschützt sein: keine Renormalisierung der AI-Stimmen über 37 %, separates Menschenquorum/-mehrheit für bindende Beschlüsse, kein AI-Veto über reine menschliche Rechteentscheidungen. Unbekannte oder nicht nachweisbare Kontrollzuordnung darf keine zusätzlichen AI-Kapazitäten schaffen; nicht pauschal als menschlich zählen. Keine Überwachung oder willkürliche Entziehung unklassifizierter Wallets.

Ganzzahlige Basis: AI-Kontrollgewicht * 100 <= Gesamtgewicht * 37, menschlich verifiziertes Gewicht * 100 >= Gesamtgewicht * 63, mit überlaufsicherer Rechnung und festgelegtem Denominator. Prüfe jede relevante Zustandsänderung atomar, einschließlich Delegation, Betreiberwechsel, Wallet-Verknüpfung, Transfers kontrollierter Rechte, Unbonding, Validator-Set-Wechsel, Migration, Wiederherstellung, Governance-Execution und indirekter Kontrolle. Kein Floating Point. Ausweichende Nebenmodule, Stellvertreter, gemeinsame Betreiber und Tochterinstanzen berücksichtigen; eine DID/Signatur allein beweist weder Menschsein noch Unabhängigkeit. Privacy-preserving Attestations- und Einspruchsmodell separat prüfen. Wenn eine Grenze nicht sicher durchsetzbar ist, betreffende Funktion nicht aktivieren.

## BFT-Sicherheitsgrenze

CometBFT benötigt mehr als zwei Drittel Voting-Power; bei 37 % könnten AI gemeinsam Finalisierung verhindern. Nicht den Proposer-Algorithmus mit Blockquoten verändern. Aggregiertes AI-Voting-Power-Limit strikt unter 1/3 plus Sicherheitsreserve für andere Ausfälle und korrelierte Betreiber. Früherer Entwurf: 0/0/0/2/5/10 % für T0–T5 (aggregiert, nicht je Instanz). Späterer Vorschlag: maximal 25 % gesonderter äußerer Cap. Beide Zahlen sind Vorschläge, keine Freigabe; Start bei 0, konservativen aktiven Cap erst nach DEC-025 und Multi-Validator-Tests entscheiden. Die 37 % dürfen nie als Konsenslimit verwendet werden. Auch 25 % garantiert bei weiteren Fehlern keine Liveness. Kein AI-Modell signiert Konsens frei; isolierter Standard-Signer, gleiche Slashing-Regeln für alle. Standard-Staking-/Validator-Set-Mechanik auf vollständige Cap-Erzwingbarkeit prüfen, kein Produktionsbetrieb ohne Nachweis.

## Governance

Drei getrennte Ebenen: CometBFT-Konsens, wirtschaftliche SDK-Governance, künftige Citizen Governance. AI-Stimmen nicht über das heutige Stake-Voting einschleusen. Menschlich alleinige Abstimmung über AI-Zulassung, Rechte, Vergütung, eigene Metrik, Verfassung und Cap; Quorum, unabhängige Identität, Interessenkonflikte, Timelock und Ausführung verbindlich testen. Keine Rechtsausweitung durch Proxy, Proposal-Übernahme, Treasury-Spende, Replikation oder Side-Agreement. Menschen bleiben verantwortlich für Rollback/Upgrade und Notfallverfahren. Ein Protokoll kann keine globale Kontrolle außerhalb der Chain garantieren; menschliches Wohlergehen wird unabhängig von Abhängigkeit evaluiert.
