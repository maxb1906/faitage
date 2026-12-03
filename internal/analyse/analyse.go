// Package analyse évalue un relevé de tenant et remplit le rapport :
// constats, lacunes et sections. Pur, sans réseau, testé sur testdata.
package analyse

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/maxb1906/faitage/internal/snapshot"
	"github.com/maxb1906/socle/v2/report"
)

// T traduit une clé du catalogue (Localizer.T).
type T func(key string, args ...any) string

// Modèles de rôles Entra ID (templateId, identiques dans tous les tenants).
const (
	RoleGlobalAdmin = "62e90394-69f5-4237-9190-012177145e10"
)

// PrivilegedRoles sont les rôles d'administration à forte portée.
var PrivilegedRoles = map[string]bool{
	RoleGlobalAdmin:                        true, // Administrateur général
	"e8611ab8-c189-46e8-94e1-60213ab1f814": true, // Administrateur de rôle privilégié
	"194ae4cb-b126-40b2-bd5b-6091b380977d": true, // Administrateur de la sécurité
	"29232cdf-9323-42fd-ade2-1d097af3e4de": true, // Administrateur Exchange
	"f28a1f50-f6e7-4571-818b-6a12f2af6b6c": true, // Administrateur SharePoint
	"fe930be7-5e62-47db-91af-98c3a49a38b1": true, // Administrateur d'utilisateurs
	"9b895d92-2cd3-44c7-9d02-a6ac2d5ea5c3": true, // Administrateur d'applications
	"158c047a-c907-4556-b7ef-446551a6b5f7": true, // Administrateur d'applications cloud
	"c4e39bd9-1100-46d3-8c65-fb160da0071f": true, // Administrateur d'authentification
	"7be44c8a-adaf-4e2a-84d6-ab2649e08a13": true, // Administrateur d'authentification privilégié
	"b1be1c3e-b65d-4f19-8427-f6fa0d97feb9": true, // Administrateur de l'accès conditionnel
	"3a2c62db-5318-420d-8d74-23affee5d9d5": true, // Administrateur Intune
	"729827e3-9c14-49f7-bb1b-9608f156bbb8": true, // Administrateur du support technique
	"966707d0-3269-4727-9be2-8c3a10f19b9d": true, // Administrateur de mots de passe
	"b0f54661-2d74-4c50-afa3-1ec803f12efe": true, // Administrateur de facturation
}

// Seuils.
const (
	InactiveDays   = 90
	GuestStaleDays = 90
	MaxRows        = 200
	maxSubjects    = 5
)

// Analyse remplit r à partir du relevé s.
func Analyse(r *report.Report, s *snapshot.Snapshot, t T, now time.Time) {
	a := &analyser{r: r, s: s, t: t, now: now, users: map[string]snapshot.User{}, reg: map[string]snapshot.Registration{}}
	for _, u := range s.Users {
		a.users[u.ID] = u
	}
	for _, g := range s.Registrations {
		a.reg[g.ID] = g
	}
	a.gaps()
	a.mfa()
	a.legacy()
	a.ca()
	a.roles()
	a.mail()
	a.sharing()
	a.guests()
	a.apps()
	a.inactive()
	a.licenses()
	a.sections()
}

type analyser struct {
	r     *report.Report
	s     *snapshot.Snapshot
	t     T
	now   time.Time
	users map[string]snapshot.User
	reg   map[string]snapshot.Registration
}

func (a *analyser) add(code string, sev report.Severity, subject string, evidence map[string]string, args ...any) {
	a.r.Add(report.Finding{Code: "faitage." + code, Severity: sev, Title: a.t("faitage.f."+code, args...),
		Detail: a.t("faitage.d." + code), Remediation: a.t("faitage.r." + code), Subject: subject, Evidence: evidence, Source: "graph"})
}

func subjects(list []string) string {
	sort.Strings(list)
	if len(list) > maxSubjects {
		return strings.Join(list[:maxSubjects], ", ") + ", …"
	}
	return strings.Join(list, ", ")
}

