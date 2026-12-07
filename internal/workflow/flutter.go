package workflow

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

const WorkflowFile = "onebuild.yml"
const WorkflowPath = ".github/workflows/" + WorkflowFile
const WorkflowName = "OneBuild"

const (
	TargetAndroidAPK    = "android-apk"
	TargetAndroidBundle = "android-appbundle"
	TargetIOSUnsigned   = "ios-unsigned"
	TargetIOSSigned     = "ios-signed"
	TargetWeb           = "web"
	TargetWindows       = "windows"
	TargetLinux         = "linux"
	TargetMacOS         = "macos"
)

var TargetLabels = map[string]string{
	TargetAndroidAPK:    "Android (.apk)",
	TargetAndroidBundle: "Android App Bundle (.aab)",
	TargetIOSUnsigned:   "iOS - unsigned build (.ipa, needs resigning)",
	TargetIOSSigned:     "iOS - signed with your certificate (.ipa)",
	TargetWeb:           "Web",
	TargetWindows:       "Windows desktop",
	TargetLinux:         "Linux desktop",
	TargetMacOS:         "macOS desktop",
}

var TargetOrder = []string{
	TargetAndroidAPK,
	TargetAndroidBundle,
	TargetIOSUnsigned,
	TargetIOSSigned,
	TargetWeb,
	TargetWindows,
	TargetLinux,
	TargetMacOS,
}

var IOSSignedRequiredSecrets = []string{
	"IOS_CERTIFICATE_BASE64",
	"IOS_CERTIFICATE_PASSWORD",
	"IOS_PROVISIONING_PROFILE_BASE64",
	"KEYCHAIN_PASSWORD",
}

var IOSExportMethods = []string{"ad-hoc", "app-store", "development", "enterprise"}

type Options struct {
	FlutterVersion  string   // "stable", "beta", "master" or an exact version like "3.24.5"
	Targets         []string // Target* constants
	ProjectDir      string   // slash path of the Flutter project inside the repo; "" or "." = repo root
	ProjectName     string   // pubspec "name", used if a missing platform folder must be created
	Flavor          string   // optional --flavor (Android, iOS, macOS)
	ExtraArgs       string   // optional extra flags for every `flutter build` (e.g. --dart-define=X=Y)
	RunBuildRunner  bool     // run build_runner before building
	IOSTeamID       string
	IOSExportMethod string
	JavaVersion     string // default "17"
}

var (
	reVersion = regexp.MustCompile(`^(stable|beta|master|\d+\.\d+\.\d+([-+.][0-9A-Za-z.]+)?)$`)
	reFlavor  = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
	reTeam    = regexp.MustCompile(`^[A-Z0-9]{10}$`)
	reName    = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)
	reDir     = regexp.MustCompile(`^[A-Za-z0-9_./ -]+$`)
)

// Validate rejects values that would produce a broken or unsafe workflow.
func (o Options) Validate() error {
	if v := o.flutterVersion(); !reVersion.MatchString(v) {
		return fmt.Errorf("invalid Flutter version %q (use stable, beta, master or something like 3.24.5)", v)
	}
	if o.Flavor != "" && !reFlavor.MatchString(o.Flavor) {
		return fmt.Errorf("invalid flavor %q", o.Flavor)
	}
	if strings.ContainsAny(o.ExtraArgs, "\r\n") || strings.Contains(o.ExtraArgs, "${{") {
		return fmt.Errorf("extra build arguments must be a single line without ${{ }}")
	}
	if d := o.projectDir(); d != "" {
		if !reDir.MatchString(d) || strings.Contains(d, "..") {
			return fmt.Errorf("invalid project directory %q", o.ProjectDir)
		}
	}
	if o.ProjectName != "" && !reName.MatchString(o.ProjectName) {
		return fmt.Errorf("invalid project name %q", o.ProjectName)
	}
	for _, t := range o.Targets {
		if t == TargetIOSSigned {
			if !reTeam.MatchString(o.IOSTeamID) {
				return fmt.Errorf("an Apple Team ID is 10 letters/digits (got %q)", o.IOSTeamID)
			}
			ok := o.IOSExportMethod == ""
			for _, m := range IOSExportMethods {
				if m == o.IOSExportMethod {
					ok = true
				}
			}
			if !ok {
				return fmt.Errorf("invalid iOS export method %q", o.IOSExportMethod)
			}
		}
	}
	return nil
}

