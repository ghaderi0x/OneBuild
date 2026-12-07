package errors

import (
	"regexp"
	"strings"
)

type hintRule struct {
	pattern *regexp.Regexp
	advice  string
}

var hintRules = []hintRule{
	{regexp.MustCompile(`(?i)version solving failed|current Dart SDK version is|requires SDK version|requires Dart SDK|The current Flutter SDK version is`),
		"Your project needs a different Flutter/Dart version than the one used. Re-run `onebuild build` and enter the Flutter version your project was developed with (see the environment: section of pubspec.yaml)."},
	{regexp.MustCompile(`(?i)could not find a file named "?pubspec\.yaml`),
		"pubspec.yaml was not found where the workflow looked. Run OneBuild on the folder that contains it, or pick the right sub-folder when asked."},
	{regexp.MustCompile(`(?i)no (ios|android|web|linux|windows|macos) (project|platform).*(configured|found)`),
		"That platform folder is missing from your project. OneBuild tries to create it automatically; if this still happens, run `flutter create --platforms=<name> .` locally and commit the result."},
	{regexp.MustCompile(`(?i)gradle build failed to produce an \.apk|failed to produce an \.aab|flavor`),
		"Your Android project uses product flavors. Re-run and enter the flavor name when asked (or pass --flavor in the extra build arguments)."},
	{regexp.MustCompile(`(?i)unable to (locate|find) asset|asset .* (does not exist|not found)|no such file or directory.*\.env`),
		"A file listed under assets in pubspec.yaml is not in the repository. Make sure it exists and is not excluded from the upload."},
	{regexp.MustCompile(`(?i)google-services\.json|GoogleService-Info\.plist`),
		"A Firebase configuration file is missing. Add google-services.json (android/app/) and/or GoogleService-Info.plist (ios/Runner/) to the project."},
	{regexp.MustCompile(`(?i)requires a development team|no profiles for|provisioning profile .*(doesn't|does not)|no signing certificate|errSecInternalComponent|code signing`),
		"iOS signing failed. Check that the certificate, provisioning profile, Team ID and export method match, and that the profile belongs to your app's bundle identifier."},
	{regexp.MustCompile(`(?i)unsupported class file major version|requires java|incompatible with the.*java|java\.lang\.UnsupportedClassVersionError`),
		"The Java version does not match what your Gradle/Android Gradle Plugin needs. Pinning an older Flutter version usually fixes this for older projects."},
	{regexp.MustCompile(`(?i)minimum supported gradle version|gradle version .* is (not supported|too old)|android gradle plugin.*(too old|incompatible)`),
		"Your project's Gradle/Android Gradle Plugin is older than this Flutter version supports. Update the project, or re-run with an older Flutter version."},
	{regexp.MustCompile(`(?i)generated\.(dart|g\.dart)|\.g\.dart|\.freezed\.dart|build_runner`),
		"Generated code is missing. If your project uses build_runner, make sure it is listed in pubspec.yaml dev_dependencies (OneBuild then runs it automatically)."},
	{regexp.MustCompile(`(?i)cocoapods|pod install.*(fail|error)|CDN: trunk`),
		"CocoaPods failed. This is often temporary - run the build again. If it persists, check your ios/Podfile platform version."},
}

// Hints scans a failed job's log and returns advice for known problems.
func Hints(log string) []string {
	log = ansiPattern.ReplaceAllString(log, "")
	var out []string
	seen := map[string]bool{}
	for _, r := range hintRules {
		if r.pattern.MatchString(log) && !seen[r.advice] {
			seen[r.advice] = true
			out = append(out, r.advice)
		}
	}
	return out
}

// ErrorContext returns the part of a job log most likely to explain the
// failure: the lines leading up to the first "##[error]" marker. If there is
// no marker it falls back to the last tailLines lines.
func ErrorContext(log string, before, tailLines int) []string {
	raw := strings.Split(log, "\n")
	lines := make([]string, 0, len(raw))
	for _, l := range raw {
		l = CleanLine(l)
		// drop the leading timestamp GitHub adds to every log line
		if len(l) > 29 && l[4] == '-' && l[10] == 'T' && l[27] == 'Z' && l[28] == ' ' {
			l = l[29:]
		}
		lines = append(lines, l)
	}
	for i, l := range lines {
		if strings.HasPrefix(l, "##[error]") {
			start := i - before
			if start < 0 {
				start = 0
			}
			end := i + 6
			if end > len(lines) {
				end = len(lines)
			}
			return lines[start:end]
		}
	}
	if len(lines) > tailLines {
		return lines[len(lines)-tailLines:]
	}
	return lines
}