func has(list []string, v string) bool {
	for _, x := range list {
		if strings.EqualFold(x, v) {
			return true
		}
	}
	return false
}

func (a *analyser) gaps() {
	for _, g := range a.s.Gaps {
		a.r.AddLimit(a.t("faitage.gap."+g.Area) + " — " + a.t("faitage.reason."+g.Reason))
	}
}

// enabledCA renvoie les stratégies appliquées (pas en mode rapport).
func (a *analyser) enabledCA() []snapshot.CAPolicy {
	var out []snapshot.CAPolicy
	for _, p := range a.s.CAPolicies {
		if p.State == "enabled" {
			out = append(out, p)
		}
	}
	return out
}

func requiresMFA(p snapshot.CAPolicy) bool {
	return p.Grant != nil && (has(p.Grant.BuiltIn, "mfa") || p.Grant.AuthStrength != nil)
}

func allUsersAllApps(p snapshot.CAPolicy) bool {
	return has(p.Conditions.Users.IncludeUsers, "All") && has(p.Conditions.Applications.IncludeApplications, "All")
}

func (a *analyser) securityDefaults() bool {
	return a.s.SecurityDefaults != nil && *a.s.SecurityDefaults
}

// mfaState : 2 MFA imposée à tous, 1 aux administrateurs seulement, 0 aucune ; -1 non évaluable.
func (a *analyser) mfaState() int {
	if a.securityDefaults() {
		return 2
	}
	if !a.s.CAAvailable {
		if a.s.SecurityDefaults == nil {
			return -1
		}
		return 0
	}
	state := 0
	for _, p := range a.enabledCA() {
		if !requiresMFA(p) {
			continue
		}
		if allUsersAllApps(p) {
			return 2
		}
		if has(p.Conditions.Users.IncludeRoles, RoleGlobalAdmin) {
			state = 1
		}
	}
	return state
}

func (a *analyser) isAdmin(id string) bool {
	if g, ok := a.reg[id]; ok && g.IsAdmin {
		return true
	}
	for _, ra := range a.s.Roles {
		if ra.PrincipalID == id && PrivilegedRoles[ra.RoleTemplate] {
			return true
		}
	}
	return false
}

func (a *analyser) mfa() {
	switch a.mfaState() {
	case 0:
		a.add("mfa.not_enforced", report.SevCritical, "", nil)
	case 1:
		a.add("mfa.admins_only", report.SevProblem, "", nil)
	}
	if !a.s.RegistrationsAvailable {
		return
	}
	var users, admins []string
	for _, g := range a.s.Registrations {
		u, ok := a.users[g.ID]
		if ok && (!u.Enabled || u.Guest()) {
			continue
		}
		if g.IsMfaRegistered {
			continue
		}
		if a.isAdmin(g.ID) {
			admins = append(admins, g.UPN)
		} else {
			users = append(users, g.UPN)
		}
	}
	if len(admins) > 0 {
		a.add("mfa.admin_not_registered", report.SevCritical, subjects(admins), map[string]string{"count": strconv.Itoa(len(admins))}, len(admins))
	}
	if len(users) > 0 {
		a.add("mfa.not_registered", report.SevProblem, subjects(users), map[string]string{"count": strconv.Itoa(len(users))}, len(users))
	}
}

func (a *analyser) legacy() {
	if a.securityDefaults() {
		return
	}
	if !a.s.CAAvailable {
		return
	}
	for _, p := range a.enabledCA() {
		ca := p.Conditions.ClientAppTypes
		if p.Grant != nil && has(p.Grant.BuiltIn, "block") && (has(ca, "exchangeActiveSync") || has(ca, "other")) &&
			has(p.Conditions.Users.IncludeUsers, "All") {
			return
		}
	}
	a.add("legacy.not_blocked", report.SevProblem, "", nil)
}

