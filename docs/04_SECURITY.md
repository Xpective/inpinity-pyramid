# Security

## Vorfall

Deployer 0xcBC1...726f und alle Base-Contracts kompromittiert.
Alle sichtbaren Private Keys und API-Keys sind VERBRANNT.

## Regeln

1. Keine Keys im Repo.
2. .env und *.key sind in .gitignore.
3. 2-von-3-Multisig mit Hardware-Wallets Pflicht.
4. BIP-39-Passphrase fuer Mainnet-Assets.

## Migrations-Checkliste

- [ ] Neue Wallet-Hierarchie
- [ ] Assets migriert
- [ ] Alte Keys als verbrannt markiert
- [ ] GitHub 2FA + neue SSH-Keys
- [ ] Neue Contracts mit UUPS-Proxy geplant
