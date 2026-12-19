// Command build-bundle validates the rules and packs in this repository and builds a signed feed
// release: bundle-<version>.tar.gz, bundle-<version>.tar.gz.sig, manifest.json and latest.json.
//
//	go run ./scripts/build-bundle build --version 2026.12.19.1 --out dist
//	go run ./scripts/build-bundle keygen --out signing.key
//	go run ./scripts/build-bundle verify --public-key <base64> dist/bundle-2026.12.19.1.tar.gz
//
// The signing key comes from $FEED_SIGNING_KEY (base64 of the 32-byte ed25519 seed). Without it the
// bundle is built unsigned (fine for pull requests, refused by every flytrap).
//
// Rule expressions are checked by flytrap itself (`flytrap rules test rules/`), which compiles them
// with the same CEL environment the engine uses; this tool checks structure and rollout policy.
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type fileEntry struct {
	Path    string `json:"path"`
	SHA256  string `json:"sha256"`
	ID      string `json:"id,omitempty"`
	Version int    `json:"version,omitempty"`
	Mode    string `json:"mode,omitempty"`
}

type manifest struct {
	Version    string      `json:"version"`
	MinFlytrap string      `json:"min_flytrap"`
	ReleasedAt time.Time   `json:"released_at"`
	Rules      []fileEntry `json:"rules"`
	Packs      []fileEntry `json:"packs"`
}

type latest struct {
	Version    string    `json:"version"`
	URL        string    `json:"url"`
	SHA256     string    `json:"sha256"`
	SigURL     string    `json:"sig_url"`
	ReleasedAt time.Time `json:"released_at"`
	MinFlytrap string    `json:"min_flytrap"`
	Changelog  string    `json:"changelog,omitempty"`
}

// rule is the part of a rule file this tool checks.
type rule struct {
	ID         string `yaml:"id"`
	Version    int    `yaml:"version"`
	Name       string `yaml:"name"`
	Severity   string `yaml:"severity"`
	Expression string `yaml:"expression"`
	Action     string `yaml:"action"`
	Mode       string `yaml:"mode"`
	Tests      []struct {
		Match bool `yaml:"match"`
	} `yaml:"tests"`
}

