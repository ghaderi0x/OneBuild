package project

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

const samplePubspec = `name: my_app
description: demo
publish_to: 'none'
version: 1.0.0+1

environment:
  sdk: ">=2.17.0 <3.0.0"
  flutter: 3.3.10

dependencies:
  flutter:
    sdk: flutter
  shared:
    path: ../shared
  http: ^0.13.0

dev_dependencies:
  build_runner: ^2.3.0
  flutter_test:
    sdk: flutter

flutter:
  uses-material-design: true
`

func TestParsePubspec(t *testing.T) {
	p := ParsePubspec(samplePubspec)
	if p.Name != "my_app" {
		t.Errorf("name = %q", p.Name)
	}
	if !p.IsFlutter {
		t.Error("expected IsFlutter")
	}
	if p.IsPlugin {
		t.Error("not a plugin")
	}
	if p.DartConstraint != ">=2.17.0 <3.0.0" {
		t.Errorf("dart constraint = %q", p.DartConstraint)
	}
	if p.FlutterExact != "3.3.10" {
		t.Errorf("flutter exact = %q", p.FlutterExact)
	}
	if !p.UsesBuildRunner {
		t.Error("expected build_runner")
	}
	if !reflect.DeepEqual(p.OutsidePathDeps, []string{"../shared"}) {
		t.Errorf("outside deps = %v", p.OutsidePathDeps)
	}
	if !p.DartCappedBelow3() {
		t.Error("expected dart <3 cap")
	}
}

func TestParsePubspecCRLFAndPlugin(t *testing.T) {
	text := "name: my_plugin\r\nenvironment:\r\n  sdk: ^3.4.0\r\ndependencies:\r\n  flutter:\r\n    sdk: flutter\r\nflutter:\r\n  plugin:\r\n    platforms:\r\n      android:\r\n"
	p := ParsePubspec(text)
	if p.Name != "my_plugin" || !p.IsFlutter || !p.IsPlugin {
		t.Errorf("unexpected parse: %+v", p)
	}
	if p.DartCappedBelow3() {
		t.Error("^3.4.0 is not capped below 3")
	}
}

func TestDartCappedBelow3(t *testing.T) {
	cases := map[string]bool{
		">=2.12.0 <3.0.0": true,
		"^2.19.0":         true,
		">=2.18.0 <4.0.0": false,
		"^3.0.0":          false,
		">=3.0.0 <4.0.0":  false,
		"<=2.19.6":        true,
		"":                false,
	}
	for c, want := range cases {
		if got := (Pubspec{DartConstraint: c}).DartCappedBelow3(); got != want {
			t.Errorf("DartCappedBelow3(%q) = %v, want %v", c, got, want)
		}
	}
}

func TestDetectFlutterVersion(t *testing.T) {
	v, src := DetectFlutterVersion(Pubspec{}, `{"flutter":"3.24.5"}`, "")
	if v != "3.24.5" || src != ".fvmrc" {
		t.Errorf("fvmrc: %q %q", v, src)
	}
	v, _ = DetectFlutterVersion(Pubspec{}, `{"flutter":"3.22.0@beta"}`, "")
	if v != "3.22.0" {
		t.Errorf("channel suffix: %q", v)
	}
	v, src = DetectFlutterVersion(Pubspec{}, "", `{"flutterSdkVersion":"2.10.5"}`)
	if v != "2.10.5" || src != ".fvm/fvm_config.json" {
		t.Errorf("fvm config: %q %q", v, src)
	}
	v, _ = DetectFlutterVersion(Pubspec{FlutterExact: "3.19.0"}, "", "")
	if v != "3.19.0" {
		t.Errorf("pubspec exact: %q", v)
	}
	v, _ = DetectFlutterVersion(Pubspec{DartConstraint: ">=2.17.0 <3.0.0"}, "", "")
	if v != LegacyFlutterVersion {
		t.Errorf("legacy: %q", v)
	}
	v, src = DetectFlutterVersion(Pubspec{DartConstraint: "^3.5.0"}, "", "")
	if v != "stable" || src != "default" {
		t.Errorf("default: %q %q", v, src)
	}
	v, _ = DetectFlutterVersion(Pubspec{}, `{"flutter":"not a version; rm -rf"}`, "")
	if v != "stable" {
		t.Errorf("garbage must be ignored, got %q", v)
	}
}

func TestFindFlutterProjects(t *testing.T) {
	root := t.TempDir()
	write := func(rel, content string) {
		full := filepath.Join(root, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(full), 0755)
		os.WriteFile(full, []byte(content), 0644)
	}
	write("app/pubspec.yaml", "name: app\ndependencies:\n  flutter:\n    sdk: flutter\n")
	write("packages/core/pubspec.yaml", "name: core\n") // plain dart package
	write("app/build/x/pubspec.yaml", "name: junk\ndependencies:\n  flutter:\n    sdk: flutter\n")
	got := FindFlutterProjects(root, 3)
	if !reflect.DeepEqual(got, []string{"app"}) {
		t.Errorf("got %v", got)
	}
}

func TestRemoteCandidates(t *testing.T) {
	paths := []string{"README.md", "pubspec.yaml", "apps/mobile/pubspec.yaml", "apps/mobile/build/pubspec.yaml", "node_modules/x/pubspec.yaml", "lib/main.dart"}
	got := RemoteCandidates(paths)
	want := []string{"", "apps/mobile"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}
