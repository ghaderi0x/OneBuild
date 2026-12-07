package cmd

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	errcatalog "onebuild/internal/errors"
	"onebuild/internal/fsutil"
	"onebuild/internal/ghapi"
	"onebuild/internal/gitcli"
	"onebuild/internal/history"
	"onebuild/internal/project"
	"onebuild/internal/ui"
	"onebuild/internal/workflow"
)

var slugPattern = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

func slugify(name string) string {
	s := strings.TrimSpace(name)
	s = strings.ToLower(s)
	s = slugPattern.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		s = "flutter-app"
	}
	if len(s) > 90 {
		s = strings.Trim(s[:90], "-")
	}
	return s
}

// A repo name may contain dots (my.app), so only stop at "/", whitespace,
// "?" or "#".
var repoURLPattern = regexp.MustCompile(`github\.com[:/]+([^/\s]+)/([^/\s?#]+)`)

func parseGitHubRepo(input string) (string, string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", "", fmt.Errorf("empty repository reference")
	}
	if !strings.Contains(input, "github.com") {
		parts := strings.Split(strings.Trim(input, "/"), "/")
		if len(parts) == 2 && parts[0] != "" && parts[1] != "" {
			return parts[0], strings.TrimSuffix(parts[1], ".git"), nil
		}
		return "", "", fmt.Errorf("could not parse %q as owner/repo", input)
	}
	m := repoURLPattern.FindStringSubmatch(input)
	if len(m) != 3 {
		return "", "", fmt.Errorf("could not parse GitHub URL: %s", input)
	}
	return m[1], strings.TrimSuffix(m[2], ".git"), nil
}

// cleanPath turns what a user types or drag-and-drops into a terminal into a
// usable path: surrounding quotes removed, ~ expanded, made absolute.
func cleanPath(raw string) string {
	p := strings.TrimSpace(raw)
	p = strings.Trim(p, "\"'")
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil {
			p = filepath.Join(home, p[1:])
		}
	}
	if abs, err := filepath.Abs(p); err == nil {
		p = abs
	}
	return p
}

// projectPlan is everything learned about the project before asking the
// user build questions.
type projectPlan struct {
	local      bool
	localPath  string // folder that will be uploaded (local source)
	owner      string // existing repo (remote source)
	repoName   string
	branch     string
	repoURL    string
	projectDir string // slash path of the Flutter project inside the repo ("" = root)
	pubspec    project.Pubspec
	version    string
	versionWhy string
	appDefault string
}

