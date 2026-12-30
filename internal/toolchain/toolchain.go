// Package toolchain verifies (doctor) and installs (setup) the native rendering
// toolchain snowball drives: the asciidoctor gem set, mermaid-cli, and the
// Puppeteer-managed Chrome. It owns language-level deps only — OS packages (Node,
// Chrome shared libraries) are the environment's responsibility and are reported,
// never installed.
package toolchain

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/codcod/snowball/assets"
)

// Provider says who is responsible for a Tool: the environment (the user
// installs it; doctor only reports it) or snowball (setup installs it itself).
// This is the D2 boundary made explicit — language-level installs are
// snowball's job, OS-level ones are the environment's.
type Provider int

const (
	Environment Provider = iota // the user's job; doctor reports, never installs
	Snowball                    // setup's job; doctor reports what setup already did
)

// Tool is a single required executable and how to probe its version.
type Tool struct {
	Name        string   // display name
	Bin         string   // executable to look up on PATH (or snowball's own bin dir)
	VersionArgs []string // args that print a version
	Hint        string   // how to get it: an install command, or `snowball setup`
	Provider    Provider // who installs it — the environment or setup itself
}

// minNode is the oldest Node.js mermaid-cli supports (its package.json
// `engines`). setup installs mermaid-cli's latest version, so this follows it.
const minNode = "22.13"

var (
	toolRuby    = Tool{"Ruby", "ruby", []string{"--version"}, "install ruby >= 3 (brew install ruby, or apt install ruby-dev)", Environment}
	toolBundler = Tool{"Bundler", "bundle", []string{"--version"}, "`snowball setup`", Snowball}
	toolNode    = Tool{"Node.js", "node", []string{"--version"}, "install node >= " + minNode + " (brew install node, or NodeSource on Debian/Ubuntu: see Install in the user manual)", Environment}
	toolMermaid = Tool{"mermaid-cli", "mmdc", []string{"--version"}, "`snowball setup` (npm i -g --allow-scripts=puppeteer @mermaid-js/mermaid-cli)", Snowball}
	toolGem     = Tool{"RubyGems", "gem", []string{"--version"}, "ships with ruby >= 3 (brew install ruby, or apt install ruby-dev)", Environment}
	toolNpm     = Tool{"npm", "npm", []string{"--version"}, "comes with node from Homebrew or NodeSource; with Debian/Ubuntu's own node, apt install npm", Environment}
)

// Required is the toolchain snowball needs on PATH to render. It decides
// doctor's pass/fail and is probed before every build (requireToolchain).
var Required = []Tool{toolRuby, toolBundler, toolNode, toolMermaid}

// SetupNeeds is what `setup` itself needs already present to do its job —
// language-level tooling that snowball does not (and, per D2, must not) try
// to install on the user's behalf. Probed only by setup's own preflight, so a
// missing npm (say) cannot fail `doctor` on a machine that can otherwise
// render fine.
var SetupNeeds = []Tool{toolRuby, toolGem, toolNode, toolNpm}

// toolGems is not an executable, so it is not in Required: Doctor reports it
// only when gemsUsable says the installed gem set will not load.
var toolGems = Tool{Name: "gem set", Hint: "missing or built for another Ruby; `snowball setup`", Provider: Snowball}

// Report is the result of a single tool probe.
type Report struct {
	Tool    Tool
	Found   bool
	Version string
	Warning string // a found tool that may still cause trouble; never fails Doctor
}

// Doctor probes every required tool. Returns the reports and whether all passed.
func Doctor() (reports []Report, ok bool) {
	ok = true
	for _, t := range Required {
		r := Report{Tool: t}
		if path, err := LookPath(t.Bin); err == nil {
			r.Found = true
			r.Version = probeVersion(path, t.VersionArgs)
			if t.Bin == "node" {
				r.Warning = nodeWarning(r.Version)
			}
		} else {
			ok = false
		}
		reports = append(reports, r)
	}
	if !gemsUsable() {
		ok = false
		reports = append(reports, Report{Tool: toolGems})
	}
	return reports, ok
}

// nodeWarning says so when version is older than minNode. It is only a warning
// because older versions still render today, and Doctor gates every build. A
// version it cannot parse gives no warning.
func nodeWarning(version string) string {
	have, want := make([]int, 2), make([]int, 2)
	if _, err := fmt.Sscanf(version, "v%d.%d", &have[0], &have[1]); err != nil {
		return ""
	}
	_, _ = fmt.Sscanf(minNode, "%d.%d", &want[0], &want[1])
	if slices.Compare(have, want) >= 0 {
		return ""
	}
	return "mermaid-cli supports " + minNode + " or later"
}

