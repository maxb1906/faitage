# Recette — Faîtage

Validé sur la devbox : analyse (relevés fictifs), client Graph et code d'appareil contre un faux serveur (httptest), import des exports Exchange (UTF-8 et UTF-16), conformité au contrat suite v2, compilation windows/amd64 et windows/arm64.

**Non validé (à faire sur un vrai tenant de démonstration, Microsoft 365 Developer ou tenant de test du MSP) :**
- [ ] `faitage audit` sous Windows : affichage de l'URL et du code, connexion d'un Lecteur général, consentement administrateur du client public par défaut.
- [ ] Tenant **sans** Entra ID P1 : lacunes « Accès conditionnel » et « Activité de connexion » attendues, pas d'erreur.
- [ ] Tenant **avec** P1 : stratégies d'accès conditionnel et `signInActivity` lues ; constats cohérents avec le portail Entra.
- [ ] `admin/sharepoint/settings` avec un Lecteur général (droit suffisant ?).
- [ ] Pagination au-delà de 999 utilisateurs et limitation 429 sur un gros tenant.
- [ ] Exports Exchange réels (`Get-InboxRule`, `Get-EXOMailbox`) produits par Windows PowerShell 5.1 (UTF-16) et PowerShell 7 (UTF-8).
- [ ] Bilan depuis la console Géomètre (profil `analyse`) une fois l'outil inscrit au registre du socle.
