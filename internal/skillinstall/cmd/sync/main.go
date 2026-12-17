// Maintainer-only pinned snapshot updater. Never invoked by the installed CLI.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/team-telnyx/telnyx-cli/internal/skillinstall"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

func get(c *http.Client, url string, limit int64, raw bool) ([]byte, error) {
	req, e := http.NewRequest("GET", url, nil)
	if e != nil {
		return nil, e
	}
	if req.URL.Scheme != "https" || req.URL.Host != "api.github.com" {
		return nil, fmt.Errorf("untrusted source URL")
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	if raw {
		req.Header.Set("Accept", "application/vnd.github.raw+json")
	}
	req.Header.Set("User-Agent", "telnyx-skill-snapshot-sync")
	res, e := c.Do(req)
	if e != nil {
		return nil, e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("public GitHub source returned HTTP %d", res.StatusCode)
	}
	data, e := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if e != nil {
		return nil, e
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("source response exceeds limit")
	}
	return data, nil
}

func fetch(c *http.Client, commit string) (skillinstall.Bundle, error) {
	if !regexp.MustCompile(`^[0-9a-f]{40}$`).MatchString(commit) {
		return skillinstall.Bundle{}, fmt.Errorf("--commit requires a full lowercase 40-hex immutable commit")
	}
	data, e := get(c, "https://api.github.com/repos/team-telnyx/ai/git/trees/"+commit+"?recursive=1", 4<<20, false)
	if e != nil {
		return skillinstall.Bundle{}, e
	}
	var tree struct {
		Truncated bool                                     `json:"truncated"`
		Tree      []struct{ Path, Mode, Type, SHA string } `json:"tree"`
	}
	if e = json.Unmarshal(data, &tree); e != nil {
		return skillinstall.Bundle{}, e
	}
	if tree.Truncated {
		return skillinstall.Bundle{}, fmt.Errorf("truncated source tree")
	}
	count := 0
	for _, entry := range tree.Tree {
		if entry.Path == skillinstall.SourcePath {
			if entry.Type != "tree" || entry.Mode != "040000" {
				return skillinstall.Bundle{}, fmt.Errorf("source must be a regular directory")
			}
		}
		if strings.HasPrefix(entry.Path, skillinstall.SourcePath+"/") {
			if entry.Path != skillinstall.SourcePath+"/SKILL.md" || entry.Type != "blob" || entry.Mode != "100644" {
				return skillinstall.Bundle{}, fmt.Errorf("v1 permits only a regular SKILL.md, no additional files, links or submodules")
			}
			count++
		}
	}
	if count != 1 {
		return skillinstall.Bundle{}, fmt.Errorf("expected exactly one canonical SKILL.md")
	}
	skill, e := get(c, "https://api.github.com/repos/team-telnyx/ai/contents/"+skillinstall.SourcePath+"/SKILL.md?ref="+commit, 1<<20, true)
	if e != nil {
		return skillinstall.Bundle{}, e
	}
	s := skillinstall.Source{SchemaVersion: 1, Repository: skillinstall.Repository, Commit: commit, SourcePath: skillinstall.SourcePath, Files: map[string]string{"SKILL.md": fmt.Sprintf("%x", sha256.Sum256(skill))}}
	manifest, _ := json.Marshal(s)
	return skillinstall.ValidateBundle(skill, manifest)
}

func run(args []string) error {
	f := flag.NewFlagSet("sync", flag.ContinueOnError)
	commit := f.String("commit", "", "Required full reviewed upstream commit")
	check := f.Bool("check", false, "Compare upstream immutable bytes with embedded bundle; write nothing")
	if e := f.Parse(args); e != nil {
		return e
	}
	if f.NArg() != 0 {
		return fmt.Errorf("unexpected arguments")
	}
	client := &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		return fmt.Errorf("source redirects are not accepted")
	}}
	b, e := fetch(client, *commit)
	if e != nil {
		return e
	}
	if *check {
		embedded, e := skillinstall.Embedded()
		if e != nil {
			return e
		}
		if embedded.Source.Commit != b.Source.Commit || !bytes.Equal(embedded.Skill, b.Skill) {
			return fmt.Errorf("embedded snapshot differs from upstream commit")
		}
		fmt.Printf("Verified %s %s\n", b.Source.Commit, b.Source.Files["SKILL.md"])
		return nil
	}
	// Fixed repo-relative output, no arbitrary download/URL flags. Validate both
	// outputs before writing; maintainer reviews and commits the resulting pair.
	dir := filepath.Join("internal", "skillinstall", "assets")
	if _, e = os.Stat(filepath.Join(dir, "source.json")); e != nil {
		return fmt.Errorf("run from CLI repository root: %w", e)
	}
	manifest, _ := json.MarshalIndent(b.Source, "", "  ")
	manifest = append(manifest, '\n')
	if e = os.WriteFile(filepath.Join(dir, "SKILL.md"), b.Skill, 0644); e != nil {
		return e
	}
	return os.WriteFile(filepath.Join(dir, "source.json"), manifest, 0644)
}
func main() {
	if e := run(os.Args[1:]); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