func (o Options) flutterVersion() string {
	v := strings.TrimSpace(o.FlutterVersion)
	if v == "" {
		return "stable"
	}
	return v
}

func (o Options) projectDir() string {
	d := strings.Trim(strings.TrimSpace(o.ProjectDir), "/")
	if d == "." {
		return ""
	}
	return d
}

func (o Options) javaVersion() string {
	if o.JavaVersion == "" {
		return "17"
	}
	return o.JavaVersion
}

// artifactPath prefixes p with the project directory, because
// upload-artifact paths are relative to the repository root and are not
// affected by `defaults.run.working-directory`.
func (o Options) artifactPath(p string) string {
	if d := o.projectDir(); d != "" {
		return path.Join(d, p)
	}
	return p
}

// buildArgs returns the common trailing arguments of a `flutter build` call.
func (o Options) buildArgs(flavorOK bool) string {
	var parts []string
	if flavorOK && o.Flavor != "" {
		parts = append(parts, "--flavor "+o.Flavor)
	}
	if o.ExtraArgs != "" {
		parts = append(parts, strings.TrimSpace(o.ExtraArgs))
	}
	if len(parts) == 0 {
		return ""
	}
	return " " + strings.Join(parts, " ")
}

// MinGradleVersion is the lowest Gradle wrapper version the generated
// Android jobs will accept. Recent Flutter releases refuse to build with
// anything older than 8.14.0, so Gradle 8.x wrappers are bumped before the
// build. Gradle 7 and older are deliberately left alone: moving them to 8.x
// without also moving the Android Gradle Plugin breaks the build, and the
// right fix there is to pin an older Flutter version.
const MinGradleVersion = "8.14.3"

const androidPrepScript = `set -e
chmod +x android/gradlew 2>/dev/null || true
f=android/gradle/wrapper/gradle-wrapper.properties
min=` + MinGradleVersion + `
if [ ! -f "$f" ]; then
  echo "No Gradle wrapper properties found, skipping."
  exit 0
fi
cur=$(sed -nE 's#.*gradle-([0-9]+\.[0-9]+(\.[0-9]+)?)-(bin|all)\.zip.*#\1#p' "$f" | head -1)
if [ -z "$cur" ]; then
  echo "Could not detect Gradle version, skipping."
  exit 0
fi
major=${cur%%.*}
if [ "$major" -lt 8 ]; then
  echo "Gradle $cur is older than 8.x - leaving it alone. If the build complains about the Gradle version, re-run OneBuild and pin an older Flutter version."
  exit 0
fi
lowest=$(printf '%s\n%s\n' "$min" "$cur" | sort -V | head -1)
if [ "$lowest" != "$min" ]; then
  echo "Gradle $cur is older than $min - upgrading wrapper."
  sed -i -E "/distributionUrl/ s#gradle-[0-9.]+-(bin|all)\.zip#gradle-$min-\1.zip#" "$f"
else
  echo "Gradle $cur is OK (>= $min)."
fi
`

// ---- low level YAML helpers -------------------------------------------------

type builder struct{ strings.Builder }

func (b *builder) line(indent int, s string) {
	b.WriteString(strings.Repeat(" ", indent))
	b.WriteString(s)
	b.WriteString("\n")
}

// script writes `run: |` followed by the lines of a multi-line shell script.
func (b *builder) script(indent int, body string) {
	b.line(indent, "run: |")
	for _, l := range strings.Split(strings.TrimRight(body, "\n"), "\n") {
		if l == "" {
			b.WriteString("\n")
			continue
		}
		b.line(indent+2, l)
	}
}

