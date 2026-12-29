package langfuseui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func fake(t *testing.T) *httptest.Server {
	logged := false
	mux := http.NewServeMux()
	mux.HandleFunc("/api/auth/csrf", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"csrfToken":"t"}`))
	})
	mux.HandleFunc("/api/auth/callback/credentials", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.Form.Get("csrfToken") != "t" || r.Form.Get("password") != "pw" {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		logged = true
		http.SetCookie(w, &http.Cookie{Name: "s", Value: "1", Path: "/"})
		_, _ = w.Write([]byte(`{}`))
	})
	mux.HandleFunc("/api/auth/session", func(w http.ResponseWriter, _ *http.Request) {
		if !logged {
			_, _ = w.Write([]byte(`{}`))
			return
		}
		_, _ = w.Write([]byte(`{"user":{"organizations":[{"id":"o","projects":[{"id":"p1","name":"a-b"}]}]}}`))
	})
	mux.HandleFunc("/api/trpc/projects.create", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			JSON map[string]string `json:"json"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		if in.JSON["orgId"] != "o" {
			http.Error(w, "bad", http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"result":{"data":{"json":{"id":"p2","name":"` + in.JSON["name"] + `"}}}}`))
	})
	mux.HandleFunc("/api/trpc/projectApiKeys.create", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"result":{"data":{"json":{"publicKey":"pk","secretKey":"sk"}}}}`))
	})
	s := httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return s
}

func TestFlow(t *testing.T) {
	ctx := context.Background()
	s := fake(t)

	bad, _ := New(s.URL, "u", "wrong")
	if err := bad.Login(ctx); err == nil {
		t.Fatal("wrong password must fail")
	}

	c, _ := New(s.URL, "u", "pw")
	if err := c.Login(ctx); err != nil {
		t.Fatal(err)
	}
	p, err := c.FindProject(ctx, "o", "a-b")
	if err != nil || p == nil || p.ID != "p1" {
		t.Fatalf("find: %v %v", p, err)
	}
	if p, _ := c.FindProject(ctx, "o", "missing"); p != nil {
		t.Fatal("unexpected project")
	}
	if p, _ := c.FindProject(ctx, "other", "a-b"); p != nil {
		t.Fatal("other org must not match")
	}
	np, err := c.CreateProject(ctx, "o", "new-one")
	if err != nil || np.ID != "p2" {
		t.Fatalf("create: %v %v", np, err)
	}
	k, err := c.CreateAPIKey(ctx, np.ID)
	if err != nil || k.PublicKey != "pk" || k.SecretKey != "sk" {
		t.Fatalf("key: %v %v", k, err)
	}
}

func TestSecureCookiesOverHTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/set" {
			http.SetCookie(w, &http.Cookie{Name: "__Secure-x", Value: "1", Path: "/", Secure: true})
			return
		}
		if _, err := r.Cookie("__Secure-x"); err != nil {
			http.Error(w, "missing cookie", http.StatusBadRequest)
		}
	}))
	defer srv.Close()
	c, err := New(srv.URL, "a@b.c", "p")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.do(context.Background(), http.MethodGet, "/set", nil, "", nil); err != nil {
		t.Fatal(err)
	}
	if err := c.do(context.Background(), http.MethodGet, "/check", nil, "", nil); err != nil {
		t.Fatalf("secure cookie not resent: %v", err)
	}
}