func (a *analyser) ca() {
	var report_ []string
	var excl []string
	for _, p := range a.s.CAPolicies {
		if p.State == "enabledForReportingButNotEnforced" {
			report_ = append(report_, p.DisplayName)
		}
		if p.State == "enabled" && requiresMFA(p) && allUsersAllApps(p) && len(p.Conditions.Users.ExcludeUsers)+len(p.Conditions.Users.ExcludeGroups) > 0 {
			excl = append(excl, p.DisplayName)
		}
	}
	if len(report_) > 0 {
		a.add("ca.report_only", report.SevWarning, subjects(report_), nil, len(report_))
	}
	if len(excl) > 0 {
		a.add("ca.exclusions", report.SevInfo, subjects(excl), nil)
	}
}

func (a *analyser) roles() {
	if !a.s.RolesAvailable {
		return
	}
	ga := map[string]string{}
	var guestAdmins, synced []string
	for _, ra := range a.s.Roles {
		name := ra.PrincipalUPN
		if name == "" {
			name = ra.PrincipalName
		}
		if ra.RoleTemplate == RoleGlobalAdmin && ra.PrincipalType == "user" {
			ga[ra.PrincipalID] = name
		}
		if !PrivilegedRoles[ra.RoleTemplate] {
			continue
		}
		u, ok := a.users[ra.PrincipalID]
		if !ok {
			continue
		}
		if u.Guest() || strings.Contains(u.UPN, "#EXT#") {
			guestAdmins = append(guestAdmins, name+" ("+ra.Role+")")
		}
		if u.OnPremSync {
			synced = append(synced, name+" ("+ra.Role+")")
		}
	}
	names := make([]string, 0, len(ga))
	for _, n := range ga {
		names = append(names, n)
	}
	switch n := len(ga); {
	case n > 4:
		a.add("role.ga_too_many", report.SevProblem, subjects(names), map[string]string{"count": strconv.Itoa(n)}, n)
	case n == 1:
		a.add("role.ga_single", report.SevWarning, subjects(names), nil)
	}
	if len(guestAdmins) > 0 {
		a.add("role.guest_admin", report.SevCritical, subjects(guestAdmins), nil, len(guestAdmins))
	}
	if len(synced) > 0 {
		a.add("role.synced_admin", report.SevWarning, subjects(synced), nil, len(synced))
	}
}

func (a *analyser) mail() {
	if !a.s.ForwardsChecked {
		return
	}
	for _, f := range a.s.Forwards {
		if !f.Enabled || !a.s.IsExternal(f.Target) {
			continue
		}
		subj := f.Mailbox + " → " + f.Target
		if f.Rule != "" {
			subj += " (" + f.Rule + ")"
		}
		code := "mail.forward_external"
		if f.Source == "mailbox" {
			code = "mail.mailbox_forward_external"
		}
		a.add(code, report.SevProblem, subj, map[string]string{"mailbox": f.Mailbox, "target": f.Target})
	}
}

func (a *analyser) sharing() {
	sp := a.s.SharePoint
	if sp == nil {
		return
	}
	if sp.SharingCapability == "externalUserAndGuestSharing" {
		a.add("share.anyone", report.SevWarning, "", map[string]string{"sharingCapability": sp.SharingCapability})
	}
	if sp.ResharingByExternalUsers != nil && *sp.ResharingByExternalUsers {
		a.add("share.reshare", report.SevWarning, "", nil)
	}
}

func (a *analyser) daysSince(t *time.Time) int {
	if t == nil {
		return -1
	}
	return int(a.now.Sub(*t).Hours() / 24)
}

func (a *analyser) guests() {
	if az := a.s.Authorization; az != nil && az.AllowInvitesFrom == "everyone" {
		a.add("guest.invite_everyone", report.SevWarning, "", nil)
	}
	if !a.s.SignInData {
		return
	}
	var stale []string
	for _, u := range a.s.Users {
		if !u.Guest() || !u.Enabled {
			continue
		}
		last := a.daysSince(u.LastActivity())
		created := a.daysSince(u.Created)
		if last > GuestStaleDays || (last < 0 && created > 30) {
			stale = append(stale, u.UPN)
		}
	}
	if len(stale) > 0 {
		a.add("guest.stale", report.SevWarning, subjects(stale), map[string]string{"count": strconv.Itoa(len(stale))}, len(stale), GuestStaleDays)
	}
}