func runBuild() {
	token, err := ensureLoggedIn()
	if err != nil {
		ui.Error("Could not log in: %s", err.Error())
		os.Exit(1)
	}
	client := ghapi.NewClient(token)
	login := mustLogin(client)
	if missing := client.MissingScopes("repo", "workflow"); len(missing) > 0 {
		ui.Warn("Your token is missing the %s scope(s). Builds will fail; create a new token with: repo, workflow", strings.Join(missing, ", "))
	}

	ui.Step("Project source")
	sourceChoice := ui.AskChoice("Where is your Flutter project?", []string{
		"A local folder on this computer",
		"An existing GitHub repository (already pushed)",
	})

	var plan projectPlan
	if sourceChoice == 0 {
		plan = planLocal()
	} else {
		plan = planRemote(client)
	}

	appName := ui.AskString("App name (used for labels and history)", plan.appDefault)

	ui.Step("Build targets")
	labels := make([]string, len(workflow.TargetOrder))
	for i, key := range workflow.TargetOrder {
		labels[i] = workflow.TargetLabels[key]
	}
	chosenIdx := ui.AskMultiChoice("Which outputs do you want to build?", labels)
	var targets []string
	for _, idx := range chosenIdx {
		targets = append(targets, workflow.TargetOrder[idx])
	}

	opts := workflow.Options{
		Targets:        targets,
		ProjectDir:     plan.projectDir,
		ProjectName:    plan.pubspec.Name,
		RunBuildRunner: plan.pubspec.UsesBuildRunner,
	}
	askBuildOptions(&opts, plan, targets)

	wantsIOSSigned := hasTarget(targets, workflow.TargetIOSSigned)
	if wantsIOSSigned {
		askIOSSigning(&opts)
	}

	// ---- put the code on GitHub ------------------------------------------
	var owner, repoName, branch, repoHTMLURL string
	var scan *fsutil.Result
	var repo *ghapi.Repo

	if plan.local {
		scan = scanLocal(plan.localPath, gitcli.Available())

		ui.Step("Repository setup")
		defaultRepoName := slugify(appName)
		var repoDisplayName string
		for {
			repoDisplayName = ui.AskString("Name for the new GitHub repository", defaultRepoName)
			exists, existsErr := client.RepoExists(login, repoDisplayName)
			if existsErr != nil {
				ui.Error("Could not check whether %q exists: %s", repoDisplayName, existsErr.Error())
				os.Exit(1)
			}
			if !exists {
				break
			}
			ui.Warn("A repository named %q already exists on your account.", repoDisplayName)
			defaultRepoName = repoDisplayName + "-2"
		}
		private := ui.AskYesNo("Make the repository private?", true)
		if !private {
			ui.Warn("The repository will be PUBLIC: anyone can read your source code.")
			scan = dropSensitive(scan)
		}

		spinner := ui.NewSpinner()
		spinner.Start("Creating repository on GitHub...")
		created, createErr := client.CreateRepo(repoDisplayName, private, "Created with OneBuild")
		spinner.Stop()
		if createErr != nil {
			ui.Error("Could not create repository: %s", createErr.Error())
			os.Exit(1)
		}
		repo = created
		owner, repoName, branch, repoHTMLURL = login, repoDisplayName, repo.DefaultBranch, repo.HTMLURL
		ui.Success("Created %s", repoHTMLURL)

		spinner.Start("Waiting for the new repository to be ready...")
		waitErr := client.WaitForBranch(owner, repoName, branch, 60*time.Second)
		spinner.Stop()
		if waitErr != nil {
			ui.Error("%s", waitErr.Error())
			os.Exit(1)
		}
	} else {
		owner, repoName, branch, repoHTMLURL = plan.owner, plan.repoName, plan.branch, plan.repoURL
	}

	// Signed iOS builds need secrets in the repository. Check before anything
	// is started so the run does not begin and fail on missing secrets.
	if wantsIOSSigned {
		if !ensureIOSSecrets(client, owner, repoName) {
			opts.Targets = removeTarget(opts.Targets, workflow.TargetIOSSigned)
			targets = opts.Targets
			if len(targets) == 0 {
				ui.Info("Nothing left to build.")
				if plan.local {
					ui.Info("The (empty) repository was created at %s", repoHTMLURL)
				}
				return
			}
		}
	}

	if err := opts.Validate(); err != nil {
		ui.Error("Invalid build settings: %s", err.Error())
		os.Exit(1)
	}
	workflowYAML := workflow.Generate(opts)

	if plan.local {
		if _, pubErr := publishLocal(client, token, repo, owner, repoName, branch, scan, workflowYAML); pubErr != nil {
			ui.Error("Upload failed: %s", pubErr.Error())
			ui.Info("The repository was already created: %s", repoHTMLURL)
			os.Exit(1)
		}
	} else {
		spinner := ui.NewSpinner()
		spinner.Start("Adding the CI workflow to your repository...")
		_, upErr := client.UpsertFile(owner, repoName, branch, workflow.WorkflowPath, workflowYAML, "OneBuild: add/update CI workflow")
		spinner.Stop()
		if upErr != nil {
			ui.Error("Could not add the workflow file: %s", upErr.Error())
			ui.Info("Check that your token can push to %s/%s and that branch %q is not protected.", owner, repoName, branch)
			os.Exit(1)
		}
	}

	entryID := history.NewID()
	_ = history.Add(history.Entry{
		ID:        entryID,
		AppName:   appName,
		RepoURL:   repoHTMLURL,
		Status:    "running",
		Targets:   targets,
		CreatedAt: time.Now(),
	})

	// ---- start the run ----------------------------------------------------
	ui.Step("GitHub Actions")
	spinner := ui.NewSpinner()
	spinner.Start("Starting the workflow...")
	dispatchedAt := time.Now()
	dispatchErr := client.DispatchWorkflow(owner, repoName, workflow.WorkflowFile, branch, 90*time.Second)
	var run *ghapi.WorkflowRun
	var findErr error
	if dispatchErr == nil {
		spinner.UpdateMessage("Waiting for the workflow to start...")
		run, findErr = client.FindDispatchedRun(owner, repoName, workflow.WorkflowFile, branch, dispatchedAt, 120*time.Second)
	}
	spinner.Stop()
	if dispatchErr != nil {
		ui.Error("Could not start the workflow: %s", dispatchErr.Error())
		ui.Info("Make sure GitHub Actions is enabled for the repository: %s/actions", repoHTMLURL)
		history.Update(entryID, func(e *history.Entry) { e.Status = "unknown" })
		return
	}
	if findErr != nil {
		ui.Warn("Could not automatically detect the workflow run: %s", findErr.Error())
		ui.Info("You can check it manually here: %s/actions", repoHTMLURL)
		history.Update(entryID, func(e *history.Entry) { e.Status = "unknown" })
		return
	}

	ui.Success("Workflow started: %s", run.HTMLURL)
	history.Update(entryID, func(e *history.Entry) { e.RunURL = run.HTMLURL })

	timeoutMinutes := 20 * len(targets)
	if timeoutMinutes < 25 {
		timeoutMinutes = 25
	}
	if timeoutMinutes > 150 {
		timeoutMinutes = 150
	}

	spinner.Start("Building on GitHub Actions, this can take a while...")
	started := time.Now()
	finishedRun, waitErr := client.WaitForRun(owner, repoName, run.ID, time.Duration(timeoutMinutes)*time.Minute, func(r *ghapi.WorkflowRun) {
		elapsed := time.Since(started).Round(time.Second)
		spinner.UpdateMessage(fmt.Sprintf("Building on GitHub Actions... status: %s (%s elapsed)", r.Status, elapsed))
	})
	spinner.Stop()

	if waitErr != nil {
		ui.Warn("%s", waitErr.Error())
		ui.Info("Check progress directly: %s", run.HTMLURL)
		history.Update(entryID, func(e *history.Entry) { e.Status = "unknown" })
		return
	}

	jobs, jobsErr := client.ListJobs(owner, repoName, finishedRun.ID)
	if jobsErr != nil {
		ui.Warn("Could not list the jobs of the run: %s", jobsErr.Error())
	}
	ui.Step("Results")
	successCount, failCount := 0, 0
	for _, j := range jobs {
		icon := "•"
		switch j.Conclusion {
		case "success":
			icon = "✔"
			successCount++
		case "failure", "timed_out":
			icon = "✖"
			failCount++
		case "cancelled":
			icon = "⊘"
		case "skipped":
			icon = "–"
		}
		fmt.Printf("  %s %s  (%s)\n", icon, j.Name, j.HTMLURL)
	}
	if len(jobs) == 0 {
		ui.Warn("The run finished (%s) without running any job. This usually means the workflow file was rejected by GitHub.", finishedRun.Conclusion)
		ui.Info("Details: %s", run.HTMLURL)
	}

	overallStatus := "partial"
	if failCount == 0 && successCount > 0 {
		overallStatus = "success"
	} else if successCount == 0 {
		overallStatus = "failed"
	}

	var artifactRecords []history.ArtifactRecord
	outDir := ""
	if successCount > 0 {
		ui.Step("Downloading artifacts")
		artifacts, listErr := client.ListArtifacts(owner, repoName, finishedRun.ID)
		if listErr != nil {
			ui.Warn("Could not list artifacts: %s", listErr.Error())
		}
		if len(artifacts) > 0 {
			outDir = filepath.Join(mustOutputDir(), fmt.Sprintf("%s-%s", slugify(appName), entryID))
			if err := os.MkdirAll(outDir, 0755); err != nil {
				ui.Error("Could not create the output folder %s: %s", outDir, err.Error())
				artifacts = nil
			}
		}
		for _, art := range artifacts {
			if art.Expired {
				ui.Warn("%s has expired on GitHub and can no longer be downloaded", art.Name)
				continue
			}
			spinner.Start(fmt.Sprintf("Downloading %s (%.1f MB)...", art.Name, float64(art.SizeInBytes)/1024/1024))
			targetDir := filepath.Join(outDir, art.Name)
			names, dErr := client.DownloadAndExtractArtifact(art, targetDir)
			spinner.Stop()
			if dErr != nil {
				ui.Warn("Could not download %s: %s", art.Name, dErr.Error())
				continue
			}
			ui.Success("%s saved to %s", art.Name, targetDir)
			note := ""
			if len(names) > 0 {
				note = names[0]
			}
			artifactRecords = append(artifactRecords, history.ArtifactRecord{
				Target:    art.Name,
				Name:      art.Name,
				LocalPath: targetDir,
				Note:      note,
			})
		}
	}

	if failCount > 0 {
		reportFailures(client, owner, repoName, run.HeadSha, jobs, appName, entryID, spinner)
	}

	history.Update(entryID, func(e *history.Entry) {
		e.Status = overallStatus
		e.Artifacts = artifactRecords
	})

	fmt.Println()
	ui.Success("Done. Repository: %s", repoHTMLURL)
	if len(artifactRecords) > 0 {
		ui.Success("Output folder: %s", outDir)
	}
}