// gemsUsable reports whether snowball's gem set loads under the current Ruby;
// upgrading Ruby strands gems with native extensions. It is true when there is
// nothing of snowball's to check: no bundler (reported on its own), a
// caller-supplied BUNDLE_GEMFILE, or a setup that never wrote the Gemfile.
func gemsUsable() bool {
	bundle, err := LookPath("bundle")
	if err != nil || os.Getenv("BUNDLE_GEMFILE") != "" {
		return true
	}
	dir, err := cacheDir()
	if err != nil {
		return true
	}
	if _, err := os.Stat(filepath.Join(dir, "Gemfile")); err != nil {
		return true
	}
	cmd := exec.Command(bundle, "check")
	cmd.Dir = dir
	cmd.Env = setupEnv(filepath.Join(dir, "gems"))
	return cmd.Run() == nil
}

// PrintReport writes a human-readable doctor summary to w.
func PrintReport(w io.Writer, reports []Report) {
	for _, r := range reports {
		switch {
		case !r.Found:
			fmt.Fprintf(w, "  MISS %-12s — %s\n", r.Tool.Name, r.Tool.Hint)
		case r.Warning != "":
			fmt.Fprintf(w, "  WARN %-12s %s — %s\n", r.Tool.Name, r.Version, r.Warning)
		default:
			fmt.Fprintf(w, "  ok   %-12s %s\n", r.Tool.Name, r.Version)
		}
	}
}

// probeVersion returns the first line a tool prints about its version. stderr
// counts only when stdout is blank: Node prints warnings there.
func probeVersion(path string, args []string) string {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(path, args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "?"
	}
	// Trim, split, trim again. The leading trim discards blank lines before the
	// version; the trailing one reaches whitespace at the end of the first line,
	// which trimming the whole output cannot ("v1.0  \nmore" -> "v1.0").
	line := strings.TrimSpace(stdout.String())
	if line == "" {
		line = strings.TrimSpace(stderr.String())
	}
	if i := strings.IndexByte(line, '\n'); i >= 0 {
		line = line[:i]
	}
	return strings.TrimSpace(line)
}

// cacheDir is where the embedded Gemfile is materialized and gems are installed.
func cacheDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "snowball", "toolchain")
	return dir, os.MkdirAll(dir, 0o755)
}

// GemDir is the gem home snowball owns end to end: bundler (when vendored) and
// the pinned gem set both install here via GEM_HOME, so installing them never
// writes outside snowball's cache and never needs sudo.
func GemDir() (string, error) {
	dir, err := cacheDir()
	if err != nil {
		return "", err
	}
	gems := filepath.Join(dir, "gems")
	return gems, os.MkdirAll(gems, 0o755)
}

// binDirs lists snowball's own executable directories, in lookup order.
// Best-effort: any error resolving them yields an empty list rather than a
// failure — a lookup that cannot find the cache dir should behave exactly as
// if snowball had never provisioned anything there.
func binDirs() []string {
	gems, err := GemDir()
	if err != nil {
		return nil
	}
	return []string{filepath.Join(gems, "bin")}
}

// LookPath resolves a toolchain binary the same way everywhere it is needed
// (doctor, setup, and the renderer): PATH first, then snowball's own bin dirs.
// The joined candidate is still checked with exec.LookPath, not os.Stat, so
// PATHEXT resolution (e.g. bundle.bat on Windows) applies there too.
func LookPath(bin string) (string, error) {
	if path, err := exec.LookPath(bin); err == nil {
		return path, nil
	}
	var lastErr error
	for _, dir := range binDirs() {
		if path, err := exec.LookPath(filepath.Join(dir, bin)); err == nil {
			return path, nil
		} else {
			lastErr = err
		}
	}
	if lastErr != nil {
		return "", lastErr
	}
	return exec.LookPath(bin) // re-derive the original PATH error verbatim
}

