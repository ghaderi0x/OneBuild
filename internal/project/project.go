// Package project inspects a Flutter project (pubspec.yaml, FVM config) so
// the generated CI workflow can match what the project actually needs.
package project

import (
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// LegacyFlutterVersion is the last Flutter release that ships Dart 2.x. It
// is picked for projects whose pubspec caps the Dart SDK below 3.0.
const LegacyFlutterVersion = "3.7.12"

type Pubspec struct {
	Name            string
	IsFlutter       bool   // depends on the Flutter SDK
	IsPlugin        bool   // declares flutter: plugin:
	DartConstraint  string // environment.sdk
	FlutterExact    string // environment.flutter when it is an exact version
	UsesBuildRunner bool
	OutsidePathDeps []string // path: ../something dependencies
}

var (
	reName       = regexp.MustCompile(`(?m)^name:\s*['"]?([A-Za-z0-9_]+)['"]?\s*(?:#.*)?$`)
	reEnvBlock   = regexp.MustCompile(`(?m)^environment:[ \t]*(?:#.*)?\n((?:[ \t]+.*\n?|[ \t]*\n)*)`)
	reEnvSDK     = regexp.MustCompile(`(?m)^[ \t]+sdk:[ \t]*['"]?([^'"\n#]+?)['"]?[ \t]*(?:#.*)?$`)
	reEnvFlutter = regexp.MustCompile(`(?m)^[ \t]+flutter:[ \t]*['"]?([^'"\n#]+?)['"]?[ \t]*(?:#.*)?$`)
	reSDKFlutter = regexp.MustCompile(`(?m)^[ \t]+sdk:[ \t]*flutter[ \t]*(?:#.*)?$`)
	rePlugin     = regexp.MustCompile(`(?m)^[ \t]+plugin:[ \t]*(?:#.*)?$`)
	reBuildRun   = regexp.MustCompile(`(?m)^[ \t]+build_runner:`)
	rePathDep    = regexp.MustCompile(`(?m)^[ \t]+path:[ \t]*['"]?(\.\./[^'"\n#\s]*)`)
	reExact      = regexp.MustCompile(`^\d+\.\d+\.\d+(?:[-+.][0-9A-Za-z.]+)?$`)
	reUpper      = regexp.MustCompile(`<\s*=?\s*(\d+)\.(\d+)\.(\d+)`)
	reCaret      = regexp.MustCompile(`\^\s*(\d+)\.(\d+)\.(\d+)`)
)

// ParsePubspec extracts the handful of fields OneBuild cares about. It is a
// tolerant line-based reader on purpose: OneBuild has no YAML dependency.
func ParsePubspec(text string) Pubspec {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	var p Pubspec
	if m := reName.FindStringSubmatch(text); m != nil {
		p.Name = m[1]
	}
	if m := reEnvBlock.FindStringSubmatch(text); m != nil {
		block := m[1]
		if s := reEnvSDK.FindStringSubmatch(block); s != nil {
			p.DartConstraint = strings.TrimSpace(s[1])
		}
		if f := reEnvFlutter.FindStringSubmatch(block); f != nil {
			v := strings.TrimSpace(f[1])
			if reExact.MatchString(v) {
				p.FlutterExact = v
			}
		}
	}
	p.IsFlutter = reSDKFlutter.MatchString(text)
	p.IsPlugin = rePlugin.MatchString(text)
	p.UsesBuildRunner = reBuildRun.MatchString(text)
	for _, m := range rePathDep.FindAllStringSubmatch(text, -1) {
		p.OutsidePathDeps = append(p.OutsidePathDeps, m[1])
	}
	return p
}

// DartCappedBelow3 reports whether the pubspec only allows Dart 2.x, which
// current Flutter releases can no longer provide.
func (p Pubspec) DartCappedBelow3() bool {
	c := p.DartConstraint
	if c == "" {
		return false
	}
	atoi := func(s string) int { n, _ := strconv.Atoi(s); return n }
	if m := reUpper.FindStringSubmatch(c); m != nil {
		maj, min, pat := atoi(m[1]), atoi(m[2]), atoi(m[3])
		return maj < 3 || (maj == 3 && min == 0 && pat == 0)
	}
	if m := reCaret.FindStringSubmatch(c); m != nil {
		return atoi(m[1]) <= 2 // ^2.x.y means <3.0.0
	}
	return false
}

var channelNames = map[string]bool{"stable": true, "beta": true, "master": true}

// NormalizeFlutterVersion accepts "3.24.5", "stable", "3.24.5@beta" and
// returns a value usable by subosito/flutter-action, or "".
func NormalizeFlutterVersion(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	if i := strings.Index(v, "@"); i >= 0 {
		v = v[:i]
	}
	if channelNames[v] || reExact.MatchString(v) {
		return v
	}
	return ""
}

type fvmRC struct {
	Flutter string `json:"flutter"`
}
type fvmConfig struct {
	FlutterSdkVersion string `json:"flutterSdkVersion"`
}

// DetectFlutterVersion decides which Flutter SDK the CI should use and says
// why, so the wizard can show the reason. Returns ("stable", "default") when
// nothing more specific is known.
func DetectFlutterVersion(p Pubspec, fvmrcJSON, fvmConfigJSON string) (version, source string) {
	if fvmrcJSON != "" {
		var rc fvmRC
		if json.Unmarshal([]byte(fvmrcJSON), &rc) == nil {
			if v := NormalizeFlutterVersion(rc.Flutter); v != "" {
				return v, ".fvmrc"
			}
		}
	}
	if fvmConfigJSON != "" {
		var cfg fvmConfig
		if json.Unmarshal([]byte(fvmConfigJSON), &cfg) == nil {
			if v := NormalizeFlutterVersion(cfg.FlutterSdkVersion); v != "" {
				return v, ".fvm/fvm_config.json"
			}
		}
	}
	if p.FlutterExact != "" {
		return p.FlutterExact, "pubspec.yaml environment.flutter"
	}
	if p.DartCappedBelow3() {
		return LegacyFlutterVersion, "pubspec.yaml caps Dart below 3.0 (" + p.DartConstraint + ")"
	}
	return "stable", "default"
}

// LocalInfo is what we learn from a project folder on disk.
type LocalInfo struct {
	Dir          string // absolute path of the Flutter project (contains pubspec.yaml)
	RelDir       string // slash path of Dir relative to the upload root ("" = root)
	Pubspec      Pubspec
	Version      string
	VersionWhy   string
	HasPubspec   bool
	OtherProject []string // other Flutter project dirs found (relative), when ambiguous
}

func readIfExists(p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return string(b)
}

// InspectDir reads pubspec/FVM files located in dir.
func InspectDir(dir string) LocalInfo {
	info := LocalInfo{Dir: dir}
	text := readIfExists(filepath.Join(dir, "pubspec.yaml"))
	if text == "" {
		return info
	}
	info.HasPubspec = true
	info.Pubspec = ParsePubspec(text)
	info.Version, info.VersionWhy = DetectFlutterVersion(
		info.Pubspec,
		readIfExists(filepath.Join(dir, ".fvmrc")),
		readIfExists(filepath.Join(dir, ".fvm", "fvm_config.json")),
	)
	return info
}

var skipSearchDirs = map[string]bool{
	".git": true, ".dart_tool": true, "build": true, "node_modules": true,
	".gradle": true, "Pods": true, ".idea": true, ".symlinks": true, ".fvm": true,
	"ios": true, "android": true, "macos": true, "linux": true, "windows": true, "web": true,
}

// FindFlutterProjects returns slash-separated directories (relative to root)
// below root that contain a Flutter pubspec.yaml, up to maxDepth levels deep.
func FindFlutterProjects(root string, maxDepth int) []string {
	var found []string
	var walk func(rel string, depth int)
	walk = func(rel string, depth int) {
		dir := filepath.Join(root, filepath.FromSlash(rel))
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range entries {
			if !e.IsDir() || skipSearchDirs[e.Name()] || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			sub := path.Join(rel, e.Name())
			if text := readIfExists(filepath.Join(root, filepath.FromSlash(sub), "pubspec.yaml")); text != "" {
				if ps := ParsePubspec(text); ps.IsFlutter && !ps.IsPlugin {
					found = append(found, sub)
				}
			}
			if depth < maxDepth {
				walk(sub, depth+1)
			}
		}
	}
	walk("", 1)
	return found
}

// RemoteCandidates filters a repository file listing down to directories that
// hold a pubspec.yaml worth inspecting.
func RemoteCandidates(paths []string) []string {
	var dirs []string
	for _, p := range paths {
		if p != "pubspec.yaml" && !strings.HasSuffix(p, "/pubspec.yaml") {
			continue
		}
		low := "/" + p
		if strings.Contains(low, "/.dart_tool/") || strings.Contains(low, "/build/") ||
			strings.Contains(low, "/node_modules/") || strings.Contains(low, "/.symlinks/") ||
			strings.Contains(low, "/ephemeral/") {
			continue
		}
		dir := path.Dir(p)
		if dir == "." {
			dir = ""
		}
		dirs = append(dirs, dir)
	}
	return dirs
}
