// Sync Sage fallback catalogs (skills.yaml / plugins.yaml) from seed JSON or clawhub CLI.
// Runtime recommendations use ClawHub search API; these YAML files are offline fallbacks only.
//
// Usage:
//
//	go run ./scripts/sync_sage_skills/ -seed service/sage/registry/catalog/skills.seed.json
//	go run ./scripts/sync_sage_skills/ -search "github sql" -clawhub
//	go run ./scripts/sync_sage_skills/ -from-json /tmp/clawhub-skills.json
//	go run ./scripts/sync_sage_skills/ -plugins -clawhub
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type seedSkill struct {
	Slug     string   `json:"slug"`
	Name     string   `json:"name"`
	Tags     []string `json:"tags"`
	Triggers []string `json:"triggers"`
	Owner    string   `json:"owner"`
}

type catalogSkill struct {
	Slug        string   `yaml:"slug"`
	Install     string   `yaml:"install"`
	Tags        []string `yaml:"tags"`
	Triggers    []string `yaml:"triggers"`
	TitleZH     string   `yaml:"title_zh"`
	TitleEN     string   `yaml:"title_en"`
	RationaleZH string   `yaml:"rationale_zh"`
	RationaleEN string   `yaml:"rationale_en"`
}

type skillsDoc struct {
	Version string         `yaml:"version"`
	Skills  []catalogSkill `yaml:"skills"`
}

func main() {
	seedPath := flag.String("seed", "", "JSON seed file (skills.seed.json)")
	fromJSON := flag.String("from-json", "", "JSON array of seedSkill to merge")
	search := flag.String("search", "", "Keywords for clawhub search (requires -clawhub)")
	useClawhub := flag.Bool("clawhub", false, "Run clawhub search and parse slugs from stdout")
	outPath := flag.String("out", "service/sage/registry/catalog/skills.yaml", "Output skills.yaml path")
	owner := flag.String("owner", "openclaw", "ClawHub owner prefix for install commands")
	dryRun := flag.Bool("dry-run", false, "Print merged YAML to stdout only")
	flag.Parse()

	root := repoRoot()
	catalogPath := filepath.Join(root, *outPath)
	existing := loadCatalog(catalogPath)
	bySlug := map[string]catalogSkill{}
	for _, sk := range existing.Skills {
		bySlug[sk.Slug] = sk
	}

	var incoming []seedSkill
	if *seedPath != "" {
		incoming = append(incoming, readSeedFile(filepath.Join(root, *seedPath))...)
	}
	if *fromJSON != "" {
		incoming = append(incoming, readSeedFile(*fromJSON)...)
	}
	if *useClawhub && *search != "" {
		incoming = append(incoming, clawhubSearch(*search)...)
	}

	if len(incoming) == 0 {
		fmt.Fprintln(os.Stderr, "no skills to merge; use -seed, -from-json, or -search -clawhub")
		os.Exit(1)
	}

	for _, s := range incoming {
		slug := strings.TrimSpace(s.Slug)
		if slug == "" {
			continue
		}
		ownerPrefix := strings.TrimSpace(s.Owner)
		if ownerPrefix == "" {
			ownerPrefix = *owner
		}
		install := fmt.Sprintf("openclaw skills install clawhub:@%s/%s", ownerPrefix, slug)
		name := s.Name
		if name == "" {
			name = slug
		}
		triggers := s.Triggers
		if len(triggers) == 0 {
			triggers = append(append([]string{}, s.Tags...), slug, name)
		}
		cur, ok := bySlug[slug]
		if !ok {
			cur = catalogSkill{Slug: slug}
		}
		cur.Install = install
		if len(s.Tags) > 0 {
			cur.Tags = s.Tags
		}
		cur.Triggers = mergeStrings(cur.Triggers, triggers)
		if cur.TitleEN == "" {
			cur.TitleEN = fmt.Sprintf("Install %s skill", name)
		}
		if cur.TitleZH == "" {
			cur.TitleZH = fmt.Sprintf("安装 %s skill", name)
		}
		if cur.RationaleEN == "" {
			cur.RationaleEN = fmt.Sprintf("Task pattern matches %s; install the dedicated skill.", slug)
		}
		if cur.RationaleZH == "" {
			cur.RationaleZH = fmt.Sprintf("任务语义匹配 %s，建议安装专用 skill。", slug)
		}
		bySlug[slug] = cur
	}

	out := skillsDoc{Version: "1", Skills: make([]catalogSkill, 0, len(bySlug))}
	for _, sk := range bySlug {
		out.Skills = append(out.Skills, sk)
	}

	data, err := yaml.Marshal(out)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *dryRun {
		fmt.Print(string(data))
		return
	}
	if err := os.WriteFile(catalogPath, data, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("wrote %d skills to %s\n", len(out.Skills), catalogPath)
}

func repoRoot() string {
	wd, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(wd, "go.mod")); err == nil {
			return wd
		}
		parent := filepath.Dir(wd)
		if parent == wd {
			return wd
		}
		wd = parent
	}
}

func loadCatalog(path string) skillsDoc {
	raw, err := os.ReadFile(path)
	if err != nil {
		return skillsDoc{Version: "1"}
	}
	var doc skillsDoc
	_ = yaml.Unmarshal(raw, &doc)
	return doc
}

func readSeedFile(path string) []seedSkill {
	raw, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var items []seedSkill
	if err := json.Unmarshal(raw, &items); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return items
}

func clawhubSearch(query string) []seedSkill {
	if _, err := exec.LookPath("clawhub"); err != nil {
		fmt.Fprintln(os.Stderr, "clawhub not in PATH; install with: npm i -g clawhub")
		os.Exit(1)
	}
	out, err := exec.Command("clawhub", "search", query).CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "clawhub search failed: %v\n%s", err, out)
		os.Exit(1)
	}
	return parseClawhubSearch(string(out))
}

func parseClawhubSearch(text string) []seedSkill {
	var out []seedSkill
	seen := map[string]struct{}{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// Heuristic: first token or @owner/slug pattern
		slug := ""
		if i := strings.Index(line, "@"); i >= 0 {
			part := strings.Fields(line[i:])[0]
			part = strings.TrimPrefix(part, "@")
			if j := strings.Index(part, "/"); j >= 0 {
				slug = part[j+1:]
			}
		} else {
			fields := strings.Fields(line)
			if len(fields) > 0 {
				slug = strings.Trim(fields[0], "@/ ")
			}
		}
		slug = strings.Trim(slug, ".,;")
		if slug == "" || len(slug) < 2 {
			continue
		}
		if _, ok := seen[slug]; ok {
			continue
		}
		seen[slug] = struct{}{}
		out = append(out, seedSkill{Slug: slug, Name: slug, Triggers: []string{slug}})
	}
	return out
}

func mergeStrings(a, b []string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, src := range [][]string{a, b} {
		for _, s := range src {
			s = strings.TrimSpace(s)
			if s == "" {
				continue
			}
			key := strings.ToLower(s)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			out = append(out, s)
		}
	}
	return out
}