var (
	versionRE = regexp.MustCompile(`^[0-9]{4}\.[0-9]{2}\.[0-9]{2}\.[0-9]+$`)
	idRE      = regexp.MustCompile(`^FT-[0-9]{4}$`)
	semverRE  = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: build-bundle build | keygen | verify")
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "build":
		err = cmdBuild(os.Args[2:])
	case "keygen":
		err = cmdKeygen(os.Args[2:])
	case "verify":
		err = cmdVerify(os.Args[2:])
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func cmdBuild(args []string) error {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	version := fs.String("version", "", "release version YYYY.MM.DD.N (default: today's date, .1)")
	minFlytrap := fs.String("min-flytrap", "", "oldest flytrap that can use the bundle (default: MIN_FLYTRAP file)")
	root := fs.String("root", ".", "repository root (rules/, packs/, CHANGELOG.md)")
	out := fs.String("out", "dist", "output directory")
	previous := fs.String("previous", "", "the previous release's bundle (for the rollout checks)")
	initial := fs.Bool("initial", false, "first release of the feed: rules may ship in enforce mode (the baseline set)")
	baseURL := fs.String("base-url", "", "release download URL prefix (default: GitHub release of the version)")
	releasedAt := fs.String("released-at", "", "RFC 3339 release time (default: now)")
	_ = fs.Parse(args)

	if *version == "" {
		*version = time.Now().UTC().Format("2006.01.02") + ".1"
	}
	if !versionRE.MatchString(*version) {
		return fmt.Errorf("version %q: want YYYY.MM.DD.N", *version)
	}
	if *minFlytrap == "" {
		b, err := os.ReadFile(filepath.Join(*root, "MIN_FLYTRAP"))
		if err != nil {
			return fmt.Errorf("--min-flytrap not set and no MIN_FLYTRAP file: %w", err)
		}
		*minFlytrap = strings.TrimSpace(string(b))
	}
	if !semverRE.MatchString(*minFlytrap) {
		return fmt.Errorf("min_flytrap %q: want x.y.z", *minFlytrap)
	}
	at := time.Now().UTC().Truncate(time.Second)
	if *releasedAt != "" {
		t, err := time.Parse(time.RFC3339, *releasedAt)
		if err != nil {
			return err
		}
		at = t.UTC()
	}
	if *baseURL == "" {
		*baseURL = "https://github.com/safenow-ai/flytrap-rules/releases/download/" + *version
	}

	files, ruleMeta, err := collect(*root)
	if err != nil {
		return err
	}
	if *previous != "" {
		prev, err := readManifest(*previous)
		if err != nil {
			return fmt.Errorf("--previous: %w", err)
		}
		if err := checkRollout(prev, *version, files, ruleMeta); err != nil {
			return err
		}
	} else if !*initial {
		// A release built without history: every rule counts as new, so every rule ships in log mode.
		// Only the feed's first release (--initial) may enforce: it is the baseline every install
		// starts from, and a baseline that only logs would take no action out of the box.
		for p, r := range ruleMeta {
			if r.Mode != "log" {
				return fmt.Errorf("%s: new rules ship with mode: log (no --previous bundle to compare with)", p)
			}
		}
	}

	m := manifest{Version: *version, MinFlytrap: *minFlytrap, ReleasedAt: at, Rules: []fileEntry{}, Packs: []fileEntry{}}
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		e := fileEntry{Path: n, SHA256: sum(files[n])}
		if r, ok := ruleMeta[n]; ok {
			e.ID, e.Version, e.Mode = r.ID, r.Version, r.Mode
			m.Rules = append(m.Rules, e)
		} else {
			m.Packs = append(m.Packs, e)
		}
	}
	tarball, mj, err := buildTar(m, files, names)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	base := "bundle-" + *version + ".tar.gz"
	write := func(name string, data []byte) error { return os.WriteFile(filepath.Join(*out, name), data, 0o644) }
	if err := write(base, tarball); err != nil {
		return err
	}
	if err := write("manifest.json", mj); err != nil {
		return err
	}
	signed := false
	if k := os.Getenv("FEED_SIGNING_KEY"); k != "" {
		priv, err := parsePrivateKey(k)
		if err != nil {
			return err
		}
		digest := sha256.Sum256(tarball)
		sig := base64.StdEncoding.EncodeToString(ed25519.Sign(priv, digest[:])) + "\n"
		if err := write(base+".sig", []byte(sig)); err != nil {
			return err
		}
		signed = true
		fmt.Printf("signed with key %s\n", base64.StdEncoding.EncodeToString(priv.Public().(ed25519.PublicKey)))
	}
	l := latest{Version: *version, URL: *baseURL + "/" + base, SHA256: sum(tarball), SigURL: *baseURL + "/" + base + ".sig",
		ReleasedAt: at, MinFlytrap: *minFlytrap, Changelog: changelogExcerpt(filepath.Join(*root, "CHANGELOG.md"), *version)}
	lj, _ := json.MarshalIndent(l, "", "  ")
	if err := write("latest.json", append(lj, '\n')); err != nil {
		return err
	}
	fmt.Printf("built %s: %d rules, %d packs, sha256 %s", base, len(m.Rules), len(m.Packs), l.SHA256)
	if !signed {
		fmt.Print(" (UNSIGNED: set FEED_SIGNING_KEY)")
	}
	fmt.Println()
	return nil
}