func hasTarget(targets []string, t string) bool {
	for _, x := range targets {
		if x == t {
			return true
		}
	}
	return false
}

func removeTarget(targets []string, t string) []string {
	var out []string
	for _, x := range targets {
		if x != t {
			out = append(out, x)
		}
	}
	return out
}

// ---- project discovery ------------------------------------------------------

func planLocal() projectPlan {
	plan := projectPlan{local: true}

	ui.Step("Project folder")
	raw := ui.AskString("Path to your Flutter project folder", ".")
	localPath := cleanPath(raw)
	info, statErr := os.Stat(localPath)
	if statErr != nil || !info.IsDir() {
		ui.Error("That folder could not be found: %s", localPath)
		os.Exit(1)
	}
	plan.localPath = localPath
	plan.appDefault = slugify(filepath.Base(localPath))

	li := project.InspectDir(localPath)
	if !li.HasPubspec {
		found := project.FindFlutterProjects(localPath, 3)
		switch len(found) {
		case 0:
			ui.Warn("No pubspec.yaml found in that folder or its sub-folders. This doesn't look like a Flutter project.")
			if !ui.AskYesNo("Continue anyway?", false) {
				os.Exit(1)
			}
		case 1:
			plan.projectDir = found[0]
			ui.Info("Found the Flutter project in ./%s - the whole folder is uploaded and that sub-folder is built.", found[0])
		default:
			idx := ui.AskChoice("Several Flutter projects were found. Which one should be built?", found)
			plan.projectDir = found[idx]
		}
		if plan.projectDir != "" {
			li = project.InspectDir(filepath.Join(localPath, filepath.FromSlash(plan.projectDir)))
		}
	}

	if li.HasPubspec {
		plan.pubspec = li.Pubspec
		plan.version, plan.versionWhy = li.Version, li.VersionWhy
		if !li.Pubspec.IsFlutter {
			ui.Warn("pubspec.yaml does not depend on the Flutter SDK - is this a Flutter app?")
		}
		if li.Pubspec.IsPlugin {
			ui.Warn("This is a Flutter plugin/package. Build the app in its example/ folder instead if you want an app binary.")
		}
		if plan.projectDir == "" && len(li.Pubspec.OutsidePathDeps) > 0 {
			ui.Warn("pubspec.yaml depends on packages outside this folder (%s). They would not be uploaded and the build would fail.",
				strings.Join(li.Pubspec.OutsidePathDeps, ", "))
			ui.Info("Choose the parent folder that contains all of them instead.")
			if !ui.AskYesNo("Continue anyway?", false) {
				os.Exit(1)
			}
		}
	}
	if plan.version == "" {
		plan.version, plan.versionWhy = "stable", "default"
	}
	return plan
}

