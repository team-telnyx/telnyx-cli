package main

import (
	"fmt"
	"github.com/team-telnyx/telnyx-cli/internal/skillinstall"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestFetchPinnedSnapshot(t *testing.T) {
	b, e := skillinstall.Embedded()
	if e != nil {
		t.Fatal(e)
	}
	for _, kind := range []string{"valid", "extra", "symlink", "large", "http-error", "bad-commit"} {
		t.Run(kind, func(t *testing.T) {
			client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
				if r.URL.Scheme != "https" || r.URL.Host != "api.github.com" {
					t.Fatal(r.URL)
				}
				body := fmt.Sprintf(`[{"name":"SKILL.md","path":"skills/telnyx-cli/SKILL.md","type":"file","sha":"%s","size":%d}]`, strings.Repeat("a", 40), len(b.Skill))
				if strings.Contains(r.URL.Path, "/git/trees/") {
					body = `{"truncated":false,"tree":[{"path":"skills/telnyx-cli/SKILL.md","mode":"100644","type":"blob","sha":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}]}`
					if kind == "extra" {
						body = `{"tree":[{"path":"skills/telnyx-cli/extra","mode":"100644","type":"blob"}]}`
					}
					if kind == "symlink" {
						body = strings.ReplaceAll(body, "100644", "120000")
					}
				} else {
					body = string(b.Skill)
					if kind == "large" {
						body = strings.Repeat("x", (1<<20)+1)
					}
				}
				code := 200
				if kind == "http-error" {
					code = 403
				}
				return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
			})}
			commit := b.Source.Commit
			if kind == "bad-commit" {
				commit = "main"
			}
			got, e := fetch(client, commit)
			if kind == "valid" {
				if e != nil || string(got.Skill) != string(b.Skill) {
					t.Fatal(e)
				}
			} else if e == nil {
				t.Fatal("accepted", kind)
			}
		})
	}
}