func sum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// collect reads rules/*.yaml and packs/*.yaml and checks each rule's structure.
func collect(root string) (map[string][]byte, map[string]rule, error) {
	files := map[string][]byte{}
	meta := map[string]rule{}
	ids := map[string]string{}
	var errs []string
	for _, dir := range []string{"rules", "packs"} {
		ents, err := os.ReadDir(filepath.Join(root, dir))
		if err != nil && !(dir == "packs" && errors.Is(err, os.ErrNotExist)) {
			return nil, nil, err
		}
		for _, e := range ents {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			p := dir + "/" + e.Name()
			data, err := os.ReadFile(filepath.Join(root, dir, e.Name()))
			if err != nil {
				return nil, nil, err
			}
			if len(data) > 1<<20 {
				errs = append(errs, p+": larger than 1 MiB")
				continue
			}
			files[p] = data
			if dir == "packs" {
				var v any
				if err := yaml.Unmarshal(data, &v); err != nil {
					errs = append(errs, p+": "+err.Error())
				}
				continue
			}
			r, err := checkRule(p, data)
			if err != nil {
				errs = append(errs, err.Error())
				continue
			}
			if other, dup := ids[r.ID]; dup {
				errs = append(errs, fmt.Sprintf("%s: id %s is also used by %s", p, r.ID, other))
			}
			ids[r.ID] = p
			meta[p] = r
		}
	}
	if len(meta) == 0 {
		errs = append(errs, "no rules found in rules/")
	}
	if len(errs) > 0 {
		return nil, nil, errors.New(strings.Join(errs, "\n  "))
	}
	return files, meta, nil
}

func checkRule(p string, data []byte) (rule, error) {
	var r rule
	dec := yaml.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&r); err != nil {
		return r, fmt.Errorf("%s: %w", p, err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return r, fmt.Errorf("%s: one rule per file", p)
	}
	switch {
	case !idRE.MatchString(r.ID):
		return r, fmt.Errorf("%s: id %q: want FT-<4 digits>", p, r.ID)
	case path.Base(p) != r.ID+".yaml":
		return r, fmt.Errorf("%s: file name must be %s.yaml", p, r.ID)
	case r.Version < 1:
		return r, fmt.Errorf("%s: version must be 1 or more", p)
	case strings.TrimSpace(r.Name) == "" || strings.TrimSpace(r.Expression) == "":
		return r, fmt.Errorf("%s: name and expression are required", p)
	case r.Mode != "log" && r.Mode != "enforce":
		return r, fmt.Errorf("%s: mode must be set to log or enforce", p)
	case r.Action == "block":
		return r, fmt.Errorf("%s: managed rules never default to block (operators opt in)", p)
	}
	pos, neg := 0, 0
	for _, t := range r.Tests {
		if t.Match {
			pos++
		} else {
			neg++
		}
	}
	if pos == 0 || neg == 0 {
		return r, fmt.Errorf("%s: needs at least one test with match: true and one with match: false", p)
	}
	return r, nil
}

// checkRollout enforces the feed's release policy against the previous release.
func checkRollout(prev manifest, version string, files map[string][]byte, meta map[string]rule) error {
	if cmpVersion(version, prev.Version) <= 0 {
		return fmt.Errorf("version %s is not newer than the previous release %s", version, prev.Version)
	}
	old := map[string]fileEntry{}
	for _, e := range prev.Rules {
		old[e.ID] = e
	}
	var errs []string
	for p, r := range meta {
		o, existed := old[r.ID]
		switch {
		case !existed && r.Mode != "log":
			errs = append(errs, fmt.Sprintf("%s: %s is new and must ship with mode: log (a later release promotes it)", p, r.ID))
		case existed && r.Version < o.Version:
			errs = append(errs, fmt.Sprintf("%s: version went down (%d, was %d)", p, r.Version, o.Version))
		case existed && sum(files[p]) != o.SHA256 && r.Version == o.Version:
			errs = append(errs, fmt.Sprintf("%s: changed without a version bump (still %d)", p, r.Version))
		}
	}
	if len(errs) > 0 {
		sort.Strings(errs)
		return errors.New(strings.Join(errs, "\n  "))
	}
	return nil
}

func cmpVersion(a, b string) int {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) && i < len(pb); i++ {
		var x, y int
		fmt.Sscanf(pa[i], "%d", &x)
		fmt.Sscanf(pb[i], "%d", &y)
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return len(pa) - len(pb)
}

// buildTar writes the bundle deterministically: manifest.json first, then files in name order, all
// mode 0644 with a zero timestamp. flytrap's internal/feed reads exactly this layout.
func buildTar(m manifest, files map[string][]byte, names []string) ([]byte, []byte, error) {
	mj, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, nil, err
	}
	mj = append(mj, '\n')
	var buf bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	tw := tar.NewWriter(zw)
	add := func(name string, data []byte) error {
		h := &tar.Header{Name: name, Mode: 0o644, Size: int64(len(data)), ModTime: time.Unix(0, 0), Typeflag: tar.TypeReg, Format: tar.FormatUSTAR}
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		_, err := tw.Write(data)
		return err
	}
	if err := add("manifest.json", mj); err != nil {
		return nil, nil, err
	}
	for _, n := range names {
		if err := add(n, files[n]); err != nil {
			return nil, nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, nil, err
	}
	return buf.Bytes(), mj, nil
}