func planRemote(client *ghapi.Client) projectPlan {
	plan := projectPlan{}

	raw := ui.AskString("GitHub repository URL (or owner/repo)", "")
	owner, repoName, parseErr := parseGitHubRepo(raw)
	if parseErr != nil {
		ui.Error("%s", parseErr.Error())
		os.Exit(1)
	}
	repoInfo, getErr := client.GetRepo(owner, repoName)
	if getErr != nil {
		ui.Error("Could not access %s/%s: %s", owner, repoName, getErr.Error())
		os.Exit(1)
	}
	if repoInfo.Archived {
		ui.Error("%s is archived (read-only), OneBuild cannot add its workflow there.", repoInfo.FullName)
		os.Exit(1)
	}
	if !repoInfo.Permissions.Push {
		ui.Warn("Your token does not have push access to %s. Adding the workflow will probably fail.", repoInfo.FullName)
	}
	plan.owner, plan.repoName = owner, repoInfo.Name
	plan.branch, plan.repoURL = repoInfo.DefaultBranch, repoInfo.HTMLURL
	plan.appDefault = slugify(repoInfo.Name)

	spinner := ui.NewSpinner()
	spinner.Start("Looking for your Flutter project in the repository...")
	paths, truncated, listErr := client.ListFiles(plan.owner, plan.repoName, plan.branch)
	spinner.Stop()
	if listErr != nil {
		ui.Error("Could not read the repository contents: %s", listErr.Error())
		if ghapi.IsNotFound(listErr) {
			ui.Info("If the repository is empty, push your project first or choose the local folder option.")
		}
		os.Exit(1)
	}
	if truncated {
		ui.Warn("The repository is very large; only part of its file list could be inspected.")
	}

	type candidate struct {
		dir     string
		pubspec project.Pubspec
	}
	var candidates []candidate
	dirs := project.RemoteCandidates(paths)
	if len(dirs) > 12 {
		dirs = dirs[:12]
	}
	spinner.Start("Reading pubspec.yaml files...")
	for _, d := range dirs {
		text, err := client.GetFile(plan.owner, plan.repoName, plan.branch, path.Join(d, "pubspec.yaml"))
		if err != nil {
			continue
		}
		ps := project.ParsePubspec(text)
		if ps.IsFlutter && !ps.IsPlugin {
			candidates = append(candidates, candidate{d, ps})
		}
	}
	spinner.Stop()

	var chosen *candidate
	switch len(candidates) {
	case 0:
		ui.Warn("No Flutter app (pubspec.yaml depending on Flutter) was found in the repository. OneBuild will assume it is in the root.")
	case 1:
		chosen = &candidates[0]
	default:
		labels := make([]string, len(candidates))
		for i, c := range candidates {
			d := c.dir
			if d == "" {
				d = "(repository root)"
			}
			labels[i] = d
		}
		idx := ui.AskChoice("Several Flutter projects were found. Which one should be built?", labels)
		chosen = &candidates[idx]
	}

	if chosen != nil {
		plan.projectDir = chosen.dir
		plan.pubspec = chosen.pubspec
		if chosen.dir != "" {
			ui.Info("Building the Flutter project in ./%s", chosen.dir)
		}
		fvmrc, _ := client.GetFile(plan.owner, plan.repoName, plan.branch, path.Join(chosen.dir, ".fvmrc"))
		fvmCfg, _ := client.GetFile(plan.owner, plan.repoName, plan.branch, path.Join(chosen.dir, ".fvm/fvm_config.json"))
		plan.version, plan.versionWhy = project.DetectFlutterVersion(chosen.pubspec, fvmrc, fvmCfg)
	}
	if plan.version == "" {
		plan.version, plan.versionWhy = "stable", "default"
	}
	return plan
}

