# CLAUDE.md — Faîtage (slug provisoire)

Audit Microsoft 365 / Entra ID, suite Géomètre. Cadrage : ~/projets/pistes/docs/cadrages/faitage.md.

- Lecture seule stricte : uniquement des requêtes GET vers Graph ; aucune écriture dans le tenant ; jeton en mémoire seulement.
- Le mode suite ne pose aucune question (pas de code d'appareil) : il analyse un relevé existant.
- L'analyse (`internal/analyse`) est pure et testée sur `testdata/*.json` ; tout nouveau constat a ses clés `faitage.f.*`, `.d.*`, `.r.*` (TestFindingKeys).
- Textes : `tools/locales.py` est la source des catalogues FR/NL/EN (`python3 tools/locales.py`).
- Avant de commiter : `make all lint`.
