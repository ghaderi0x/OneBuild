package workflow

import (
	"strings"
	"testing"
)

func allTargets() []string { return append([]string{}, TargetOrder...) }

func TestGenerateAllTargets(t *testing.T) {
	o := Options{
		FlutterVersion: "3.24.5",
		Targets:        allTargets(),
		ProjectName:    "my_app",
		IOSTeamID:      "ABCDE12345",
		RunBuildRunner: true,
		Flavor:         "prod",
		ExtraArgs:      "--dart-define=ENV=prod",
	}
	if err := o.Validate(); err != nil {
		t.Fatal(err)
	}
	y := Generate(o)
	for _, want := range []string{
		"workflow_dispatch",
		"flutter-version: '3.24.5'",
		"flutter build apk --release --flavor prod --dart-define=ENV=prod",
		"flutter build web --release --dart-define=ENV=prod\n", // no flavor for web
		"flutter create --platforms=linux --project-name my_app .",
		"build_runner build",
		"libstdc++-12-dev",
		"onebuild-out/app-linux.tar.gz",
		"ditto -c -k",
		"provisioningProfiles",
		"actions/setup-java@v4",
	} {
		if !strings.Contains(y, want) {
			t.Errorf("workflow missing %q", want)
		}
	}
	if strings.Contains(y, "push:") {
		t.Error("workflow must not trigger on push")
	}
	if strings.Contains(y, "working-directory") {
		t.Error("no working-directory expected for repo root")
	}
	if strings.Contains(y, "flutter build web --release --flavor") {
		t.Error("web must not receive --flavor")
	}
}

func TestGenerateSubdirectory(t *testing.T) {
	y := Generate(Options{Targets: []string{TargetAndroidAPK, TargetWeb}, ProjectDir: "apps/mobile"})
	if !strings.Contains(y, "working-directory: apps/mobile") {
		t.Error("missing working-directory")
	}
	if !strings.Contains(y, "path: apps/mobile/build/app/outputs/flutter-apk/*.apk") {
		t.Errorf("artifact path must be prefixed with the project dir:\n%s", y)
	}
	if !strings.Contains(y, "path: apps/mobile/build/web") {
		t.Error("web artifact path not prefixed")
	}
}

func TestGenerateChannelAndOnlySelectedJobs(t *testing.T) {
	y := Generate(Options{Targets: []string{TargetWeb}})
	if !strings.Contains(y, "channel: stable") || strings.Contains(y, "flutter-version") {
		t.Error("stable should use channel")
	}
	if strings.Contains(y, "android_apk") || strings.Contains(y, "ios_") {
		t.Error("unselected jobs generated")
	}
}

func TestValidate(t *testing.T) {
	bad := []Options{
		{FlutterVersion: "3.24.5; rm -rf /"},
		{FlutterVersion: "latest"},
		{Flavor: "prod\nsteps:"},
		{ExtraArgs: "--x\n- run: evil"},
		{ExtraArgs: "${{ secrets.X }}"},
		{ProjectDir: "../outside"},
		{ProjectDir: "a;b"},
		{ProjectName: "My-App"},
		{Targets: []string{TargetIOSSigned}, IOSTeamID: "short"},
		{Targets: []string{TargetIOSSigned}, IOSTeamID: "ABCDE12345", IOSExportMethod: "evil"},
	}
	for i, o := range bad {
		if err := o.Validate(); err == nil {
			t.Errorf("case %d should be rejected: %+v", i, o)
		}
	}
	good := []Options{
		{},
		{FlutterVersion: "beta"},
		{FlutterVersion: "3.7.12", Flavor: "dev-1", ProjectDir: "apps/my app"},
		{Targets: []string{TargetIOSSigned}, IOSTeamID: "ABCDE12345", IOSExportMethod: "app-store"},
	}
	for i, o := range good {
		if err := o.Validate(); err != nil {
			t.Errorf("good case %d rejected: %v", i, err)
		}
	}
}