// ---- questions --------------------------------------------------------------

func askBuildOptions(opts *workflow.Options, plan projectPlan, targets []string) {
	ui.Step("Build settings")

	if plan.versionWhy == "default" {
		ui.Info("No specific Flutter version found in the project - using the latest stable.")
	} else {
		ui.Info("Flutter %s (from %s)", plan.version, plan.versionWhy)
	}
	for {
		v := strings.TrimSpace(ui.AskString("Flutter version (stable, beta, or e.g. 3.24.5)", plan.version))
		opts.FlutterVersion = v
		if err := (workflow.Options{FlutterVersion: v}).Validate(); err != nil {
			ui.Warn("%s", err.Error())
			continue
		}
		break
	}

	if hasTarget(targets, workflow.TargetAndroidAPK) || hasTarget(targets, workflow.TargetAndroidBundle) ||
		hasTarget(targets, workflow.TargetIOSUnsigned) || hasTarget(targets, workflow.TargetIOSSigned) ||
		hasTarget(targets, workflow.TargetMacOS) {
		for {
			f := strings.TrimSpace(ui.AskString("Build flavor (leave empty if your app has no flavors)", ""))
			opts.Flavor = f
			if err := (workflow.Options{FlutterVersion: opts.FlutterVersion, Flavor: f}).Validate(); err != nil {
				ui.Warn("%s", err.Error())
				continue
			}
			break
		}
	}

	for {
		a := strings.TrimSpace(ui.AskString("Extra `flutter build` arguments, e.g. --dart-define=ENV=prod (empty for none)", ""))
		opts.ExtraArgs = a
		if err := (workflow.Options{FlutterVersion: opts.FlutterVersion, ExtraArgs: a}).Validate(); err != nil {
			ui.Warn("%s", err.Error())
			continue
		}
		break
	}

	if opts.RunBuildRunner {
		ui.Info("build_runner detected - code generation will run before the build.")
	}
}

