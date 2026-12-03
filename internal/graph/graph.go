// Package graph est un client minimal de Microsoft Graph en lecture seule :
// authentification par code d'appareil (jeton gardé en mémoire), requêtes
// GET paginées, reprise sur limitation de débit (429, Retry-After).
// Aucune requête autre que GET n'est envoyée à Graph.
package graph

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Points d'accès par défaut (cloud public).
const (
	DefaultGraph     = "https://graph.microsoft.com/v1.0"
	DefaultAuthority = "https://login.microsoftonline.com"
	// DefaultClientID est le client public « Microsoft Graph Command Line
	// Tools » (application Microsoft multi-tenant) ; le consentement d'un
	// administrateur du tenant est nécessaire pour les étendues *.Read.All.
	DefaultClientID = "14d82eec-204b-4c2f-b7e8-296a70dab67e"
)

// Scopes sont les étendues déléguées demandées : uniquement en lecture.
var Scopes = []string{
	"User.Read.All", "Directory.Read.All", "Policy.Read.All", "AuditLog.Read.All",
	"Reports.Read.All", "RoleManagement.Read.Directory", "SharePointTenantSettings.Read.All",
	"Organization.Read.All",
}

// Client interroge Graph avec un jeton porteur.
type Client struct {
	Base  string // DefaultGraph si vide
	Token string
	HTTP  *http.Client
	// MaxRetries : reprises sur 429/503/504 (défaut 4).
	MaxRetries int
	// Sleep remplace l'attente (tests).
	Sleep func(ctx context.Context, d time.Duration) error
}

// Error est une réponse d'erreur de Graph.
type Error struct {
	Status  int
	Code    string
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("graph: HTTP %d %s: %s", e.Status, e.Code, e.Message)
}

// Status renvoie le code HTTP d'une erreur Graph (0 sinon).
func Status(err error) int {
	var ge *Error
	if errors.As(err, &ge) {
		return ge.Status
	}
	return 0
}

func (c *Client) http() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 60 * time.Second}
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// Get lit path (relatif à Base, ou URL absolue de pagination) dans v.
func (c *Client) Get(ctx context.Context, path string, v any) error {
	u := path
	if !strings.HasPrefix(path, "https://") && !strings.HasPrefix(path, "http://") {
		base := c.Base
		if base == "" {
			base = DefaultGraph
		}
		u = strings.TrimRight(base, "/") + "/" + strings.TrimLeft(path, "/")
	}
	max := c.MaxRetries
	if max == 0 {
		max = 4
	}
	sleep := c.Sleep
	if sleep == nil {
		sleep = sleepCtx
	}
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.Token)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("ConsistencyLevel", "eventual")
		resp, err := c.http().Do(req)
		if err != nil {
			return err
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
		_ = resp.Body.Close()
		if err != nil {
			return err
		}
		if resp.StatusCode == http.StatusOK {
			return json.Unmarshal(body, v)
		}
		retryable := resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable || resp.StatusCode == http.StatusGatewayTimeout
		if retryable && attempt < max {
			wait := retryAfter(resp.Header.Get("Retry-After"), attempt)
			if err := sleep(ctx, wait); err != nil {
				return err
			}
			continue
		}
		return parseError(resp.StatusCode, body)
	}
}

func retryAfter(h string, attempt int) time.Duration {
	if s, err := strconv.Atoi(strings.TrimSpace(h)); err == nil && s >= 0 {
		d := time.Duration(s) * time.Second
		if d > 30*time.Second {
			d = 30 * time.Second
		}
		return d
	}
	return time.Duration(1<<attempt) * time.Second
}

func parseError(status int, body []byte) error {
	var e struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(body, &e)
	msg := e.Error.Message
	if msg == "" {
		msg = strings.TrimSpace(string(body))
		if len(msg) > 200 {
			msg = msg[:200]
		}
	}
	return &Error{Status: status, Code: e.Error.Code, Message: msg}
}

// All lit toutes les pages d'une collection Graph.
func All[T any](ctx context.Context, c *Client, path string) ([]T, error) {
	var out []T
	next := path
	for pages := 0; next != "" && pages < 1000; pages++ {
		var page struct {
			Value    []T    `json:"value"`
			NextLink string `json:"@odata.nextLink"`
		}
		if err := c.Get(ctx, next, &page); err != nil {
			return out, err
		}
		out = append(out, page.Value...)
		next = page.NextLink
	}
	return out, nil
}

