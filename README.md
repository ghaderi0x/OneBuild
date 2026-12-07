<div align="center">

<img src="docs/banner.svg" alt="OneBuild — build Flutter apps for every platform, from any computer, no Mac required" width="100%">

<br>

**Build your Flutter app for Android, iOS, Web, Windows, Linux and macOS —<br>from any computer, with no Mac and no local toolchain.**

<br>

[![Latest release](https://img.shields.io/github/v/release/ghaderi0x/onebuild?include_prereleases&style=for-the-badge&color=6366f1&label=release)](https://github.com/ghaderi0x/onebuild/releases/latest)
[![License: MIT](https://img.shields.io/github/license/ghaderi0x/onebuild?style=for-the-badge&color=22d3ee)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.21%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev)
[![Zero dependencies](https://img.shields.io/badge/dependencies-stdlib%20only-brightgreen?style=for-the-badge)](#-your-code-your-data-your-github)
[![Platforms](https://img.shields.io/badge/runs%20on-Windows%20%7C%20macOS%20%7C%20Linux-informational?style=for-the-badge)](#-install)

**[English](README.md) · [فارسی](README.fa.md)**

[**Install**](#-install) &nbsp;•&nbsp; [**Quick start**](#-quick-start) &nbsp;•&nbsp; [**Privacy**](#-your-code-your-data-your-github) &nbsp;•&nbsp; [**Updating**](#-updating-onebuild) &nbsp;•&nbsp; [**FAQ**](#-faq--troubleshooting)

</div>

<br>

## ✨ What is OneBuild?

Flutter developers on Windows or Linux can't build an iOS app locally — Xcode only
runs on macOS. Buying a Mac just to ship one platform is a real barrier for solo
developers and small teams.

**OneBuild removes that barrier.** It's a single small program that turns
**GitHub Actions** — including GitHub's real hosted **macOS** machines — into your
personal build farm. You answer a few questions in the terminal; OneBuild uploads
your project, starts the build, waits for it, and drops the finished
`.apk` / `.aab` / `.ipa` / `.exe` / web build into a folder on your computer.

<div align="center">

<img src="docs/screen.png" alt="OneBuild in the terminal: from a Flutter project to APK/IPA in a few prompts" width="720">

</div>

<br>

| | Without OneBuild | With OneBuild |
| :-- | :-- | :-- |
| 🍎 Build iOS on Windows/Linux | ❌ Not possible | ✅ Yes, on GitHub's macOS runners |
| 🧰 Local toolchain | Flutter + Xcode + Android Studio | ✅ None — GitHub's runners already have it |
| 🚀 Several platforms | One at a time, by hand | ✅ All targets in parallel |
| 💸 Cost | A Mac (~$1000+) | GitHub Actions minutes (free quota — see [FAQ](#-faq--troubleshooting)) |

---

## 📚 Table of contents

- [Highlights](#-highlights)
- [How it works](#-how-it-works)
- [Your code, your data, your GitHub](#-your-code-your-data-your-github)
- [Install](#-install)
- [Quick start](#-quick-start)
- [Step-by-step guide](#-step-by-step-guide)
- [Updating OneBuild](#-updating-onebuild)
- [Signed iOS builds & certificates without a Mac](#-signed-ios-builds)
- [Commands](#-all-commands)
- [Where things are stored](#-where-things-are-stored-on-your-machine)
- [FAQ / Troubleshooting](#-faq--troubleshooting)
- [Build from source](#-build-from-source-for-go-developers)
- [Contributing & releases](#-contributing--releases)
- [License](#-license)

---

## 🌟 Highlights

<table>
<tr>
<td width="50%" valign="top">

**🎯 Smart about your project**<br>
Detects the right Flutter version (`.fvmrc`, `pubspec.yaml`), finds your app in
monorepo sub-folders, supports flavors and `--dart-define`, runs `build_runner`
when you use it, and creates missing platform folders on the runner.

</td>
<td width="50%" valign="top">

**🔒 Private by design**<br>
No OneBuild servers, no accounts, no telemetry. Your code goes to *your* GitHub
repository and nowhere else. [Read more →](#-your-code-your-data-your-github)

</td>
</tr>
<tr>
<td valign="top">

**📱 Real iOS builds without a Mac**<br>
Unsigned `.ipa` with zero setup, or fully **signed** `.ipa` — OneBuild even
generates the Apple certificate request for you on Windows or Linux.

</td>
<td valign="top">

**🧠 Helpful when things break**<br>
Shows the part of the log around the *actual* error, adds hints for common
problems, and can save a PDF failure report.

</td>
</tr>
<tr>
<td valign="top">

**⚡ Zero dependencies**<br>
One static binary built with the Go standard library only. Nothing to install,
nothing to configure.

</td>
<td valign="top">

**🔄 Always current**<br>
Checks for a new version every time it runs and updates itself with one
command — verified with a checksum.

</td>
</tr>
</table>

---

## ⚙️ How it works

OneBuild never compiles anything on your machine. It's a thin, secure remote
control for GitHub Actions: it uploads your code, writes the workflow, starts the
run, and brings the finished artifacts back.

```mermaid
flowchart LR
    A["💻 Your computer<br/>Flutter project"] -->|"1 · onebuild build"| B["🧙 OneBuild CLI<br/>a few questions"]
    B -->|"2 · push code +<br/>generate workflow"| C["📦 Your GitHub repository"]
    C -->|"3 · start run"| D["⚙️ GitHub Actions"]

    D --> E["🤖 Ubuntu runner<br/>Android · Web · Linux"]
    D --> F["🍎 macOS runner<br/>iOS · macOS"]
    D --> G["🪟 Windows runner<br/>Windows desktop"]

    E -->|"4 · artifacts"| H["☁️ Actions artifacts"]
    F -->|"4 · artifacts"| H
    G -->|"4 · artifacts"| H

    H -->|"5 · downloaded automatically"| I["📁 ~/OneBuild-output/<br/>.apk · .aab · .ipa · .exe · web ..."]

    style A fill:#1e2327,stroke:#4a5568,color:#fff
    style B fill:#6366f1,stroke:#6366f1,color:#fff
    style C fill:#24292f,stroke:#4a5568,color:#fff
    style D fill:#2b3137,stroke:#4a5568,color:#fff
    style E fill:#0d1117,stroke:#4a5568,color:#fff
    style F fill:#0d1117,stroke:#4a5568,color:#fff
    style G fill:#0d1117,stroke:#4a5568,color:#fff
    style H fill:#2b3137,stroke:#4a5568,color:#fff
    style I fill:#1e2327,stroke:#22d3ee,color:#a5f3fc
```

1. **Run `onebuild build`** — a short wizard asks where your project is and which platforms you want.
2. **OneBuild uploads your code** to a GitHub repository that belongs to you and adds a tailored `.github/workflows/onebuild.yml`.
3. **GitHub Actions takes over** — one job per platform, all in parallel on GitHub's own Ubuntu, macOS and Windows machines.
4. **Each machine builds your app** with the real Flutter / Gradle / Xcode toolchain and uploads the result.
5. **OneBuild downloads everything** into a timestamped folder on your computer.

---

## 🔐 Your code, your data, your GitHub

> **We never see your code, your keys or your builds — because there is no "we" in the loop.**
> OneBuild has no server, no database, no account system and no analytics.
> Everything happens between **your computer** and **your own GitHub account**.

| Question | Honest answer |
| :-- | :-- |
| **Do you store my source code?** | **No.** Your code is uploaded only to a repository **in your own GitHub account**. OneBuild's author never receives a copy. |
| **Do you store my builds (APK, IPA…)?** | **No.** Builds are produced by GitHub Actions and downloaded straight to your computer. |
| **Do you store my GitHub token?** | **No.** It is saved *encrypted, on your machine only* (`~/.onebuild/`). Remove it anytime with `onebuild logout`. |
| **Do you store my Apple certificate or passwords?** | **No.** Signing material lives in your repository's encrypted **GitHub Actions secrets**, which only your workflow can read. Keys generated by `onebuild ios-cert` stay in a folder on your computer. |
| **Is there telemetry or tracking?** | **No.** There is none. |
| **What does OneBuild connect to?** | Only **`api.github.com`** (to create the repo, start the build, download results, and check for new OneBuild versions) and GitHub's download servers. |
| **Can I check this myself?** | **Yes.** OneBuild is open source (MIT) and written with the Go standard library only — there are no third-party packages to hide anything in. Read the code, or build it yourself. |

**Good habits that keep you in control**

- Use a **private** repository (it's the default). If you choose public, OneBuild automatically skips keystores, `.env` files and other secret-looking files.
- Create the GitHub token with only the **`repo`** and **`workflow`** scopes, and give it an expiry date.
- When you're done with a project, delete the repository on GitHub — everything OneBuild created goes with it. To remove the token from your computer: `onebuild logout`.
- Remember that GitHub itself processes your code on its runners under [GitHub's terms](https://docs.github.com/en/site-policy). That is the trade-off of using GitHub Actions, and it is the *only* third party involved.

---

## 📦 Install

Grab a ready-made binary — **no Go, Git, Flutter or anything else needed.**

### Windows (PowerShell)

```powershell
# 1) create a folder and download the latest build
New-Item -ItemType Directory -Force -Path "$env:USERPROFILE\Tools\OneBuild" | Out-Null
Set-Location "$env:USERPROFILE\Tools\OneBuild"
Invoke-WebRequest -Uri "https://github.com/ghaderi0x/onebuild/releases/latest/download/onebuild-windows-amd64.exe" -OutFile "onebuild.exe"
Unblock-File -Path ".\onebuild.exe"

# 2) add it to your PATH (applies to NEW PowerShell windows)
[Environment]::SetEnvironmentVariable("Path", "$env:Path;$env:USERPROFILE\Tools\OneBuild", "User")
```

Close PowerShell, open a new window, and check:

```powershell
onebuild version
```

> If Windows shows a blue **"Windows protected your PC"** window, click **More info → Run anyway**.
> That's normal for an open-source tool without a paid code-signing certificate, and you only do it once.

### macOS & Linux

| Platform | File |
| :-- | :-- |
| macOS (Apple Silicon) | `onebuild-macos-arm64` |
| macOS (Intel) | `onebuild-macos-intel` |
| Linux (x86_64) | `onebuild-linux-amd64` |
| Linux (arm64) | `onebuild-linux-arm64` |

```bash
# example for Linux x86_64 — change the file name for your platform
curl -L -o onebuild "https://github.com/ghaderi0x/onebuild/releases/latest/download/onebuild-linux-amd64"
chmod +x onebuild
sudo mv onebuild /usr/local/bin/onebuild
onebuild version
```

On macOS, if you're told the file is from an unidentified developer, open
**System Settings → Privacy & Security** and click **Allow Anyway**, then run it again.

Prefer to compile it yourself? See [Build from source](#-build-from-source-for-go-developers).

---

## 🚀 Quick start

```bash
onebuild auth login     # one time: paste a GitHub token
onebuild build          # answer a few questions, get your builds
onebuild history        # see everything you've built before
```

That's the whole workflow. Details below.

---

## 📖 Step-by-step guide

### 1. Create a GitHub token

The first time you run `onebuild build` (or `onebuild auth login`), OneBuild asks for a
**GitHub Personal Access Token**. This is how it creates repositories and starts builds for you.

1. Open **https://github.com/settings/tokens/new**
2. Name it (for example `onebuild`) and choose an expiry you're comfortable with.
3. Tick the scopes **`repo`** and **`workflow`**.
4. Click **Generate token** and copy it — GitHub shows it only once.
5. Paste it into OneBuild.

The token is encrypted and stored in `~/.onebuild/` on your machine (on Windows:
`%USERPROFILE%\.onebuild\`). You won't be asked again. Remove it any time with `onebuild logout`.
The encryption key sits next to it in the same folder, so this protects the token from casual viewing and accidental sharing — treat that folder like any other credential store, and use a token with a short expiry.

> Fine-grained tokens work too if they have read/write access to **Contents**, **Actions** and
> **Secrets**, and may create repositories. Classic tokens with `repo` + `workflow` are simpler.

### 2. Run the wizard

```bash
onebuild build
```

```
? Where is your Flutter project?
    1) A local folder on this computer
    2) An existing GitHub repository (already pushed)
> Enter number: 1

? Path to your Flutter project folder [.]: C:\Users\you\projects\my_app
? App name (used for labels and history) [my_app]: My App
```

### 3. Choose your project source

- **Local folder** — point OneBuild at the folder that holds `pubspec.yaml`. It will:
  - create a new GitHub repository (you pick the name and private/public),
  - upload what your build needs, skipping build output (`build/`), `.dart_tool/`, `Pods/`, `.gradle/`,
    `node_modules/`, machine-specific files such as `android/local.properties`, and any workflows the
    project already had,
  - **never modify your own folder or your own `.git`**,
  - skip keystores / `.env` files if the repository is public,
  - find your Flutter app automatically if it lives in a sub-folder (monorepo).
- **Existing GitHub repository** — give the URL (or `owner/repo`). OneBuild doesn't touch your files;
  it only adds/updates its workflow file and starts a run. If the repo holds several Flutter apps, you choose one.

### 4. Choose your targets

```
? Which outputs do you want to build? (comma separated numbers, e.g. 1,3)
    1) Android (.apk)
    2) Android App Bundle (.aab)
    3) iOS - unsigned build (.ipa, needs resigning)
    4) iOS - signed with your certificate (.ipa)
    5) Web
    6) Windows desktop
    7) Linux desktop
    8) macOS desktop
> Enter numbers: 1,5
```

Pick as many as you like — each becomes its own job and they all build **in parallel**.

Then a few optional build settings, all with sensible defaults:

```
? Flutter version (stable, beta, or e.g. 3.24.5) [stable]:
? Build flavor (leave empty if your app has no flavors):
? Extra `flutter build` arguments, e.g. --dart-define=ENV=prod (empty for none):
```

The Flutter version is **detected automatically** from `.fvmrc`, `.fvm/fvm_config.json` or
`pubspec.yaml` (older projects that cap Dart below 3.0 use Flutter 3.7.12). If you use `build_runner`,
code generation runs before the build, and missing platform folders (such as `linux/`) are created on the runner.

### 5. Watch it build

```
✔ Workflow started: https://github.com/you/your-repo/actions/runs/123456
⠙ Building on GitHub Actions... status: in_progress (3m12s elapsed)
```

A single Android build takes a few minutes; several platforms together can take 20–30 minutes because every
GitHub machine sets up its toolchain from scratch. That's normal — you can leave the terminal running.

### 6. Get your files

```
✔ Android (.apk)   (https://github.com/you/your-repo/actions/runs/.../job/...)
✔ Web              (...)
```

Successful artifacts are downloaded to:

```
~/OneBuild-output/<app-name>-<timestamp>/
```

(On Windows: `%USERPROFILE%\OneBuild-output\...`) with one sub-folder per artifact (`app-android-apk/`, `app-web/`, …).
The Linux build arrives as `app-linux.tar.gz` and the macOS build as `app-macos.zip`, so executable
permissions survive — unpack them before running.

> **Android note:** the `.apk` is built with `flutter build apk --release`. If your project has a release
> keystore configured through `android/key.properties`, it is used (it is uploaded only to *private*
> repositories). Otherwise Flutter's default debug signing applies — fine for testing, not for publishing on Google Play.

### 7. When a build fails

For each failed job OneBuild fetches that job's own log and shows you:

- which job failed, with a direct link,
- GitHub annotations on that job (exact, straight from GitHub's Checks API),
- the part of the log **around the actual error**,
- a one-line **hint** for common problems — wrong Flutter/Dart version, missing flavor, missing assets
  or Firebase files, iOS signing mismatches, Java/Gradle version clashes. Hints are suggestions; the real
  log is always shown and is the final word.

Want to keep or share it? OneBuild can save a **PDF failure report** to your Desktop.

---

## 🔄 Updating OneBuild

**OneBuild checks for a new version every time it runs** — a quick background check against this
repository's latest release (silently skipped if you're offline, and it never holds a command up for more than about two seconds).

```
⚠ A newer version of OneBuild is available: v1.2.0 (you have v1.0.1).
? Update now? (Y/n):
```

- When you start `onebuild build`, it simply asks **"Update now?"** — press Enter to update.
- With other commands you get a short notice at the end of the command.

You can also update on demand at any time:

```bash
onebuild update
```

This downloads the right binary for your OS and CPU from the latest GitHub release, **verifies its SHA-256
checksum**, and replaces the running program in place. No reinstalling, no re-downloading by hand.
If the automatic update can't write to the install folder (for example `/usr/local/bin`), run it with
`sudo`, or download the new file from the [releases page](https://github.com/ghaderi0x/onebuild/releases/latest).

---

## 🍎 Signed iOS builds

If you select **iOS - signed**, OneBuild asks for your Apple **Team ID** and export method (`ad-hoc`,
`app-store`, `development` or `enterprise`). It then checks that your repository has four GitHub Actions
secrets **before** anything starts, and tells you exactly what's missing:

| Secret | How to get it |
| :-- | :-- |
| `IOS_CERTIFICATE_BASE64` | See [certificate without a Mac](#getting-a-certificate-without-a-mac) below. |
| `IOS_CERTIFICATE_PASSWORD` | The password you choose in `onebuild ios-cert package`. |
| `IOS_PROVISIONING_PROFILE_BASE64` | Download the `.mobileprovision` from **https://developer.apple.com/account/resources/profiles/list**, then run `onebuild ios-cert encode`. |
| `KEYCHAIN_PASSWORD` | Any password you invent — it only protects a temporary keychain during the build. |

Add them at `https://github.com/<you>/<repo>/settings/secrets/actions/new`, then choose
**"I've added them, check again."** You can also skip the signed iOS target or cancel.
During the build, OneBuild's workflow configures manual code signing and the export options automatically from your profile.

> The **unsigned** iOS target needs no Apple account at all, but the `.ipa` **cannot be installed on a device
> as-is** — re-sign it with a tool such as AltStore or Sideloadly first.

### Getting a certificate without a Mac

A Mac normally generates the *Certificate Signing Request* (CSR) through Keychain Access — but a CSR is just a
standard file format, so OneBuild creates it on any OS:

```bash
onebuild ios-cert csr
```

1. Open **https://developer.apple.com/account/resources/certificates/add** and choose **Apple Distribution**.
2. Upload the `.certSigningRequest` file OneBuild created, then download the `.cer` Apple gives you.
3. Run `onebuild ios-cert package`, give it the `.cer` and your private key, and choose a password. OneBuild builds
   the `.p12`, base64-encodes it and saves both — ready for `IOS_CERTIFICATE_BASE64` and `IOS_CERTIFICATE_PASSWORD`.
4. Download your provisioning profile and run `onebuild ios-cert encode path/to/profile.mobileprovision` for `IOS_PROVISIONING_PROFILE_BASE64`.

Packaging uses `openssl` (included with Git for Windows / WSL; preinstalled on macOS and Linux). If it isn't found,
OneBuild prints the exact commands to run yourself.

---

## 🧾 All commands

```
onebuild build              Start the interactive build wizard
onebuild history            Show past builds
onebuild auth login         One time: save a GitHub token
onebuild auth logout        Remove the saved GitHub token
onebuild logout             Shortcut for 'onebuild auth logout'
onebuild auth status        Show who is logged in
onebuild ios-cert csr       Generate an Apple certificate request (no Mac needed)
onebuild ios-cert package   Package a downloaded certificate into a .p12
onebuild ios-cert encode    Base64-encode a file (e.g. a provisioning profile)
onebuild doctor             Check your local environment
onebuild update             Update OneBuild to the latest version
onebuild version            Print the version number
onebuild help               Show this list
```

**History** (`onebuild history`) lists every past build with its repository, run link, date and where the
artifacts were saved. **Doctor** (`onebuild doctor`) checks git, the config folder, network access to
`api.github.com` and whether you're logged in.

---

## 🗂️ Where things are stored on your machine

| Path | Contents |
| :-- | :-- |
| `~/.onebuild/session.json` | Your GitHub login name and encrypted token |
| `~/.onebuild/local.key` | Local encryption key for that token |
| `~/.onebuild/history.json` | Your build history |
| `~/OneBuild-output/` | Downloaded build artifacts |
| `~/OneBuild-output/ios-cert/` | Keys, CSR and certificate files from `onebuild ios-cert` |

Nothing here is ever sent to anyone — see [privacy](#-your-code-your-data-your-github).

---

## ❓ FAQ / Troubleshooting

<details>
<summary><b>Do I need a paid GitHub plan?</b></summary>
<br>
No. Public repositories get free Actions minutes; private repositories on the free plan get a monthly quota
(2,000 minutes/month at the time of writing). On private repositories GitHub counts macOS minutes at 10× and
Windows minutes at 2×, so iOS/macOS jobs use the quota faster. Check GitHub's billing page for current numbers.
</details>

<details>
<summary><b>My project didn't build. What are the usual causes?</b></summary>
<br>
Wrong Flutter version (set it in the wizard), an app with flavors (enter the flavor name), an app inside a sub-folder
(OneBuild asks which one), generated files that aren't committed (OneBuild runs <code>build_runner</code> when it's a
dependency), path dependencies outside the uploaded folder (upload the parent folder instead), or missing Firebase/asset
files. The failure report shows the log around the error plus a hint when it recognises the problem.
</details>

<details>
<summary><b>Why did my first Android build take ~10 minutes?</b></summary>
<br>
GitHub's runners start from a clean machine every time: installing Flutter, the Gradle wrapper, Android SDK
components and your dependencies all happen from scratch. That's normal.
</details>

<details>
<summary><b>Where does the Flutter/Xcode/Gradle version come from?</b></summary>
<br>
From <code>subosito/flutter-action</code> on the GitHub-hosted runner. OneBuild picks the version from your project
(<code>.fvmrc</code>, <code>pubspec.yaml</code>) or the <code>stable</code> channel, and you can override it in the wizard.
</details>

<details>
<summary><b>Can I use this for a company / organization repository?</b></summary>
<br>
Yes — choose "existing GitHub repository" and make sure your token has access to it.
</details>

<details>
<summary><b>Can I edit the generated workflow?</b></summary>
<br>
Yes, it's a normal file at <code>.github/workflows/onebuild.yml</code>. Running <code>onebuild build</code> again
regenerates it from your latest answers, so hand edits will be overwritten. The workflow runs only when OneBuild
(or you, via "Run workflow" on GitHub) starts it — not on every push.
</details>

<details>
<summary><b>My upload failed with a permissions error.</b></summary>
<br>
Your token probably expired or lacks scopes. Run <code>onebuild logout</code>, then <code>onebuild auth login</code> with a
fresh token that has <code>repo</code> and <code>workflow</code>.
</details>

<details>
<summary><b>What can OneBuild not do?</b></summary>
<br>
It doesn't publish to app stores, build iOS app extensions that need extra provisioning profiles, or install private
(authenticated) pub packages. Unsigned iOS builds must be re-signed before installing on a device.
</details>

---

## 🛠️ Build from source (for Go developers)

Only needed if you want to compile OneBuild yourself (to audit it or try unreleased changes). Requires
[Go 1.21+](https://go.dev/dl/) and [Git](https://git-scm.com/downloads).

```bash
git clone https://github.com/ghaderi0x/onebuild
cd onebuild
go test ./...
go build -o onebuild .
./onebuild version
```

On Windows (PowerShell) use `go build -o onebuild.exe .` and run `.\onebuild.exe version`.

---

## 🤝 Contributing & releases

Issues and pull requests are welcome. Please run `go vet ./... && go test ./...` before opening a PR.
All the target definitions and GitHub Actions YAML generation live in `internal/workflow/`, separate from the
GitHub, upload, history and UI code — so adding another framework means adding targets there.

**Releasing a new version** (maintainers): push a tag such as `v1.2.0`. The release workflow runs the tests, builds
binaries for every platform with the version taken from the tag, publishes `checksums.txt`, and creates the GitHub
release. Every installed OneBuild then offers the update automatically. See also [CHANGELOG.md](CHANGELOG.md) and [SECURITY.md](SECURITY.md).

---

## 📄 License

MIT — see [LICENSE](LICENSE).

<div align="center">

<br>

Made with ⚡ by **[A.M.Ghaderi](https://github.com/ghaderi0x)** &nbsp;·&nbsp; If OneBuild saved you a Mac, consider leaving a ⭐

[github.com/ghaderi0x/onebuild](https://github.com/ghaderi0x/onebuild)

</div>