func askIOSSigning(opts *workflow.Options) {
	ui.Step("iOS signing details")
	for {
		id := strings.ToUpper(strings.TrimSpace(ui.AskString("Your Apple Developer Team ID", "")))
		if err := (workflow.Options{Targets: []string{workflow.TargetIOSSigned}, IOSTeamID: id}).Validate(); err != nil {
			ui.Warn("%s (find it at developer.apple.com/account under Membership)", err.Error())
			continue
		}
		opts.IOSTeamID = id
		break
	}
	methodIdx := ui.AskChoice("Export method for the signed .ipa", []string{
		"ad-hoc (install on registered test devices)",
		"app-store (for App Store Connect upload)",
		"development",
		"enterprise",
	})
	opts.IOSExportMethod = workflow.IOSExportMethods[methodIdx]
}

// ---- upload -----------------------------------------------------------------

func scanLocal(localPath string, haveGit bool) *fsutil.Result {
	limit := int64(fsutil.APIMaxFileSize)
	if haveGit {
		limit = fsutil.DefaultMaxFileSize
	}
	ui.Step("Scanning your project")
	res, err := fsutil.CollectFiles(localPath, limit)
	if err != nil {
		ui.Error("Could not read the project folder: %s", err.Error())
		os.Exit(1)
	}

	// The project's own workflows would also run in the new repository
	// (possibly deploying or failing on missing secrets); OneBuild uploads
	// only its own workflow.
	var kept []fsutil.FileEntry
	skippedWF := 0
	for _, f := range res.Files {
		if strings.HasPrefix(f.RelPath, ".github/workflows/") {
			skippedWF++
			res.TotalSize -= f.Size
			continue
		}
		kept = append(kept, f)
	}
	res.Files = kept
	if skippedWF > 0 {
		ui.Info("Not uploading %d existing workflow file(s) from .github/workflows (OneBuild adds its own).", skippedWF)
	}

	if len(res.Files) == 0 {
		ui.Error("No files found to upload in %s", localPath)
		os.Exit(1)
	}
	ui.Info("%d files, %.1f MB", len(res.Files), float64(res.TotalSize)/1024/1024)
	for i, s := range res.Skipped {
		if i >= 8 {
			ui.Warn("... and %d more skipped files", len(res.Skipped)-8)
			break
		}
		ui.Warn("Skipped %s", s)
	}
	return res
}

// dropSensitive removes keystores, .env files and similar from a scan. Used
// when the repository is public so secrets don't leak.
func dropSensitive(res *fsutil.Result) *fsutil.Result {
	var kept []fsutil.FileEntry
	var dropped []string
	for _, f := range res.Files {
		if f.Sensitive {
			dropped = append(dropped, f.RelPath)
			res.TotalSize -= f.Size
			continue
		}
		kept = append(kept, f)
	}
	res.Files = kept
	if len(dropped) > 0 {
		ui.Warn("Because the repository is public, these secret-looking files were NOT uploaded:")
		for _, d := range dropped {
			fmt.Printf("       - %s\n", d)
		}
		ui.Info("Builds that need them (release signing, .env assets) will fail. Use a private repository for those.")
	}
	return res
}

