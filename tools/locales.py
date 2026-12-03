# Génère internal/loc/locales/{fr,nl,en}.json à partir de la table ci-dessous
# (une seule source pour garder les trois langues alignées).
import json, os
K = {}
def k(key, fr, nl, en): K[key] = (fr, nl, en)
k("faitage.title", "Faîtage — audit Microsoft 365 / Entra ID", "Faîtage — audit van Microsoft 365 / Entra ID", "Faîtage — Microsoft 365 / Entra ID audit")
k("faitage.report", "Audit Microsoft 365 / Entra ID", "Audit Microsoft 365 / Entra ID", "Microsoft 365 / Entra ID audit")
k("faitage.cmd.audit", "Se connecter au tenant (code d'appareil), relever et analyser", "Verbinden met de tenant (apparaatcode), verzamelen en analyseren", "Sign in to the tenant (device code), collect and analyse")
k("faitage.cmd.analyse", "Analyser un relevé déjà collecté (hors ligne)", "Een eerder verzamelde momentopname analyseren (offline)", "Analyse a previously collected snapshot (offline)")
k("faitage.err.args", "argument inattendu", "onverwacht argument", "unexpected argument")
k("faitage.err.snapshot", "indiquez un fichier de relevé", "geef een momentopnamebestand op", "give one snapshot file")
k("faitage.login", "Connexion : ouvrez %s et saisissez le code %s (compte lecteur général du client).", "Aanmelden: open %s en voer code %s in (globale lezer van de klant).", "Sign in: open %s and enter code %s (customer's Global Reader account).")
k("faitage.saved", "Relevé enregistré : %s (contient des noms d'utilisateurs : à protéger).", "Momentopname opgeslagen: %s (bevat gebruikersnamen: beveiligen).", "Snapshot saved: %s (contains user names: protect it).")
k("faitage.yes", "oui", "ja", "yes")
k("faitage.no", "non", "nee", "no")
k("faitage.mfa.none", "non imposée", "niet afgedwongen", "not enforced")
k("faitage.mfa.admins", "administrateurs seulement", "alleen beheerders", "administrators only")
k("faitage.mfa.all", "tous les utilisateurs", "alle gebruikers", "all users")
k("faitage.f.nosnapshot", "Aucun relevé Microsoft 365 à analyser", "Geen Microsoft 365-momentopname om te analyseren", "No Microsoft 365 snapshot to analyse")
k("faitage.r.nosnapshot", "Lancer « faitage audit » sur le poste du technicien, puis relancer le bilan (ou fournir le paramètre snapshot).", "Voer « faitage audit » uit op de pc van de technicus en start de controle opnieuw (of geef de parameter snapshot op).", "Run \"faitage audit\" on the technician's PC, then run the assessment again (or pass the snapshot parameter).")
k("faitage.limit.nosnapshot", "Tenant non analysé : aucun relevé disponible (le mode suite n'ouvre pas de session Microsoft).", "Tenant niet geanalyseerd: geen momentopname beschikbaar (de suitemodus opent geen Microsoft-sessie).", "Tenant not analysed: no snapshot available (suite mode does not open a Microsoft session).")
for a,(fr,nl,en) in {
 "organization": ("Organisation et domaines", "Organisatie en domeinen", "Organisation and domains"),
 "users": ("Utilisateurs", "Gebruikers", "Users"),
 "signin": ("Activité de connexion (Entra ID P1)", "Aanmeldactiviteit (Entra ID P1)", "Sign-in activity (Entra ID P1)"),
 "registrations": ("Méthodes d'authentification enregistrées", "Geregistreerde verificatiemethoden", "Registered authentication methods"),
 "security_defaults": ("Paramètres de sécurité par défaut", "Standaardbeveiligingsinstellingen", "Security defaults"),
 "ca": ("Accès conditionnel", "Voorwaardelijke toegang", "Conditional Access"),
 "roles": ("Rôles d'administration", "Beheerdersrollen", "Administrative roles"),
 "skus": ("Licences", "Licenties", "Licences"),
 "sharepoint": ("Partage SharePoint et OneDrive", "Delen in SharePoint en OneDrive", "SharePoint and OneDrive sharing"),
 "authorization": ("Stratégie d'autorisation (invités, applications)", "Autorisatiebeleid (gasten, toepassingen)", "Authorisation policy (guests, applications)"),
 "forwards": ("Transferts de courriel (exports Exchange Online non fournis)", "Doorsturen van e-mail (Exchange Online-exports niet opgegeven)", "Mail forwarding (Exchange Online exports not supplied)"),
}.items(): k("faitage.gap."+a, fr, nl, en)
for a,(fr,nl,en) in {
 "forbidden": ("droit ou consentement manquant", "recht of toestemming ontbreekt", "missing permission or consent"),
 "unavailable": ("non disponible pour ce tenant (licence)", "niet beschikbaar voor deze tenant (licentie)", "not available for this tenant (licence)"),
 "error": ("erreur de lecture", "leesfout", "read error"),
 "not_collected": ("non relevé", "niet verzameld", "not collected"),
}.items(): k("faitage.reason."+a, fr, nl, en)
for a,(fr,nl,en) in {
 "s.tenant": ("Tenant", "Tenant", "Tenant"), "s.admins": ("Rôles d'administration privilégiés", "Bevoorrechte beheerdersrollen", "Privileged administrative roles"),
 "s.nomfa": ("Utilisateurs sans MFA enregistrée", "Gebruikers zonder geregistreerde MFA", "Users without registered MFA"),
 "s.ca": ("Stratégies d'accès conditionnel", "Beleid voor voorwaardelijke toegang", "Conditional Access policies"),
 "s.skus": ("Abonnements et licences", "Abonnementen en licenties", "Subscriptions and licences"),
 "s.forwards": ("Transferts de courriel", "E-maildoorsturing", "Mail forwarding"),
 "k.tenant": ("Tenant", "Tenant", "Tenant"), "k.collected": ("Relevé du", "Momentopname van", "Collected on"),
 "k.domains": ("Domaines vérifiés", "Geverifieerde domeinen", "Verified domains"), "k.members": ("Membres", "Leden", "Members"),
 "k.guests": ("Invités", "Gasten", "Guests"), "k.enabled": ("Comptes actifs", "Actieve accounts", "Enabled accounts"),
 "k.secdefaults": ("Paramètres de sécurité par défaut", "Standaardbeveiligingsinstellingen", "Security defaults"),
 "k.capolicies": ("Stratégies d'accès conditionnel", "Beleidsregels voor voorwaardelijke toegang", "Conditional Access policies"),
 "k.mfa": ("MFA imposée à", "MFA afgedwongen voor", "MFA enforced for"),
 "c.role": ("Rôle", "Rol", "Role"), "c.principal": ("Titulaire", "Houder", "Holder"), "c.type": ("Type", "Type", "Type"),
 "c.mfa": ("MFA", "MFA", "MFA"), "c.user": ("Utilisateur", "Gebruiker", "User"), "c.methods": ("Méthodes", "Methoden", "Methods"),
 "c.lastsignin": ("Dernière connexion", "Laatste aanmelding", "Last sign-in"), "c.policy": ("Stratégie", "Beleid", "Policy"),
 "c.state": ("État", "Status", "State"), "c.grant": ("Contrôles", "Besturingselementen", "Controls"), "c.sku": ("Abonnement", "Abonnement", "Subscription"),
 "c.bought": ("Achetées", "Gekocht", "Purchased"), "c.used": ("Attribuées", "Toegewezen", "Assigned"), "c.mailbox": ("Boîte", "Postvak", "Mailbox"),
 "c.rule": ("Règle", "Regel", "Rule"), "c.target": ("Destinataire", "Bestemming", "Target"), "c.external": ("Externe", "Extern", "External"),
}.items(): k("faitage."+a, fr, nl, en)
F = {
 "mfa.not_enforced": (
  ("Authentification multifacteur imposée à personne", "Meervoudige verificatie voor niemand afgedwongen", "Multi-factor authentication enforced for no one"),
  ("Ni les paramètres de sécurité par défaut ni une stratégie d'accès conditionnel active n'exigent la MFA : un mot de passe volé suffit à ouvrir une boîte.", "Noch de standaardbeveiligingsinstellingen noch een actief beleid voor voorwaardelijke toegang vereisen MFA: een gestolen wachtwoord volstaat.", "Neither security defaults nor an enabled Conditional Access policy require MFA: a stolen password is enough to open a mailbox."),
  ("Activer les paramètres de sécurité par défaut, ou (Entra ID P1) une stratégie d'accès conditionnel « tous les utilisateurs, toutes les applications : MFA ».", "Schakel de standaardbeveiligingsinstellingen in, of (Entra ID P1) een beleid « alle gebruikers, alle apps: MFA ».", "Turn on security defaults, or (Entra ID P1) a Conditional Access policy \"all users, all apps: require MFA\".")),
 "mfa.admins_only": (
  ("MFA imposée aux administrateurs seulement", "MFA alleen voor beheerders afgedwongen", "MFA enforced for administrators only"),
  ("Les comptes utilisateurs ordinaires peuvent se connecter avec un simple mot de passe ; ce sont eux que visent l'hameçonnage et la fraude au président.", "Gewone gebruikers kunnen zich met alleen een wachtwoord aanmelden; zij zijn het doelwit van phishing en CEO-fraude.", "Regular users can sign in with a password only; they are the target of phishing and CEO fraud."),
  ("Étendre la stratégie MFA à tous les utilisateurs (exclure uniquement deux comptes de secours).", "Breid het MFA-beleid uit naar alle gebruikers (sluit alleen twee noodaccounts uit).", "Extend the MFA policy to all users (exclude only two break-glass accounts).")),
 "mfa.admin_not_registered": (
  ("%d administrateur(s) sans méthode MFA enregistrée", "%d beheerder(s) zonder geregistreerde MFA-methode", "%d administrator(s) without a registered MFA method"),
  ("Un compte d'administration sans MFA donne le contrôle de tout le tenant à qui obtient son mot de passe.", "Een beheerdersaccount zonder MFA geeft wie het wachtwoord heeft controle over de hele tenant.", "An administrator account without MFA gives control of the whole tenant to whoever gets its password."),
  ("Faire enregistrer une méthode forte (application Authenticator, clé FIDO2) à chaque administrateur, puis exiger la MFA résistante à l'hameçonnage pour les rôles.", "Laat elke beheerder een sterke methode registreren (Authenticator-app, FIDO2-sleutel) en vereis phishingbestendige MFA voor de rollen.", "Have each administrator register a strong method (Authenticator app, FIDO2 key), then require phishing-resistant MFA for roles.")),
 "mfa.not_registered": (
  ("%d utilisateur(s) actif(s) sans méthode MFA enregistrée", "%d actieve gebruiker(s) zonder geregistreerde MFA-methode", "%d enabled user(s) without a registered MFA method"),
  ("Ces comptes ne peuvent pas répondre à une demande MFA ; un attaquant qui a leur mot de passe peut enregistrer sa propre méthode.", "Deze accounts kunnen niet op een MFA-verzoek reageren; een aanvaller met hun wachtwoord kan zijn eigen methode registreren.", "These accounts cannot answer an MFA prompt; an attacker holding their password can register their own method."),
  ("Lancer une campagne d'enregistrement (stratégie d'inscription MFA ou accès conditionnel « enregistrer les informations de sécurité » depuis un lieu de confiance).", "Start een registratiecampagne (MFA-registratiebeleid of voorwaardelijke toegang « beveiligingsgegevens registreren » vanaf een vertrouwde locatie).", "Run a registration campaign (MFA registration policy or Conditional Access \"register security information\" from a trusted location).")),
 "legacy.not_blocked": (
  ("Authentification héritée non bloquée", "Verouderde verificatie niet geblokkeerd", "Legacy authentication not blocked"),
  ("Les protocoles anciens (IMAP, POP, SMTP authentifié, ActiveSync basique) ne savent pas faire de MFA : ils contournent toute protection et servent aux attaques par pulvérisation de mots de passe.", "Oude protocollen (IMAP, POP, geverifieerde SMTP, basis-ActiveSync) ondersteunen geen MFA: ze omzeilen elke bescherming en worden gebruikt bij password spraying.", "Legacy protocols (IMAP, POP, authenticated SMTP, basic ActiveSync) cannot do MFA: they bypass every protection and are used for password spraying."),
  ("Créer une stratégie d'accès conditionnel « tous les utilisateurs, applications clientes Exchange ActiveSync et autres clients : bloquer », ou activer les paramètres de sécurité par défaut.", "Maak een beleid « alle gebruikers, clientapps Exchange ActiveSync en andere clients: blokkeren », of schakel de standaardbeveiligingsinstellingen in.", "Create a Conditional Access policy \"all users, client apps Exchange ActiveSync and other clients: block\", or turn on security defaults.")),
 "ca.report_only": (
  ("%d stratégie(s) d'accès conditionnel en mode rapport seulement", "%d beleid(sregel(s)) voor voorwaardelijke toegang alleen in rapportmodus", "%d Conditional Access policy(ies) in report-only mode"),
  ("Une stratégie en mode rapport n'applique rien : elle donne une fausse impression de protection.", "Een beleid in rapportmodus dwingt niets af: het geeft een vals gevoel van bescherming.", "A report-only policy enforces nothing: it gives a false sense of protection."),
  ("Vérifier l'impact dans les journaux de connexion, puis passer ces stratégies à « Activé ».", "Controleer de impact in de aanmeldlogboeken en zet het beleid daarna op « Aan ».", "Check the impact in the sign-in logs, then switch these policies to \"On\".")),
 "ca.exclusions": (
  ("Exclusions dans la stratégie MFA générale", "Uitzonderingen in het algemene MFA-beleid", "Exclusions in the general MFA policy"),
  ("Les comptes ou groupes exclus échappent à la MFA ; seules deux comptes de secours surveillés devraient l'être.", "Uitgesloten accounts of groepen ontsnappen aan MFA; alleen twee bewaakte noodaccounts zouden dat mogen.", "Excluded accounts or groups escape MFA; only two monitored break-glass accounts should be."),
  ("Relire la liste des exclusions et la limiter aux comptes de secours.", "Herzie de uitsluitingslijst en beperk ze tot de noodaccounts.", "Review the exclusion list and limit it to break-glass accounts.")),
 "role.ga_too_many": (
  ("%d administrateurs généraux (plus de 4)", "%d globale beheerders (meer dan 4)", "%d Global Administrators (more than 4)"),
  ("Chaque administrateur général peut tout faire dans le tenant ; leur nombre multiplie la surface d'attaque.", "Elke globale beheerder kan alles in de tenant; hun aantal vergroot het aanvalsoppervlak.", "Every Global Administrator can do anything in the tenant; their number multiplies the attack surface."),
  ("Réduire à 2 à 4 comptes et attribuer des rôles plus restreints (Exchange, utilisateurs, support).", "Beperk tot 2 à 4 accounts en ken beperktere rollen toe (Exchange, gebruikers, helpdesk).", "Reduce to 2–4 accounts and assign narrower roles (Exchange, users, helpdesk).")),
 "role.ga_single": (
  ("Un seul administrateur général", "Slechts één globale beheerder", "Only one Global Administrator"),
  ("Si ce compte est bloqué ou perdu, plus personne ne peut administrer le tenant.", "Als dit account geblokkeerd raakt of verloren gaat, kan niemand de tenant nog beheren.", "If this account is locked or lost, nobody can administer the tenant any more."),
  ("Créer un second compte, idéalement un compte de secours cloud avec clé FIDO2 conservée au coffre.", "Maak een tweede account aan, bij voorkeur een cloud-noodaccount met een FIDO2-sleutel in de kluis.", "Create a second account, ideally a cloud break-glass account with a FIDO2 key kept in a safe.")),
 "role.guest_admin": (
  ("%d invité(s) titulaire(s) d'un rôle d'administration", "%d gast(en) met een beheerdersrol", "%d guest(s) holding an administrative role"),
  ("Le compte d'un invité est géré par une autre organisation : sa sécurité échappe au client.", "Het account van een gast wordt door een andere organisatie beheerd: de beveiliging ervan ontsnapt aan de klant.", "A guest account is managed by another organisation: its security is outside the customer's control."),
  ("Retirer le rôle, ou créer un compte nominatif dans le tenant pour ce prestataire.", "Verwijder de rol of maak een persoonlijk account in de tenant aan voor deze leverancier.", "Remove the role, or create a named account in the tenant for this provider.")),
 "role.synced_admin": (
  ("%d rôle(s) d'administration détenu(s) par des comptes synchronisés depuis l'AD", "%d beheerdersrol(len) in handen van vanuit AD gesynchroniseerde accounts", "%d administrative role(s) held by accounts synced from AD"),
  ("Une compromission de l'Active Directory local donne alors le contrôle du tenant.", "Een compromittering van de lokale Active Directory geeft dan controle over de tenant.", "A compromise of on-premises Active Directory then gives control of the tenant."),
  ("Utiliser des comptes d'administration cloud seulement (non synchronisés).", "Gebruik cloud-only beheerdersaccounts (niet gesynchroniseerd).", "Use cloud-only (non-synced) administrator accounts.")),
 "mail.forward_external": (
  ("Règle de boîte de réception transférant vers l'extérieur", "Postvakregel die naar buiten doorstuurt", "Inbox rule forwarding outside the organisation"),
  ("Un transfert automatique vers une adresse externe est la signature classique d'une boîte compromise, et une fuite de données personnelles.", "Automatisch doorsturen naar een extern adres is het klassieke teken van een gecompromitteerd postvak en een lek van persoonsgegevens.", "Automatic forwarding to an external address is the classic sign of a compromised mailbox, and a personal-data leak."),
  ("Vérifier avec l'utilisateur, supprimer la règle si elle n'est pas légitime, réinitialiser le mot de passe et révoquer les sessions ; bloquer le transfert externe dans la stratégie anti-courrier indésirable sortante.", "Controleer met de gebruiker, verwijder de regel als ze niet legitiem is, stel het wachtwoord opnieuw in en trek sessies in; blokkeer extern doorsturen in het uitgaande antispambeleid.", "Check with the user, remove the rule if not legitimate, reset the password and revoke sessions; block external forwarding in the outbound anti-spam policy.")),
 "mail.mailbox_forward_external": (
  ("Boîte transférée vers une adresse externe", "Postvak doorgestuurd naar een extern adres", "Mailbox forwarded to an external address"),
  ("Tout le courrier de la boîte part vers l'extérieur (ForwardingSmtpAddress).", "Alle e-mail van het postvak gaat naar buiten (ForwardingSmtpAddress).", "All mail of the mailbox leaves the organisation (ForwardingSmtpAddress)."),
  ("Confirmer la légitimité avec le client ; sinon retirer le transfert (Set-Mailbox -ForwardingSmtpAddress $null).", "Bevestig de legitimiteit met de klant; zo niet, verwijder de doorsturing (Set-Mailbox -ForwardingSmtpAddress $null).", "Confirm legitimacy with the customer; otherwise remove the forwarding (Set-Mailbox -ForwardingSmtpAddress $null).")),
 "share.anyone": (
  ("Liens de partage « Tout le monde » autorisés", "Deelkoppelingen « Iedereen » toegestaan", "\"Anyone\" sharing links allowed"),
  ("SharePoint et OneDrive permettent des liens anonymes : un document transmis par erreur est lisible sans connexion.", "SharePoint en OneDrive staan anonieme koppelingen toe: een per vergissing doorgestuurd document is zonder aanmelding leesbaar.", "SharePoint and OneDrive allow anonymous links: a document shared by mistake can be read without signing in."),
  ("Limiter le partage externe aux « invités nouveaux et existants » (authentifiés), ou imposer une expiration courte aux liens anonymes.", "Beperk extern delen tot « nieuwe en bestaande gasten » (geverifieerd), of leg een korte vervaldatum op voor anonieme koppelingen.", "Limit external sharing to \"new and existing guests\" (authenticated), or enforce a short expiry on anonymous links.")),
 "share.reshare": (
  ("Les invités peuvent repartager le contenu", "Gasten kunnen inhoud opnieuw delen", "Guests can reshare content"),
  ("Un invité peut partager à son tour des documents qu'il ne possède pas.", "Een gast kan op zijn beurt documenten delen die hij niet bezit.", "A guest can in turn share documents they do not own."),
  ("Désactiver « Autoriser les invités à partager des éléments qui ne leur appartiennent pas ».", "Schakel « Gasten toestaan items te delen die ze niet bezitten » uit.", "Turn off \"Allow guests to share items they don't own\".")),
 "guest.invite_everyone": (
  ("Tout le monde peut inviter des comptes externes", "Iedereen kan externe accounts uitnodigen", "Anyone can invite external accounts"),
  ("Les invités eux-mêmes peuvent inviter d'autres personnes : le client perd la maîtrise de qui accède à ses données.", "Gasten zelf kunnen anderen uitnodigen: de klant verliest de controle over wie toegang heeft tot zijn gegevens.", "Guests themselves can invite others: the customer loses control over who accesses its data."),
  ("Restreindre les invitations aux membres (ou aux administrateurs et inviteurs désignés).", "Beperk uitnodigingen tot leden (of beheerders en aangewezen uitnodigers).", "Restrict invitations to members (or administrators and designated inviters).")),
 "guest.stale": (
  ("%d invité(s) sans connexion depuis plus de %d jours", "%d gast(en) zonder aanmelding sinds meer dan %d dagen", "%d guest(s) with no sign-in for more than %d days"),
  ("Des accès externes oubliés restent ouverts sur les équipes, sites et documents.", "Vergeten externe toegangen blijven open op teams, sites en documenten.", "Forgotten external accesses remain open on teams, sites and documents."),
  ("Supprimer les invités inutiles et mettre en place une révision d'accès périodique.", "Verwijder overbodige gasten en stel een periodieke toegangsbeoordeling in.", "Remove unneeded guests and set up a periodic access review.")),
 "app.user_consent": (
  ("Les utilisateurs peuvent consentir seuls aux applications", "Gebruikers kunnen zelf toestemming geven aan toepassingen", "Users can consent to applications on their own"),
  ("Une application malveillante peut obtenir l'accès au courrier et aux fichiers d'un utilisateur par simple clic (hameçonnage par consentement).", "Een kwaadaardige toepassing kan met één klik toegang krijgen tot de e-mail en bestanden van een gebruiker (consent phishing).", "A malicious app can obtain access to a user's mail and files with a single click (consent phishing)."),
  ("Restreindre le consentement aux éditeurs vérifiés et aux autorisations à faible risque, ou l'interdire et activer le flux de demande d'approbation administrateur.", "Beperk toestemming tot geverifieerde uitgevers en machtigingen met laag risico, of verbied het en activeer de goedkeuringsaanvraag voor beheerders.", "Restrict consent to verified publishers and low-risk permissions, or block it and enable the admin consent request workflow.")),
 "app.users_create": (
  ("Les utilisateurs peuvent inscrire des applications", "Gebruikers kunnen toepassingen registreren", "Users can register applications"),
  ("Chaque utilisateur peut créer des inscriptions d'applications, dont les secrets échappent souvent à tout inventaire.", "Elke gebruiker kan app-registraties maken, waarvan de geheimen vaak aan elke inventaris ontsnappen.", "Every user can create app registrations whose secrets often escape any inventory."),
  ("Désactiver « Les utilisateurs peuvent inscrire des applications » et confier ce droit au rôle Développeur d'applications.", "Schakel « Gebruikers kunnen toepassingen registreren » uit en geef dit recht aan de rol Toepassingsontwikkelaar.", "Turn off \"Users can register applications\" and give that right to the Application Developer role.")),
 "users.inactive": (
  ("%d compte(s) actif(s) sans connexion depuis plus de %d jours (%d avec licence)", "%d actieve account(s) zonder aanmelding sinds meer dan %d dagen (%d met licentie)", "%d enabled account(s) with no sign-in for more than %d days (%d licensed)"),
  ("Comptes de personnes parties ou de services oubliés : cibles faciles et licences payées pour rien.", "Accounts van vertrokken personen of vergeten diensten: makkelijke doelwitten en licenties die voor niets betaald worden.", "Accounts of people who left or forgotten services: easy targets and licences paid for nothing."),
  ("Désactiver ou supprimer les comptes inutiles (procédure de départ), convertir en boîte partagée si le courrier doit rester accessible.", "Schakel overbodige accounts uit of verwijder ze (vertrekprocedure); zet om naar een gedeeld postvak als de e-mail toegankelijk moet blijven.", "Disable or delete unneeded accounts (leaver process); convert to a shared mailbox if mail must remain accessible.")),
 "lic.disabled": (
  ("%d compte(s) désactivé(s) conservant une licence", "%d uitgeschakeld(e) account(s) met een licentie", "%d disabled account(s) still holding a licence"),
  ("Des licences restent attribuées à des comptes qui ne peuvent plus se connecter.", "Licenties blijven toegewezen aan accounts die zich niet meer kunnen aanmelden.", "Licences stay assigned to accounts that can no longer sign in."),
  ("Retirer les licences (sauf conservation légale du courrier documentée) et réduire l'abonnement au renouvellement.", "Verwijder de licenties (behalve gedocumenteerde wettelijke bewaring van e-mail) en verminder het abonnement bij verlenging.", "Remove the licences (unless documented legal mail retention) and reduce the subscription at renewal.")),
 "lic.unused": (
  ("%d licence(s) achetée(s) non attribuée(s)", "%d gekochte licentie(s) niet toegewezen", "%d purchased licence(s) not assigned"),
  ("Licences payées qui ne servent à personne.", "Betaalde licenties die door niemand gebruikt worden.", "Licences paid for and used by nobody."),
  ("Ajuster le nombre de licences au prochain renouvellement.", "Pas het aantal licenties aan bij de volgende verlenging.", "Adjust the licence count at the next renewal.")),
}
for code,(f,d,r) in F.items():
  k("faitage.f."+code,*f); k("faitage.d."+code,*d); k("faitage.r."+code,*r)
out = os.path.join(os.path.dirname(__file__), "..", "internal", "loc", "locales")
for i,lang in enumerate(["fr","nl","en"]):
  with open(os.path.join(out, lang+".json"), "w", encoding="utf-8") as fh:
    json.dump({key: v[i] for key,v in sorted(K.items())}, fh, ensure_ascii=False, indent=1); fh.write("\n")
print(len(K), "clés")