// Preflight checks that every one of tools resolves via LookPath, and fails
// with each missing tool's name and hint — never a bare wrapped exec error.
func Preflight(tools []Tool) error {
	var missing []string
	for _, t := range tools {
		if _, err := LookPath(t.Bin); err != nil {
			missing = append(missing, fmt.Sprintf("%s (%s)", t.Name, t.Hint))
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return fmt.Errorf("setup prerequisites missing: %s", strings.Join(missing, "; "))
}

// Setup installs the pinned language-level toolchain: preflights the tools it
// needs already present, bootstraps bundler into snowball's own gem home when
// it is missing, bundle installs the embedded Gemfile there, installs
// mermaid-cli globally, and lets Puppeteer download its Chrome. Node, ruby and
// OS libraries must already be present — setup reports them, never installs.
func Setup() error {
	if err := Preflight(SetupNeeds); err != nil {
		return err
	}

	dir, err := cacheDir()
	if err != nil {
		return err
	}
	gemfile := filepath.Join(dir, "Gemfile")
	if err := os.WriteFile(gemfile, []byte(assets.Gemfile), 0o644); err != nil {
		return fmt.Errorf("write embedded Gemfile: %w", err)
	}

	gemHome, err := GemDir()
	if err != nil {
		return fmt.Errorf("prepare gem home: %w", err)
	}
	fmt.Printf("snowball: installing gems into %s\n", gemHome)

	bundle, err := ensureBundler(gemHome)
	if err != nil {
		return fmt.Errorf("bundler: %w", err)
	}

	env := setupEnv(gemHome)
	err = runEnv(dir, env, bundle, "install")
	// A lockfile from an older Ruby can pin precompiled gems that reject the
	// current one, and `bundle update` fails on it too: resolve afresh, once.
	if err != nil && os.Remove(filepath.Join(dir, "Gemfile.lock")) == nil {
		fmt.Println("snowball: retrying without the old Gemfile.lock")
		err = runEnv(dir, env, bundle, "install")
	}
	if err != nil {
		return fmt.Errorf("bundle install: %w", err)
	}
	// Add the linux platform so a Gemfile.lock generated on macOS still resolves
	// in CI (best-effort; ignored if bundler predates the flag).
	_ = runEnv(dir, env, bundle, "lock", "--add-platform", "x86_64-linux")

	fmt.Println("snowball: installing mermaid-cli")
	// npm 12 blocks install scripts by default, and Puppeteer's downloads Chrome.
	if err := run(dir, "npm", "install", "-g", "--allow-scripts=puppeteer", "@mermaid-js/mermaid-cli"); err != nil {
		return fmt.Errorf("npm install mermaid-cli: mermaid-cli failed to install — check your "+
			"network/proxy, CA trust configuration and npm's global directory (see Install in "+
			"the user manual), then `snowball doctor`: %w", err)
	}
	fmt.Println("snowball: setup complete — run `snowball doctor` to verify")
	return nil
}

// ensureBundler returns bundler's path, bootstrapping it into gemHome via `gem
// install` when it cannot be found on PATH or in snowball's own bin dir.
// Idempotent: a bundler already resolvable is returned as-is, with no gem
// install run.
func ensureBundler(gemHome string) (string, error) {
	if path, err := LookPath("bundle"); err == nil {
		return path, nil
	}
	fmt.Printf("snowball: installing bundler into %s\n", gemHome)
	if err := runEnv(gemHome, setupEnv(gemHome), "gem", "install", "--no-document", "bundler"); err != nil {
		return "", fmt.Errorf("gem install bundler: %w", err)
	}
	path, err := LookPath("bundle")
	if err != nil {
		return "", fmt.Errorf("bundler installed into %s but is still not found on PATH: %w", gemHome, err)
	}
	return path, nil
}

// setupEnv builds the environment setup's own child processes (gem, bundle)
// run with: GEM_HOME pinned to gemHome, GEM_PATH and PATH extended so a
// bundler that itself shells out (or bundler's own binstubs) can find things
// there too.
func setupEnv(gemHome string) []string {
	env := os.Environ()
	env = setEnvVar(env, "GEM_HOME", gemHome)
	env = prependEnvVar(env, "GEM_PATH", gemHome)
	env = prependEnvVar(env, "PATH", filepath.Join(gemHome, "bin"))
	return env
}

// setEnvVar sets key=value in env, overwriting any existing entry.
func setEnvVar(env []string, key, value string) []string {
	prefix := key + "="
	for i, kv := range env {
		if strings.HasPrefix(kv, prefix) {
			env[i] = prefix + value
			return env
		}
	}
	return append(env, prefix+value)
}

// prependEnvVar prepends value to key's existing list value (PATH-style,
// os.PathListSeparator-joined) in env, preserving whatever was already there,
// or sets key=value when it was absent.
func prependEnvVar(env []string, key, value string) []string {
	prefix := key + "="
	for i, kv := range env {
		if strings.HasPrefix(kv, prefix) {
			existing := kv[len(prefix):]
			if existing == "" {
				env[i] = prefix + value
			} else {
				env[i] = prefix + value + string(os.PathListSeparator) + existing
			}
			return env
		}
	}
	return append(env, prefix+value)
}

// BundleDir returns the cache directory holding the installed Gemfile, so the
// renderer can point `bundle exec` at the snowball-owned gem set via BUNDLE_GEMFILE.
func BundleDir() (string, error) { return cacheDir() }

// run executes name in dir, inheriting the parent process's environment.
func run(dir, name string, args ...string) error {
	return runEnv(dir, nil, name, args...)
}

// runEnv executes name in dir with an explicit child environment. A nil env
// makes exec.Command inherit the parent's environment, same as run.
func runEnv(dir string, env []string, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = env
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