func publishLocal(client *ghapi.Client, token string, repo *ghapi.Repo, owner, repoName, branch string, scan *fsutil.Result, workflowYAML string) (string, error) {
	extra := map[string][]byte{workflow.WorkflowPath: []byte(workflowYAML)}
	spinner := ui.NewSpinner()

	if gitcli.Available() {
		ui.Info("git found - uploading with git")
		stage, err := os.MkdirTemp("", "onebuild-stage-*")
		if err == nil {
			defer os.RemoveAll(stage)
			spinner.Start("Preparing files...")
			err = fsutil.Stage(scan.Files, extra, stage)
			spinner.Stop()
		}
		if err == nil {
			var execPaths []string
			for _, f := range scan.Files {
				if f.Exec {
					execPaths = append(execPaths, f.RelPath)
				}
			}
			spinner.Start("Pushing your project to GitHub...")
			sha, pushErr := gitcli.PushStaged(stage, repo.CloneURL, token, branch, "OneBuild: initial upload", execPaths)
			spinner.Stop()
			if pushErr == nil {
				return sha, nil
			}
			err = pushErr
		}
		ui.Warn("git upload failed (%s) - falling back to the GitHub API upload method", err.Error())
	}

	var files []ghapi.UploadFile
	for _, f := range scan.Files {
		if f.Size > fsutil.APIMaxFileSize {
			ui.Warn("Skipped %s (too large for the API upload method)", f.RelPath)
			continue
		}
		files = append(files, ghapi.UploadFile{Entry: f})
	}
	files = append(files, ghapi.UploadFile{
		Entry:   fsutil.FileEntry{RelPath: workflow.WorkflowPath},
		Content: []byte(workflowYAML),
	})

	spinner.Start("Uploading files via the GitHub API...")
	sha, err := client.UploadFilesAPI(owner, repoName, branch, files, "OneBuild: initial upload", func(stage string, done, total int) {
		if total > 0 {
			spinner.UpdateMessage(fmt.Sprintf("Uploading files via the GitHub API... (%d/%d)", done, total))
		}
	})
	spinner.Stop()
	return sha, err
}

// ---- failures ---------------------------------------------------------------

func reportFailures(client *ghapi.Client, owner, repoName, headSha string, jobs []ghapi.Job, appName, entryID string, spinner *ui.Spinner) {
	type jobDiagnosis struct {
		JobName     string
		JobURL      string
		Annotations []ghapi.Annotation
		Context     []string
		LogTail     []string
		Hints       []string
	}
	var diagnoses []jobDiagnosis

	ui.Step("Failure details")

	annotationsByJob := map[string][]ghapi.Annotation{}
	checkRuns, checksErr := client.ListCheckRunsForRef(owner, repoName, headSha)
	if checksErr == nil {
		for _, cr := range checkRuns {
			if cr.Conclusion != "failure" || cr.AnnotationsCount == 0 {
				continue
			}
			anns, annErr := client.ListCheckRunAnnotations(owner, repoName, cr.ID)
			if annErr == nil && len(anns) > 0 {
				annotationsByJob[cr.Name] = anns
			}
		}
	}

	for _, j := range jobs {
		if j.Conclusion != "failure" && j.Conclusion != "timed_out" {
			continue
		}
		spinner.Start(fmt.Sprintf("Fetching logs for %s...", j.Name))
		jobLog, logErr := client.DownloadJobLogsText(owner, repoName, j.ID)
		spinner.Stop()

		diag := jobDiagnosis{
			JobName:     j.Name,
			JobURL:      j.HTMLURL,
			Annotations: annotationsByJob[j.Name],
		}
		if logErr == nil {
			diag.Context = errcatalog.ErrorContext(jobLog, 40, 25)
			diag.LogTail = truncateLines(errcatalog.CleanLine(jobLog), 150)
			diag.Hints = errcatalog.Hints(jobLog)
		}
		diagnoses = append(diagnoses, diag)

		fmt.Println()
		ui.Warn("Job failed: %s", j.Name)
		fmt.Printf("     %s\n", j.HTMLURL)

		if len(diag.Annotations) > 0 {
			fmt.Println("     GitHub annotations:")
			for _, a := range diag.Annotations {
				fmt.Printf("       [%s] %s:%d  %s\n", a.AnnotationLevel, a.Path, a.StartLine, a.Message)
			}
		}

		if logErr != nil {
			ui.Warn("Could not fetch the log for this job: %s", logErr.Error())
			continue
		}
		fmt.Println("     Where it went wrong:")
		for _, l := range diag.Context {
			fmt.Printf("       %s\n", l)
		}
		for _, h := range diag.Hints {
			fmt.Println()
			ui.Info("Hint: %s", h)
		}
	}

	if !ui.AskYesNo("Save a PDF of these failures?", false) {
		return
	}
	sections := []errcatalog.Section{
		{Heading: "Failed jobs", Lines: failedJobLines(jobs)},
	}
	for _, diag := range diagnoses {
		var lines []string
		lines = append(lines, diag.JobURL, "")
		for _, h := range diag.Hints {
			lines = append(lines, "Hint: "+h)
		}
		if len(diag.Hints) > 0 {
			lines = append(lines, "")
		}
		if len(diag.Annotations) > 0 {
			lines = append(lines, "GitHub annotations:")
			for _, a := range diag.Annotations {
				lines = append(lines, fmt.Sprintf("- [%s] %s:%d %s", a.AnnotationLevel, a.Path, a.StartLine, a.Message))
			}
			lines = append(lines, "")
		}
		lines = append(lines, "Where it went wrong:")
		lines = append(lines, diag.Context...)
		lines = append(lines, "", "Log tail:")
		lines = append(lines, diag.LogTail...)
		sections = append(sections, errcatalog.Section{Heading: "Job: " + diag.JobName, Lines: lines})
	}
	pdfBytes := errcatalog.GeneratePDF("OneBuild failure report - "+appName, sections)
	pdfPath := filepath.Join(desktopDir(), fmt.Sprintf("onebuild-error-report-%s.pdf", entryID))
	if err := os.WriteFile(pdfPath, pdfBytes, 0644); err != nil {
		ui.Error("Could not write PDF: %s", err.Error())
	} else {
		ui.Success("PDF saved to %s", pdfPath)
	}
}