func readManifest(bundle string) (manifest, error) {
	var m manifest
	f, err := os.Open(bundle)
	if err != nil {
		return m, err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return m, err
	}
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if err != nil {
			return m, fmt.Errorf("no manifest.json: %w", err)
		}
		if h.Name == "manifest.json" {
			err := json.NewDecoder(io.LimitReader(tr, 1<<20)).Decode(&m)
			return m, err
		}
	}
}

// changelogExcerpt is the "## <version>" section of CHANGELOG.md, or else the newest section
// (write the next release's notes under "## Unreleased" or any heading at the top), at most 2000
// characters.
func changelogExcerpt(file, version string) string {
	b, err := os.ReadFile(file)
	if err != nil {
		return ""
	}
	sections := map[string]string{}
	first, cur := "", ""
	var buf []string
	flush := func() {
		if cur != "" {
			sections[cur] = strings.TrimSpace(strings.Join(buf, "\n"))
		}
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "## ") {
			flush()
			cur, buf = strings.TrimSpace(strings.TrimPrefix(line, "## ")), nil
			if first == "" {
				first = cur
			}
			continue
		}
		buf = append(buf, line)
	}
	flush()
	s, ok := sections[version]
	if !ok {
		s = sections[first]
	}
	if len(s) > 2000 {
		s = s[:2000] + "…"
	}
	return s
}

func parsePrivateKey(s string) (ed25519.PrivateKey, error) {
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil {
		return nil, errors.New("FEED_SIGNING_KEY: not base64")
	}
	switch len(b) {
	case ed25519.SeedSize:
		return ed25519.NewKeyFromSeed(b), nil
	case ed25519.PrivateKeySize:
		return ed25519.PrivateKey(b), nil
	}
	return nil, fmt.Errorf("FEED_SIGNING_KEY: want %d or %d bytes, got %d", ed25519.SeedSize, ed25519.PrivateKeySize, len(b))
}

func cmdKeygen(args []string) error {
	fs := flag.NewFlagSet("keygen", flag.ExitOnError)
	out := fs.String("out", "", "write the private key (base64 seed) to this file, mode 0600")
	_ = fs.Parse(args)
	if *out == "" {
		return errors.New("--out is required (the private key is never printed)")
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(*out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(base64.StdEncoding.EncodeToString(priv.Seed()) + "\n"); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	fmt.Printf("private key written to %s (store it as the FEED_SIGNING_KEY secret, then delete the file)\n", *out)
	fmt.Printf("public key: %s\n", base64.StdEncoding.EncodeToString(pub))
	return nil
}

func cmdVerify(args []string) error {
	fs := flag.NewFlagSet("verify", flag.ExitOnError)
	pubS := fs.String("public-key", "", "base64 ed25519 public key")
	_ = fs.Parse(args)
	if fs.NArg() != 1 || *pubS == "" {
		return errors.New("usage: build-bundle verify --public-key <base64> bundle-<version>.tar.gz")
	}
	pub, err := base64.StdEncoding.DecodeString(*pubS)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return errors.New("--public-key: want base64 of 32 bytes")
	}
	tarball, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		return err
	}
	sigText, err := os.ReadFile(fs.Arg(0) + ".sig")
	if err != nil {
		return err
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sigText)))
	if err != nil {
		return errors.New("signature: not base64")
	}
	digest := sha256.Sum256(tarball)
	if !ed25519.Verify(pub, digest[:], sig) {
		return errors.New("signature does NOT verify")
	}
	m, err := readManifest(fs.Arg(0))
	if err != nil {
		return err
	}
	fmt.Printf("ok: %s, %d rules, %d packs, sha256 %s\n", m.Version, len(m.Rules), len(m.Packs), hex.EncodeToString(digest[:]))
	return nil
}