func (a *analyser) apps() {
	az := a.s.Authorization
	if az == nil {
		return
	}
	for _, p := range az.DefaultUserRole.GrantPolicies {
		if strings.HasSuffix(strings.ToLower(p), "microsoft-user-default-legacy") {
			a.add("app.user_consent", report.SevProblem, "", map[string]string{"policy": p})
			break
		}
	}
	if az.DefaultUserRole.AllowedToCreateApps {
		a.add("app.users_create", report.SevWarning, "", nil)
	}
}

func (a *analyser) inactive() {
	if !a.s.SignInData {
		return
	}
	var list []string
	licensed := 0
	for _, u := range a.s.Users {
		if u.Guest() || !u.Enabled {
			continue
		}
		last := a.daysSince(u.LastActivity())
		created := a.daysSince(u.Created)
		if last > InactiveDays || (last < 0 && created > InactiveDays) {
			list = append(list, u.UPN)
			if len(u.Licenses) > 0 {
				licensed++
			}
		}
	}
	if len(list) > 0 {
		a.add("users.inactive", report.SevWarning, subjects(list), map[string]string{"count": strconv.Itoa(len(list)), "licensed": strconv.Itoa(licensed)}, len(list), InactiveDays, licensed)
	}
}

func (a *analyser) licenses() {
	var disabled []string
	for _, u := range a.s.Users {
		if !u.Enabled && len(u.Licenses) > 0 {
			disabled = append(disabled, u.UPN)
		}
	}
	if len(disabled) > 0 {
		a.add("lic.disabled", report.SevWarning, subjects(disabled), map[string]string{"count": strconv.Itoa(len(disabled))}, len(disabled))
	}
	var unused []string
	total := 0
	for _, k := range a.s.SKUs {
		if k.CapabilityStatus != "" && k.CapabilityStatus != "Enabled" {
			continue
		}
		if n := k.PrepaidUnits.Enabled - k.ConsumedUnits; n > 0 && k.PrepaidUnits.Enabled < 10000 {
			unused = append(unused, fmt.Sprintf("%s ×%d", k.SkuPartNumber, n))
			total += n
		}
	}
	if total > 0 {
		a.add("lic.unused", report.SevInfo, subjects(unused), map[string]string{"count": strconv.Itoa(total)}, total)
	}
}

func date(t *time.Time) string {
	if t == nil {
		return "—"
	}
	return t.Format("2006-01-02")
}

func yes(t T, b bool) string {
	if b {
		return t("faitage.yes")
	}
	return t("faitage.no")
}