// DeviceCode est la réponse du point devicecode.
type DeviceCode struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
	Message         string `json:"message"`
}

// Auth obtient un jeton par code d'appareil.
type Auth struct {
	Authority string // DefaultAuthority si vide
	Tenant    string // « organizations » si vide
	ClientID  string // DefaultClientID si vide
	Scopes    []string
	HTTP      *http.Client
	Sleep     func(ctx context.Context, d time.Duration) error
}

func (a *Auth) endpoint(name string) string {
	auth := a.Authority
	if auth == "" {
		auth = DefaultAuthority
	}
	tenant := a.Tenant
	if tenant == "" {
		tenant = "organizations"
	}
	return strings.TrimRight(auth, "/") + "/" + url.PathEscape(tenant) + "/oauth2/v2.0/" + name
}

func (a *Auth) scope() string {
	sc := a.Scopes
	if len(sc) == 0 {
		sc = Scopes
	}
	parts := make([]string, len(sc))
	for i, s := range sc {
		parts[i] = "https://graph.microsoft.com/" + s
	}
	return strings.Join(parts, " ")
}

func (a *Auth) clientID() string {
	if a.ClientID == "" {
		return DefaultClientID
	}
	return a.ClientID
}

func (a *Auth) post(ctx context.Context, endpoint string, form url.Values, v any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	hc := a.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return resp.StatusCode, err
	}
	return resp.StatusCode, json.Unmarshal(body, v)
}

// Start demande un code d'appareil.
func (a *Auth) Start(ctx context.Context) (*DeviceCode, error) {
	var dc DeviceCode
	var e oauthError
	form := url.Values{"client_id": {a.clientID()}, "scope": {a.scope()}}
	status, err := a.post(ctx, a.endpoint("devicecode"), form, &rawBoth{&dc, &e})
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK || dc.DeviceCode == "" {
		return nil, fmt.Errorf("devicecode: HTTP %d %s %s", status, e.Error, e.Description)
	}
	if dc.Interval <= 0 {
		dc.Interval = 5
	}
	return &dc, nil
}

type oauthError struct {
	Error       string `json:"error"`
	Description string `json:"error_description"`
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
}

// rawBoth décode la même réponse dans deux structures.
type rawBoth struct{ a, b any }

func (r *rawBoth) UnmarshalJSON(b []byte) error {
	if err := json.Unmarshal(b, r.a); err != nil {
		return err
	}
	return json.Unmarshal(b, r.b)
}

// ErrDeclined signale un refus ou une expiration de la connexion.
var ErrDeclined = errors.New("connexion refusée ou expirée")

// Wait attend que l'utilisateur ait saisi le code et renvoie le jeton d'accès.
func (a *Auth) Wait(ctx context.Context, dc *DeviceCode) (string, error) {
	sleep := a.Sleep
	if sleep == nil {
		sleep = sleepCtx
	}
	interval := time.Duration(dc.Interval) * time.Second
	deadline := time.Now().Add(time.Duration(dc.ExpiresIn) * time.Second)
	if dc.ExpiresIn <= 0 {
		deadline = time.Now().Add(15 * time.Minute)
	}
	form := url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:device_code"}, "client_id": {a.clientID()}, "device_code": {dc.DeviceCode}}
	for polls := 0; polls < 1000; polls++ {
		if err := sleep(ctx, interval); err != nil {
			return "", err
		}
		var tr tokenResponse
		var e oauthError
		status, err := a.post(ctx, a.endpoint("token"), form, &rawBoth{&tr, &e})
		if err != nil {
			return "", err
		}
		if status == http.StatusOK && tr.AccessToken != "" {
			return tr.AccessToken, nil
		}
		switch e.Error {
		case "authorization_pending":
		case "slow_down":
			interval += 5 * time.Second
		case "authorization_declined", "expired_token", "bad_verification_code":
			return "", fmt.Errorf("%w: %s", ErrDeclined, e.Error)
		default:
			return "", fmt.Errorf("token: HTTP %d %s %s", status, e.Error, e.Description)
		}
		if time.Now().After(deadline) {
			return "", ErrDeclined
		}
	}
	return "", ErrDeclined
}
