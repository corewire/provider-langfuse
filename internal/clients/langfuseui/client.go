// Package langfuseui drives the Langfuse web app as a credentials user, the way the UI does.
package langfuseui

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"
)

// secureJar treats every URL as https so Secure session cookies work over in-cluster http.
type secureJar struct{ http.CookieJar }

func asHTTPS(u *url.URL) *url.URL {
	c := *u
	c.Scheme = "https"
	return &c
}

func (j secureJar) SetCookies(u *url.URL, cs []*http.Cookie) { j.CookieJar.SetCookies(asHTTPS(u), cs) }

func (j secureJar) Cookies(u *url.URL) []*http.Cookie { return j.CookieJar.Cookies(asHTTPS(u)) }

// Project is a Langfuse project as listed in the user session.
type Project struct {
	ID    string
	Name  string
	OrgID string
}

// APIKey is a project API key pair; SecretKey is only returned on creation.
type APIKey struct {
	PublicKey string
	SecretKey string
}

// Client is a logged-in session against one Langfuse host.
type Client struct {
	host, email, password string
	http                  *http.Client
}

// New returns a client that has not logged in yet.
func New(host, email, password string) (*Client, error) {
	inner, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	jar := secureJar{inner}
	return &Client{
		host:     strings.TrimRight(host, "/"),
		email:    email,
		password: password,
		http:     &http.Client{Jar: jar, Timeout: 30 * time.Second},
	}, nil
}

// Login starts a session with the credentials provider.
func (c *Client) Login(ctx context.Context) error {
	var csrf struct {
		Token string `json:"csrfToken"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/auth/csrf", nil, "", &csrf); err != nil {
		return fmt.Errorf("get csrf token: %w", err)
	}
	form := url.Values{
		"csrfToken": {csrf.Token},
		"email":     {c.email},
		"password":  {c.password},
		"json":      {"true"},
	}
	if err := c.do(ctx, http.MethodPost, "/api/auth/callback/credentials", strings.NewReader(form.Encode()), "application/x-www-form-urlencoded", nil); err != nil {
		return fmt.Errorf("login: %w", err)
	}
	var s session
	if err := c.do(ctx, http.MethodGet, "/api/auth/session", nil, "", &s); err != nil {
		return fmt.Errorf("get session: %w", err)
	}
	if s.User == nil {
		return fmt.Errorf("login rejected for %s", c.email)
	}
	return nil
}

type session struct {
	User *struct {
		Organizations []struct {
			ID       string `json:"id"`
			Projects []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"projects"`
		} `json:"organizations"`
	} `json:"user"`
}

// FindProject returns the project with the given name in the organization, or nil.
func (c *Client) FindProject(ctx context.Context, orgID, name string) (*Project, error) {
	var s session
	if err := c.call(ctx, http.MethodGet, "/api/auth/session", nil, &s); err != nil {
		return nil, err
	}
	if s.User == nil {
		return nil, fmt.Errorf("no session user")
	}
	for _, o := range s.User.Organizations {
		if o.ID != orgID {
			continue
		}
		for _, p := range o.Projects {
			if p.Name == name {
				return &Project{ID: p.ID, Name: p.Name, OrgID: orgID}, nil
			}
		}
	}
	return nil, nil
}

// CreateProject creates a project.
func (c *Client) CreateProject(ctx context.Context, orgID, name string) (*Project, error) {
	var out struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := c.trpc(ctx, "projects.create", map[string]string{"name": name, "orgId": orgID}, &out); err != nil {
		return nil, err
	}
	return &Project{ID: out.ID, Name: out.Name, OrgID: orgID}, nil
}

// CreateAPIKey creates a project API key pair.
func (c *Client) CreateAPIKey(ctx context.Context, projectID string) (*APIKey, error) {
	var out struct {
		PublicKey string `json:"publicKey"`
		SecretKey string `json:"secretKey"`
	}
	if err := c.trpc(ctx, "projectApiKeys.create", map[string]string{"projectId": projectID}, &out); err != nil {
		return nil, err
	}
	return &APIKey{PublicKey: out.PublicKey, SecretKey: out.SecretKey}, nil
}

func (c *Client) trpc(ctx context.Context, proc string, in, out any) error {
	body, err := json.Marshal(map[string]any{"json": in})
	if err != nil {
		return err
	}
	var env struct {
		Result struct {
			Data struct {
				JSON json.RawMessage `json:"json"`
			} `json:"data"`
		} `json:"result"`
	}
	if err := c.call(ctx, http.MethodPost, "/api/trpc/"+proc, body, &env); err != nil {
		return fmt.Errorf("%s: %w", proc, err)
	}
	return json.Unmarshal(env.Result.Data.JSON, out)
}

// call retries once after a new login when the session has expired.
func (c *Client) call(ctx context.Context, method, path string, body []byte, out any) error {
	err := c.send(ctx, method, path, body, out)
	if se, ok := err.(*StatusError); ok && se.Code == http.StatusUnauthorized {
		if lerr := c.Login(ctx); lerr != nil {
			return lerr
		}
		return c.send(ctx, method, path, body, out)
	}
	return err
}

func (c *Client) send(ctx context.Context, method, path string, body []byte, out any) error {
	var r io.Reader
	if body != nil {
		r = bytes.NewReader(body)
	}
	return c.do(ctx, method, path, r, "application/json", out)
}

// StatusError is a non-2xx response; Body is trimmed and never holds credentials.
type StatusError struct {
	Code int
	Body string
}

func (e *StatusError) Error() string { return fmt.Sprintf("langfuse returned %d: %s", e.Code, e.Body) }

func (c *Client) do(ctx context.Context, method, path string, body io.Reader, contentType string, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, c.host+path, body)
	if err != nil {
		return err
	}
	if body != nil && contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close() //nolint:errcheck
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		msg := string(data)
		if len(msg) > 300 {
			msg = msg[:300]
		}
		return &StatusError{Code: resp.StatusCode, Body: msg}
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(data, out)
}
