# Security

OneBuild runs only on your machine and talks only to api.github.com. Your GitHub token is stored encrypted in `~/.onebuild`.

Please report vulnerabilities privately through GitHub's "Report a vulnerability" button on the repository's Security tab rather than a public issue.

Tips: use a token with only the `repo` and `workflow` scopes, prefer private repositories, and revoke the token at https://github.com/settings/tokens if you stop using OneBuild.