func (b *builder) jobHeader(key, name, runsOn string) {
	b.line(2, key+":")
	b.line(4, "name: "+name)
	b.line(4, "runs-on: "+runsOn)
	b.line(4, "timeout-minutes: 90")
	b.line(4, "steps:")
}

func (b *builder) step(name string) {
	b.line(6, "- name: "+name)
}

func (b *builder) setup(o Options, platformDir string, java bool) {
	b.line(6, "- uses: actions/checkout@v5")
	if java {
		b.line(6, "- uses: actions/setup-java@v4")
		b.line(8, "with:")
		b.line(10, "distribution: temurin")
		b.line(10, fmt.Sprintf("java-version: '%s'", o.javaVersion()))
	}
	b.line(6, "- uses: subosito/flutter-action@v2")
	b.line(8, "with:")
	v := o.flutterVersion()
	if v == "stable" || v == "beta" || v == "master" {
		b.line(10, "channel: "+v)
	} else {
		b.line(10, fmt.Sprintf("flutter-version: '%s'", v))
		b.line(10, "channel: stable")
	}
	b.line(10, "cache: true")
	if platformDir != "" {
		// Projects that never enabled this platform have no folder for it,
		// and `flutter build <platform>` fails with "No <platform> project
		// configured". Create it on demand (existing files are not touched).
		create := "flutter create --platforms=" + platformDir
		if o.ProjectName != "" {
			create += " --project-name " + o.ProjectName
		}
		create += " ."
		b.step("Make sure the " + platformDir + " platform folder exists")
		b.line(8, "shell: bash")
		b.script(8, fmt.Sprintf("if [ ! -d \"%s\" ]; then\n  %s\nfi\n", platformDir, create))
	}
	b.step("Install dependencies")
	b.script(8, "flutter --version\nflutter pub get\n")
	if o.RunBuildRunner {
		b.step("Generate code (build_runner)")
		b.script(8, "dart run build_runner build --delete-conflicting-outputs\n")
	}
}

func (b *builder) upload(name, p string) {
	b.line(6, "- uses: actions/upload-artifact@v5")
	b.line(8, "if: always()")
	b.line(8, "with:")
	b.line(10, "name: "+name)
	b.line(10, "path: "+p)
	b.line(10, "if-no-files-found: warn")
}

func (b *builder) androidPrep() {
	b.step("Ensure Gradle wrapper meets Flutter minimum")
	b.script(8, androidPrepScript)
}

// ---- iOS signing -----------------------------------------------------------

const iosPatchProjectScript = `import re, sys
identity, team, profile = sys.argv[1:4]
p = 'ios/Runner.xcodeproj/project.pbxproj'
s = open(p, encoding='utf-8').read()

def q(v):
    return '"' + v.replace('\\', '\\\\').replace('"', '\\"') + '"'

drop = re.compile(r'^\s*("?CODE_SIGN_STYLE"?|"?CODE_SIGN_IDENTITY(\[[^\]]*\])?"?|"?DEVELOPMENT_TEAM(\[[^\]]*\])?"?|"?PROVISIONING_PROFILE_SPECIFIER(\[[^\]]*\])?"?|"?PROVISIONING_PROFILE"?)\s*=.*;\s*$')
count = 0

def patch(m):
    global count
    block = m.group(0)
    # Only the Runner *app* target (not RunnerTests or the project level).
    if 'INFOPLIST_FILE = Runner/Info.plist' not in block:
        return block
    out = []
    for line in block.split('\n'):
        if drop.match(line):
            continue
        out.append(line)
        if line.strip() == 'buildSettings = {':
            out += [
                '\t\t\t\tCODE_SIGN_STYLE = Manual;',
                '\t\t\t\tCODE_SIGN_IDENTITY = ' + q(identity) + ';',
                '\t\t\t\t"CODE_SIGN_IDENTITY[sdk=iphoneos*]" = ' + q(identity) + ';',
                '\t\t\t\tDEVELOPMENT_TEAM = ' + team + ';',
                '\t\t\t\tPROVISIONING_PROFILE_SPECIFIER = ' + q(profile) + ';',
            ]
    count += 1
    return '\n'.join(out)

s = re.sub(r'\t\t[0-9A-F]{24} /\* [^*]+ \*/ = \{\n\t\t\tisa = XCBuildConfiguration;.*?\n\t\t\};', patch, s, flags=re.S)
if count == 0:
    sys.exit('Could not find the Runner target build settings in ' + p)
open(p, 'w', encoding='utf-8').write(s)
print('Patched %d Runner build configurations for manual signing' % count)
`

