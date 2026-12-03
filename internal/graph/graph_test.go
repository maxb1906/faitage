package graph

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func noSleep(context.Context, time.Duration) error { return nil }

func TestAllPagingAndRetry(t *testing.T) {
	calls := 0
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer tok" {
			t.Errorf("requête %s %q", r.Method, r.Header.Get("Authorization"))
		}
		switch {
		case r.URL.Path == "/v1.0/users" && calls == 1:
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
		case r.URL.Path == "/v1.0/users":
			_, _ = fmt.Fprintf(w, `{"value":[{"id":"1"},{"id":"2"}],"@odata.nextLink":"%s/v1.0/next"}`, srv.URL)
		case r.URL.Path == "/v1.0/next":
			_, _ = fmt.Fprint(w, `{"value":[{"id":"3"}]}`)
		}
	}))
	defer srv.Close()
	c := &Client{Base: srv.URL + "/v1.0", Token: "tok", Sleep: noSleep}
	got, err := All[struct{ ID string }](context.Background(), c, "users")
	if err != nil || len(got) != 3 || got[2].ID != "3" {
		t.Fatalf("%v %v", got, err)
	}
	if calls != 3 {
		t.Errorf("appels : %d", calls)
	}
}

func TestErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = fmt.Fprint(w, `{"error":{"code":"Authorization_RequestDenied","message":"Insufficient privileges"}}`)
	}))
	defer srv.Close()
	c := &Client{Base: srv.URL, Token: "x", Sleep: noSleep}
	var v any
	err := c.Get(context.Background(), "x", &v)
	if Status(err) != 403 || !strings.Contains(err.Error(), "Insufficient") {
		t.Fatal(err)
	}
}

func TestRetryAfter(t *testing.T) {
	if retryAfter("120", 0) != 30*time.Second || retryAfter("2", 0) != 2*time.Second || retryAfter("", 2) != 4*time.Second {
		t.Fatal("retryAfter")
	}
}

func TestDeviceCode(t *testing.T) {
	polls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		switch {
		case strings.HasSuffix(r.URL.Path, "/contoso.be/oauth2/v2.0/devicecode"):
			if !strings.Contains(r.Form.Get("scope"), "https://graph.microsoft.com/Policy.Read.All") || r.Form.Get("client_id") != DefaultClientID {
				t.Errorf("form %v", r.Form)
			}
			_, _ = fmt.Fprint(w, `{"device_code":"DC","user_code":"ABCD","verification_uri":"https://microsoft.com/devicelogin","expires_in":900,"interval":1}`)
		case strings.HasSuffix(r.URL.Path, "/token"):
			polls++
			if r.Form.Get("device_code") != "DC" {
				t.Error("device_code")
			}
			if polls < 3 {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = fmt.Fprint(w, `{"error":"authorization_pending"}`)
				return
			}
			_, _ = fmt.Fprint(w, `{"access_token":"TOKEN","expires_in":3600}`)
		}
	}))
	defer srv.Close()
	a := &Auth{Authority: srv.URL, Tenant: "contoso.be", Sleep: noSleep}
	dc, err := a.Start(context.Background())
	if err != nil || dc.UserCode != "ABCD" {
		t.Fatal(dc, err)
	}
	tok, err := a.Wait(context.Background(), dc)
	if err != nil || tok != "TOKEN" || polls != 3 {
		t.Fatal(tok, err, polls)
	}
}

func TestDeviceCodeDeclined(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = fmt.Fprint(w, `{"error":"authorization_declined"}`)
	}))
	defer srv.Close()
	a := &Auth{Authority: srv.URL, Sleep: noSleep}
	if _, err := a.Wait(context.Background(), &DeviceCode{DeviceCode: "x", Interval: 1}); err == nil || !strings.Contains(err.Error(), "declined") {
		t.Fatal(err)
	}
}
