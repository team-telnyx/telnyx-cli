// Package skillinstall installs a pinned canonical skill without network access.
package skillinstall

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/goccy/go-yaml"
)

//go:embed assets/SKILL.md assets/source.json
var assets embed.FS

const Repository = "https://github.com/team-telnyx/ai"
const SourcePath = "skills/telnyx-cli"

var commitPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)

type Source struct {
	SchemaVersion int               `json:"schema_version"`
	Repository    string            `json:"repository"`
	Commit        string            `json:"commit"`
	SourcePath    string            `json:"source_path"`
	Files         map[string]string `json:"files"`
}

type Bundle struct {
	Source Source
	Skill  []byte
}

func Embedded() (Bundle, error) {
	skill, err := assets.ReadFile("assets/SKILL.md")
	if err != nil {
		return Bundle{}, err
	}
	manifest, err := assets.ReadFile("assets/source.json")
	if err != nil {
		return Bundle{}, err
	}
	return ValidateBundle(skill, manifest)
}

func decodeJSON(data []byte, out any) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(out); err != nil {
		return err
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return fmt.Errorf("trailing JSON data")
	}
	return nil
}

func ValidateBundle(skill, manifest []byte) (Bundle, error) {
	var s Source
	if err := decodeJSON(manifest, &s); err != nil {
		return Bundle{}, fmt.Errorf("invalid source: %w", err)
	}
	if s.SchemaVersion != 1 || s.Repository != Repository || s.SourcePath != SourcePath || !commitPattern.MatchString(s.Commit) {
		return Bundle{}, fmt.Errorf("invalid source identity")
	}
	if len(s.Files) != 1 || s.Files["SKILL.md"] != fmt.Sprintf("%x", sha256.Sum256(skill)) {
		return Bundle{}, fmt.Errorf("invalid file allowlist or SHA-256")
	}
	if len(skill) > 1<<20 || !utf8.Valid(skill) {
		return Bundle{}, fmt.Errorf("invalid skill size or UTF-8")
	}
	lines := strings.Split(string(skill), "\n")
	if len(lines) < 3 || strings.TrimSuffix(lines[0], "\r") != "---" {
		return Bundle{}, fmt.Errorf("missing YAML frontmatter")
	}
	end := 0
	for i := 1; i < len(lines); i++ {
		if strings.TrimSuffix(lines[i], "\r") == "---" {
			end = i
			break
		}
	}
	if end == 0 {
		return Bundle{}, fmt.Errorf("unterminated YAML frontmatter")
	}
	var fm struct {
		Name        string `yaml:"name"`
		Description string `yaml:"description"`
	}
	if err := yaml.Unmarshal([]byte(strings.Join(lines[1:end], "\n")), &fm); err != nil {
		return Bundle{}, fmt.Errorf("invalid frontmatter: %w", err)
	}
	if fm.Name != "telnyx-cli" || strings.TrimSpace(fm.Description) == "" {
		return Bundle{}, fmt.Errorf("invalid skill name or description")
	}
	return Bundle{Source: s, Skill: bytes.Clone(skill)}, nil
}
