# Changelog

## 1.0.1
- Flutter version auto-detected (.fvmrc, pubspec.yaml) and selectable in the wizard
- Flutter apps in sub-folders (monorepos), flavors, extra build arguments, build_runner
- Missing platform folders are created on the runner; more Linux build dependencies
- Safer upload: user's own git repo is never touched; build-output detection no longer drops source folders named `build`; machine-specific files excluded; symlinks/unreadable files skipped; executable bit and LF endings kept for gradlew/shell scripts
- API upload fallback sends text inline and retries on rate limits
- Workflow starts explicitly (workflow_dispatch) after iOS secrets are verified
- Signed iOS builds configure manual signing and ExportOptions automatically
- Streaming artifact download (no 60s limit); Linux/macOS outputs packaged to keep permissions
- Failure report: log around the real error, hints for common problems, PDF fixes
- Windows console colors, closed-stdin handling, self-update checksum verification