func mustLogin(client *ghapi.Client) string {
	user, err := client.CurrentUser()
	if err != nil {
		ui.Error("Could not confirm your GitHub username: %s", err.Error())
		os.Exit(1)
	}
	return user.Login
}

func mustOutputDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	dir := filepath.Join(home, "OneBuild-output")
	os.MkdirAll(dir, 0755)
	return dir
}

func desktopDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return mustOutputDir()
	}
	dir := filepath.Join(home, "Desktop")
	if info, statErr := os.Stat(dir); statErr != nil || !info.IsDir() {
		return mustOutputDir()
	}
	return dir
}

// ensureIOSSecrets returns true when the build can go ahead with the signed
// iOS target, false when the user chose to skip it.
func ensureIOSSecrets(client *ghapi.Client, owner, repo string) bool {
	ui.Step("iOS signing secrets")
	for {
		missing, err := client.HasAllSecrets(owner, repo, workflow.IOSSignedRequiredSecrets)
		if err != nil {
			ui.Warn("Could not check repository secrets: %s", err.Error())
			return true
		}
		if len(missing) == 0 {
			ui.Success("All required secrets are present")
			return true
		}
		ui.Warn("This repository is missing %d required secret(s) for signed iOS builds:", len(missing))
		for _, m := range missing {
			fmt.Printf("     - %s\n", m)
		}
		fmt.Println()
		fmt.Println("  Add them at:")
		fmt.Printf("  https://github.com/%s/%s/settings/secrets/actions/new\n", owner, repo)
		fmt.Println()
		fmt.Println("  IOS_CERTIFICATE_BASE64            base64 of your exported .p12 certificate")
		fmt.Println("  IOS_CERTIFICATE_PASSWORD          the password you set when exporting the .p12")
		fmt.Println("  IOS_PROVISIONING_PROFILE_BASE64   base64 of your .mobileprovision file")
		fmt.Println("  KEYCHAIN_PASSWORD                 any password, used only for a temporary CI keychain")
		fmt.Println()
		fmt.Println("  Tip: onebuild ios-cert csr / package can generate and package your")
		fmt.Println("  certificate without a Mac. onebuild ios-cert encode can base64-encode")
		fmt.Println("  your provisioning profile. Run 'onebuild help' for details.")
		fmt.Println()
		fmt.Println("  Or manually: on macOS,  base64 -i certificate.p12 | pbcopy")
		fmt.Println("               on Linux,  base64 -w0 certificate.p12")
		fmt.Println()

		choice := ui.AskChoice("What would you like to do?", []string{
			"I've added them, check again",
			"Skip the signed iOS build and continue",
			"Cancel the whole build",
		})
		switch choice {
		case 0:
			continue
		case 1:
			return false
		default:
			os.Exit(1)
		}
	}
}

func failedJobLines(jobs []ghapi.Job) []string {
	var lines []string
	for _, j := range jobs {
		if j.Conclusion == "failure" || j.Conclusion == "timed_out" {
			lines = append(lines, fmt.Sprintf("- %s (%s)", j.Name, j.HTMLURL))
		}
	}
	if len(lines) == 0 {
		lines = append(lines, "(none)")
	}
	return lines
}

func truncateLines(text string, maxLines int) []string {
	lines := strings.Split(text, "\n")
	if len(lines) <= maxLines {
		return lines
	}
	return lines[len(lines)-maxLines:]
}
