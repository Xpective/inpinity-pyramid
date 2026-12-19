# Sicherheit und Incident-Historie

> [Stand 20.12.2026 · Betrieb](PROJECT_STATUS_2026-12-20.md#betrieb)

Dieses Dokument ist eine Sicherheitsrichtlinie und ein historischer Hinweis. Es enthält absichtlich keine privaten Schlüssel, Seed-Phrasen, vollständigen Wallet-Adressen oder API-Zugangsdaten.

## Historischer Vorfall

In früheren Projektunterlagen wurde ein Deployer und wurden ältere Base-Contracts als kompromittiert bezeichnet. Sichtbar gewordene Schlüssel und API-Zugangsdaten sind als kompromittiert zu behandeln. Die alten Zugangsdaten dürfen niemals erneut verwendet werden.

Diese Notiz beweist nicht, dass eine Migration, Sperrung, Rückholung oder ein neues Deployment abgeschlossen wurde. Der aktuelle Status muss für jedes betroffene Netzwerk und jeden Vertrag separat anhand von Transaktionen und Betreiber-Nachweisen geprüft werden.

## Sofortregeln für Secrets

1. Niemals Private Keys, Mnemonics, BIP-39-Passphrasen, Keystore-Dateien, API-Tokens oder RPC-Schreibzugänge committen.
2. Bereits veröffentlichte Secrets gelten dauerhaft als kompromittiert; Löschen aus Git macht sie nicht wieder sicher.
3. Zugangsdaten beim jeweiligen Anbieter widerrufen/rotieren und Berechtigungen minimieren.
4. Secrets nur über sichere Secret Stores oder geschützte lokale Umgebungsvariablen bereitstellen.
5. `.env`, Schlüsseldateien, Wallet-Backups, lokale Node-Daten und Datenbanken ignorieren; vor jedem Push Git-Diff und Git-Historie prüfen.
6. Keine echten Gelder auf Testnet-Schlüsseln oder kompromittierten Adressen verwahren.

## Wallet- und Treasury-Design

- Produktions-Treasury sollte über eine überprüfte Multisig- oder vergleichbare Schwellenwert-Verwahrung kontrolliert werden.
- Hardware-Wallets und getrennte Rollen für Signierung, Deployment und Betrieb verwenden.
- Schlüsselrotation, Recovery und Notfall-Sperre müssen dokumentierte Verfahren mit unabhängiger Kontrolle haben.
- Multisig reduziert Einzelrisiken, ersetzt aber keine Prüfung der Signatur- und Upgrade-Pfade.
- UUPS/Proxy-Upgrades oder andere Admin-Schlüsselmodelle nur mit expliziter Bedrohungsanalyse und getesteten Timelocks einsetzen.

## Chain- und Konsenssicherheit

- Konsenspfade sind deterministisch: keine HTTP-Aufrufe, Wall-Clock-Abhängigkeiten, Float-Arithmetik oder nichtdeterministische Iteration.
- Alle externen Daten werden außerhalb des Konsenspfads gesammelt und nur über klar spezifizierte, verifizierbare Transaktionen eingebracht.
- Governance-Upgrades benötigen Version, Aktivierungshöhe, Migrations-Test, Replay-Schutz und Notfallplan.
- Recovery darf keine beliebige rückwirkende Änderung finalisierter Historie autorisieren.
- Guardian- und Reputation-Scores dürfen nicht ohne Sybil-Resistenz, Einspruch, Datenschutzprüfung und transparente Regeln zu Sanktionen führen.

## Validator- und Infrastruktur-Sicherheit

- Validator-Signierschlüssel getrennt von Operator- und RPC-Schlüsseln halten.
- RPC, REST und gRPC nicht unbeschränkt öffentlich exponieren; Rate Limits, Firewall und Monitoring einsetzen.
- Snapshots und Backups regelmäßig wiederherstellen testen.
- Slashing, Double-Sign-Vermeidung, HSM/Remote-Signer-Optionen und Incident-Response dokumentieren.
- Produktions- und Testnet-Umgebungen, Konten und Schlüssel strikt trennen.

## Vor öffentlichem Testnet — Freigabe-Gates

- [ ] Secret-Scan für aktuellen Baum und relevante Git-Historie
- [ ] Alte kompromittierte Schlüssel beim jeweiligen Anbieter widerrufen/rotieren
- [ ] Multisig-/Treasury-Verfahren unabhängig getestet
- [ ] Validator-Key-Management und Backup-Wiederherstellung getestet
- [ ] Firewall, RPC-Limits und Monitoring eingerichtet
- [ ] Genesis-Hash, Chain-ID und Binärversion veröffentlicht
- [ ] Upgrade- und Recovery-Verfahren in einem Wegwerf-Testnet geprobt
- [ ] Externes Sicherheitsreview abgeschlossen

## Legacy-Verträge

Verträge unter `contracts-legacy/` sind ausschließlich Referenzmaterial, bis ein separater Review sie ausdrücklich freigibt. Nicht deployen und keine alten Admin- oder Deployer-Schlüssel wiederverwenden.