func (b *builder) iosSigningSteps(o Options) {
	method := o.IOSExportMethod
	if method == "" {
		method = "ad-hoc"
	}
	b.step("Import signing certificate and provisioning profile")
	b.line(8, "env:")
	b.line(10, "IOS_CERTIFICATE_BASE64: ${{ secrets.IOS_CERTIFICATE_BASE64 }}")
	b.line(10, "IOS_CERTIFICATE_PASSWORD: ${{ secrets.IOS_CERTIFICATE_PASSWORD }}")
	b.line(10, "IOS_PROVISIONING_PROFILE_BASE64: ${{ secrets.IOS_PROVISIONING_PROFILE_BASE64 }}")
	b.line(10, "KEYCHAIN_PASSWORD: ${{ secrets.KEYCHAIN_PASSWORD }}")
	b.script(8, `set -euo pipefail
CERT_PATH="$RUNNER_TEMP/certificate.p12"
PROFILE_PATH="$RUNNER_TEMP/profile.mobileprovision"
KEYCHAIN_PATH="$RUNNER_TEMP/onebuild.keychain-db"

echo -n "$IOS_CERTIFICATE_BASE64" | base64 --decode > "$CERT_PATH"
echo -n "$IOS_PROVISIONING_PROFILE_BASE64" | base64 --decode > "$PROFILE_PATH"

security create-keychain -p "$KEYCHAIN_PASSWORD" "$KEYCHAIN_PATH"
security set-keychain-settings -lut 21600 "$KEYCHAIN_PATH"
security unlock-keychain -p "$KEYCHAIN_PASSWORD" "$KEYCHAIN_PATH"
security import "$CERT_PATH" -P "$IOS_CERTIFICATE_PASSWORD" -A -t cert -f pkcs12 -k "$KEYCHAIN_PATH"
security set-key-partition-list -S apple-tool:,apple: -k "$KEYCHAIN_PASSWORD" "$KEYCHAIN_PATH"
security list-keychain -d user -s "$KEYCHAIN_PATH" login.keychain-db

# Read the profile so signing settings can be filled in automatically.
security cms -D -i "$PROFILE_PATH" > "$RUNNER_TEMP/profile.plist"
PROFILE_UUID=$(/usr/libexec/PlistBuddy -c 'Print UUID' "$RUNNER_TEMP/profile.plist")
PROFILE_NAME=$(/usr/libexec/PlistBuddy -c 'Print Name' "$RUNNER_TEMP/profile.plist")
APP_ID=$(/usr/libexec/PlistBuddy -c 'Print Entitlements:application-identifier' "$RUNNER_TEMP/profile.plist")
BUNDLE_ID="${APP_ID#*.}"
IDENTITY=$(security find-identity -v -p codesigning "$KEYCHAIN_PATH" | sed -n 's/.*"\(.*\)"$/\1/p' | head -1)
if [ -z "$IDENTITY" ]; then
  echo "::error::No valid code signing identity found in the .p12 - check IOS_CERTIFICATE_BASE64 and IOS_CERTIFICATE_PASSWORD."
  exit 1
fi

# Xcode looks in both places depending on its version.
for dir in "$HOME/Library/MobileDevice/Provisioning Profiles" "$HOME/Library/Developer/Xcode/UserData/Provisioning Profiles"; do
  mkdir -p "$dir"
  cp "$PROFILE_PATH" "$dir/$PROFILE_UUID.mobileprovision"
done

echo "Signing identity: $IDENTITY"
echo "Profile: $PROFILE_NAME ($PROFILE_UUID)"
echo "Bundle id: $BUNDLE_ID"
echo "ONEBUILD_IDENTITY=$IDENTITY" >> "$GITHUB_ENV"
echo "ONEBUILD_PROFILE_NAME=$PROFILE_NAME" >> "$GITHUB_ENV"
echo "ONEBUILD_BUNDLE_ID=$BUNDLE_ID" >> "$GITHUB_ENV"
`)
	b.step("Configure manual signing in the Xcode project")
	b.script(8, "cat > \"$RUNNER_TEMP/patch_signing.py\" <<'PY_EOF'\n"+iosPatchProjectScript+"PY_EOF\n"+
		fmt.Sprintf("python3 \"$RUNNER_TEMP/patch_signing.py\" \"$ONEBUILD_IDENTITY\" %s \"$ONEBUILD_PROFILE_NAME\"\n", o.IOSTeamID))
	b.step("Create ExportOptions.plist")
	b.script(8, fmt.Sprintf(`xml() { printf '%%s' "$1" | sed -e 's/&/\&amp;/g' -e 's/</\&lt;/g' -e 's/>/\&gt;/g'; }
cat > ios/ExportOptions.plist <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>method</key>
  <string>%s</string>
  <key>teamID</key>
  <string>%s</string>
  <key>signingStyle</key>
  <string>manual</string>
  <key>signingCertificate</key>
  <string>$(xml "$ONEBUILD_IDENTITY")</string>
  <key>provisioningProfiles</key>
  <dict>
    <key>$(xml "$ONEBUILD_BUNDLE_ID")</key>
    <string>$(xml "$ONEBUILD_PROFILE_NAME")</string>
  </dict>
  <key>uploadSymbols</key>
  <true/>
</dict>
</plist>
EOF
`, method, o.IOSTeamID))
}