func (a *analyser) sections() {
	t, s := a.t, a.s
	members, guests, enabled := 0, 0, 0
	for _, u := range s.Users {
		if u.Guest() {
			guests++
		} else {
			members++
		}
		if u.Enabled {
			enabled++
		}
	}
	sd := "—"
	if s.SecurityDefaults != nil {
		sd = yes(t, *s.SecurityDefaults)
	}
	mfa := map[int]string{-1: "—", 0: t("faitage.mfa.none"), 1: t("faitage.mfa.admins"), 2: t("faitage.mfa.all")}[a.mfaState()]
	a.r.AddSection(report.Section{ID: "tenant", Title: t("faitage.s.tenant"), KV: [][2]string{
		{t("faitage.k.tenant"), strings.TrimSpace(s.Tenant.Name + " " + s.Tenant.ID)},
		{t("faitage.k.collected"), s.Collected.Format("2006-01-02 15:04 MST")},
		{t("faitage.k.domains"), strings.Join(s.Tenant.Domains, ", ")},
		{t("faitage.k.members"), strconv.Itoa(members)},
		{t("faitage.k.guests"), strconv.Itoa(guests)},
		{t("faitage.k.enabled"), strconv.Itoa(enabled)},
		{t("faitage.k.secdefaults"), sd},
		{t("faitage.k.capolicies"), strconv.Itoa(len(s.CAPolicies))},
		{t("faitage.k.mfa"), mfa},
	}})
	if s.RolesAvailable {
		tab := report.Table{Columns: []string{t("faitage.c.role"), t("faitage.c.principal"), t("faitage.c.type"), t("faitage.c.mfa")}}
		rs := append([]snapshot.RoleAssignment(nil), s.Roles...)
		sort.SliceStable(rs, func(i, j int) bool { return rs[i].Role < rs[j].Role })
		for _, ra := range rs {
			if !PrivilegedRoles[ra.RoleTemplate] {
				continue
			}
			name := ra.PrincipalUPN
			if name == "" {
				name = ra.PrincipalName
			}
			m := "—"
			if g, ok := a.reg[ra.PrincipalID]; ok {
				m = yes(t, g.IsMfaRegistered)
			}
			tab.Rows = append(tab.Rows, []string{ra.Role, name, ra.PrincipalType, m})
		}
		a.r.AddSection(report.Section{ID: "admins", Title: t("faitage.s.admins"), Tables: []report.Table{tab}})
	}
	if s.RegistrationsAvailable {
		tab := report.Table{Columns: []string{t("faitage.c.user"), t("faitage.c.methods"), t("faitage.c.lastsignin")}}
		for _, g := range s.Registrations {
			u, ok := a.users[g.ID]
			if g.IsMfaRegistered || (ok && (!u.Enabled || u.Guest())) || len(tab.Rows) >= MaxRows {
				continue
			}
			tab.Rows = append(tab.Rows, []string{g.UPN, strings.Join(g.Methods, ", "), date(u.LastActivity())})
		}
		a.r.AddSection(report.Section{ID: "nomfa", Title: t("faitage.s.nomfa"), Tables: []report.Table{tab}})
	}
	if s.CAAvailable {
		tab := report.Table{Columns: []string{t("faitage.c.policy"), t("faitage.c.state"), t("faitage.c.grant")}}
		for _, p := range s.CAPolicies {
			g := ""
			if p.Grant != nil {
				g = strings.Join(p.Grant.BuiltIn, " "+p.Grant.Operator+" ")
				if p.Grant.AuthStrength != nil {
					g = strings.TrimSpace(g + " " + p.Grant.AuthStrength.DisplayName)
				}
			}
			tab.Rows = append(tab.Rows, []string{p.DisplayName, p.State, g})
		}
		a.r.AddSection(report.Section{ID: "ca", Title: t("faitage.s.ca"), Tables: []report.Table{tab}})
	}
	if len(s.SKUs) > 0 {
		tab := report.Table{Columns: []string{t("faitage.c.sku"), t("faitage.c.bought"), t("faitage.c.used"), t("faitage.c.state")}}
		for _, k := range s.SKUs {
			tab.Rows = append(tab.Rows, []string{k.SkuPartNumber, strconv.Itoa(k.PrepaidUnits.Enabled), strconv.Itoa(k.ConsumedUnits), k.CapabilityStatus})
		}
		a.r.AddSection(report.Section{ID: "skus", Title: t("faitage.s.skus"), Tables: []report.Table{tab}})
	}
	if s.ForwardsChecked {
		tab := report.Table{Columns: []string{t("faitage.c.mailbox"), t("faitage.c.rule"), t("faitage.c.target"), t("faitage.c.external")}}
		for _, f := range s.Forwards {
			tab.Rows = append(tab.Rows, []string{f.Mailbox, f.Rule, f.Target, yes(t, s.IsExternal(f.Target))})
		}
		a.r.AddSection(report.Section{ID: "forwards", Title: t("faitage.s.forwards"), Tables: []report.Table{tab}})
	}
}