// Generate renders the GitHub Actions workflow for the chosen options. The
// workflow is started explicitly by OneBuild (workflow_dispatch) so it never
// runs by surprise on every later push.
func Generate(o Options) string {
	targets := map[string]bool{}
	for _, t := range o.Targets {
		targets[t] = true
	}

	var b builder
	b.line(0, "name: "+WorkflowName)
	b.line(0, "")
	b.line(0, "on:")
	b.line(2, "workflow_dispatch: {}")
	b.line(0, "")
	b.line(0, "permissions:")
	b.line(2, "contents: read")
	b.line(0, "")
	if d := o.projectDir(); d != "" {
		b.line(0, "defaults:")
		b.line(2, "run:")
		b.line(4, "working-directory: "+d)
		b.line(0, "")
	}
	b.line(0, "jobs:")

	if targets[TargetAndroidAPK] {
		b.jobHeader("android_apk", TargetLabels[TargetAndroidAPK], "ubuntu-latest")
		b.setup(o, "android", true)
		b.androidPrep()
		b.line(6, "- run: flutter build apk --release"+o.buildArgs(true))
		b.upload("app-android-apk", o.artifactPath("build/app/outputs/flutter-apk/*.apk"))
		b.line(0, "")
	}

	if targets[TargetAndroidBundle] {
		b.jobHeader("android_appbundle", TargetLabels[TargetAndroidBundle], "ubuntu-latest")
		b.setup(o, "android", true)
		b.androidPrep()
		b.line(6, "- run: flutter build appbundle --release"+o.buildArgs(true))
		b.upload("app-android-appbundle", o.artifactPath("build/app/outputs/bundle/**/*.aab"))
		b.line(0, "")
	}

	if targets[TargetIOSUnsigned] {
		b.jobHeader("ios_unsigned", TargetLabels[TargetIOSUnsigned], "macos-latest")
		b.setup(o, "ios", false)
		b.line(6, "- run: flutter build ios --release --no-codesign"+o.buildArgs(true))
		b.step("Package unsigned ipa")
		b.script(8, `set -e
app=$(find build/ios/iphoneos -maxdepth 1 -name '*.app' | head -1)
if [ -z "$app" ]; then
  echo "::error::No .app bundle was produced in build/ios/iphoneos"
  exit 1
fi
mkdir -p onebuild-out/Payload
cp -R "$app" onebuild-out/Payload/
(cd onebuild-out && zip -qry app-unsigned.ipa Payload)
rm -rf onebuild-out/Payload
`)
		b.upload("app-ios-unsigned", o.artifactPath("onebuild-out/app-unsigned.ipa"))
		b.line(0, "")
	}

	if targets[TargetIOSSigned] {
		b.jobHeader("ios_signed", TargetLabels[TargetIOSSigned], "macos-latest")
		b.setup(o, "ios", false)
		b.iosSigningSteps(o)
		b.line(6, "- run: flutter build ipa --release --export-options-plist=ios/ExportOptions.plist"+o.buildArgs(true))
		b.upload("app-ios-signed", o.artifactPath("build/ios/ipa/*.ipa"))
		b.line(0, "")
	}

	if targets[TargetWeb] {
		b.jobHeader("web", TargetLabels[TargetWeb], "ubuntu-latest")
		b.setup(o, "web", false)
		b.line(6, "- run: flutter build web --release"+o.buildArgs(false))
		b.upload("app-web", o.artifactPath("build/web"))
		b.line(0, "")
	}

	if targets[TargetWindows] {
		b.jobHeader("windows", TargetLabels[TargetWindows], "windows-latest")
		b.setup(o, "windows", false)
		b.line(6, "- run: flutter build windows --release"+o.buildArgs(false))
		b.upload("app-windows", o.artifactPath("build/windows/**/runner/Release/**"))
		b.line(0, "")
	}

	if targets[TargetLinux] {
		b.jobHeader("linux", TargetLabels[TargetLinux], "ubuntu-latest")
		b.line(6, "- name: Install Linux build dependencies")
		b.script(8, "sudo apt-get update\nsudo apt-get install -y clang cmake ninja-build pkg-config libgtk-3-dev liblzma-dev libstdc++-12-dev libsecret-1-dev libjsoncpp-dev libayatana-appindicator3-dev\n")
		b.setup(o, "linux", false)
		b.line(6, "- run: flutter config --enable-linux-desktop")
		b.line(6, "- run: flutter build linux --release"+o.buildArgs(false))
		b.step("Package bundle")
		// upload-artifact does not keep the executable bit, so ship a tarball.
		b.script(8, `set -e
bundle=$(find build/linux -type d -path '*/release/bundle' | head -1)
if [ -z "$bundle" ]; then
  echo "::error::Linux release bundle not found"
  exit 1
fi
mkdir -p onebuild-out
tar -czf onebuild-out/app-linux.tar.gz -C "$bundle" .
`)
		b.upload("app-linux", o.artifactPath("onebuild-out/app-linux.tar.gz"))
		b.line(0, "")
	}

	if targets[TargetMacOS] {
		b.jobHeader("macos", TargetLabels[TargetMacOS], "macos-latest")
		b.setup(o, "macos", false)
		b.line(6, "- run: flutter config --enable-macos-desktop")
		b.line(6, "- run: flutter build macos --release"+o.buildArgs(true))
		b.step("Package app")
		// upload-artifact would strip permissions and symlinks from a .app.
		b.script(8, `set -e
app=$(find build/macos/Build/Products -maxdepth 2 -name '*.app' -path '*Release*' | head -1)
if [ -z "$app" ]; then
  echo "::error::macOS .app bundle not found"
  exit 1
fi
mkdir -p onebuild-out
ditto -c -k --sequesterRsrc --keepParent "$app" onebuild-out/app-macos.zip
`)
		b.upload("app-macos", o.artifactPath("onebuild-out/app-macos.zip"))
		b.line(0, "")
	}

	return b.String()
}
