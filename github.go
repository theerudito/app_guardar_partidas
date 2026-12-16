package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func githubConfigError() error {
	var missing []string
	for _, key := range []string{"GITHUB_USER", "GITHUB_TOKEN", "GITHUB_REPO"} {
		if os.Getenv(key) == "" {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing GitHub configuration: %s; set these keys in .env (or the environment)", strings.Join(missing, ", "))
	}
	return nil
}

func copyToGithub(pathDropbox string, logPath string) error {
	if err := githubConfigError(); err != nil {
		return err
	}
	githubUser := os.Getenv("GITHUB_USER")
	githubToken := os.Getenv("GITHUB_TOKEN")
	repoName := os.Getenv("GITHUB_REPO")

	if err := createGithubRepo(githubToken, repoName); err != nil {
		return fmt.Errorf("create GitHub repository: %w", err)
	}

	remoteURL := fmt.Sprintf("https://github.com/%s/%s.git", githubUser, repoName)
	return uploadBackup(pathDropbox, logPath, remoteURL, githubUser, githubToken)
}

// uploadBackup builds a new commit on the remote tip, never on the backup folder's
// potentially unrelated local Git history. Only current top-level ZIPs are copied.
func uploadBackup(source, logPath, remoteURL, user, token string) error {
	entries, err := os.ReadDir(source)
	if err != nil {
		return fmt.Errorf("read backup folder: %w", err)
	}
	var names []string
	for _, entry := range entries {
		if !strings.EqualFold(filepath.Ext(entry.Name()), ".zip") {
			continue
		}
		info, err := os.Lstat(filepath.Join(source, entry.Name()))
		if err != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("backup artifact %q is not a regular file", entry.Name())
		}
		names = append(names, entry.Name())
	}
	if len(names) == 0 {
		return fmt.Errorf("no ZIP backup artifacts to upload")
	}

	dir, err := os.MkdirTemp("", "guardar-partidas-upload-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	repo := filepath.Join(dir, "repo")
	if err := os.Mkdir(repo, 0700); err != nil {
		return err
	}

	// Git invokes this executable only in askpass mode. No shell script or
	// token-bearing command line, remote URL, or persisted Git config is needed.
	askpass, err := os.Executable()
	if err != nil {
		return err
	}
	env := backupGitEnvironment(askpass, user, token)
	git := func(args ...string) (string, error) {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = env
		output, err := cmd.CombinedOutput()
		if err != nil {
			// Remote servers may echo supplied credentials in their diagnostics.
			message := strings.ReplaceAll(string(output), token, "[redacted]")
			if token == "" {
				message = string(output)
			}
			return "", fmt.Errorf("git %s failed: %s: %w", args[0], strings.TrimSpace(message), err)
		}
		return string(output), nil
	}
	if _, err := git("init", "-q"); err != nil {
		return err
	}
	if _, err := git("config", "user.name", user); err != nil {
		return err
	}
	if _, err := git("config", "user.email", fmt.Sprintf("%s@users.noreply.github.com", user)); err != nil {
		return err
	}
	if _, err := git("remote", "add", "origin", remoteURL); err != nil {
		return err
	}
	heads, err := git("ls-remote", "--heads", "origin")
	if err != nil {
		return err
	}
	hasMain := false
	for _, line := range strings.Split(strings.TrimSpace(heads), "\n") {
		if strings.HasSuffix(line, "\trefs/heads/main") {
			hasMain = true
		}
	}
	if heads != "" && !hasMain {
		return fmt.Errorf("remote has history but no main branch; upload refused")
	}
	if hasMain {
		if _, err := git("fetch", "origin", "refs/heads/main"); err != nil {
			return err
		}
		if _, err := git("checkout", "-q", "-b", "main", "FETCH_HEAD"); err != nil {
			return err
		}
	} else if _, err := git("checkout", "-q", "-b", "main"); err != nil {
		return err
	}

	for _, name := range names {
		destination := filepath.Join(repo, name)
		if info, err := os.Lstat(destination); err == nil {
			if !info.Mode().IsRegular() {
				return fmt.Errorf("remote artifact path %q is not a regular file; upload refused", name)
			}
		} else if !os.IsNotExist(err) {
			return err
		}
		input, err := os.Open(filepath.Join(source, name))
		if err != nil {
			return err
		}
		output, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
		if err != nil {
			input.Close()
			return err
		}
		_, copyErr := io.Copy(output, input)
		closeErr := output.Close()
		input.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
		if _, err := git("add", "-f", "--", name); err != nil {
			return err
		}
	}
	staged, err := git("diff", "--cached", "--name-only")
	if err != nil {
		return err
	}
	if strings.TrimSpace(staged) == "" {
		return nil
	}
	if _, err := git("commit", "-q", "-m", "Update backup artifacts"); err != nil {
		return err
	}
	// A concurrent update rejects this non-forced push rather than rewriting it.
	if _, err := git("push", "origin", "HEAD:refs/heads/main"); err != nil {
		return fmt.Errorf("remote changed or push failed; upload refused: %w", err)
	}
	logsManager(logPath, "INFO", "Backup artifacts uploaded to GitHub")
	return nil
}

func gitAskpass(out io.Writer, args []string) {
	if len(args) > 0 && strings.Contains(strings.ToLower(args[0]), "username") {
		fmt.Fprint(out, os.Getenv("BACKUP_GIT_USER"))
		return
	}
	fmt.Fprint(out, os.Getenv("BACKUP_GIT_TOKEN"))
}

func backupGitEnvironment(askpass, user, token string) []string {
	var env []string
	for _, variable := range os.Environ() {
		key, _, _ := strings.Cut(variable, "=")
		key = strings.ToUpper(key)
		// Drop caller-supplied Git config and transport diagnostics: curl
		// tracing can write authorization headers outside captured stderr.
		if key == "GIT_CONFIG" || key == "GIT_CONFIG_COUNT" || key == "GIT_CONFIG_PARAMETERS" ||
			key == "GIT_CONFIG_GLOBAL" || key == "GIT_CONFIG_SYSTEM" ||
			key == "GIT_CONFIG_NOSYSTEM" || key == "GIT_ASKPASS" ||
			key == "GIT_TEMPLATE_DIR" ||
			strings.HasPrefix(key, "GIT_TRACE") ||
			key == "GIT_CURL_VERBOSE" || key == "CURL_VERBOSE" ||
			key == "GIT_HTTP_TRACE" || key == "GIT_HTTP_VERBOSE" ||
			key == "GIT_TRANSPORT_HELPER_DEBUG" ||
			key == "GIT_TERMINAL_PROMPT" || key == "BACKUP_GIT_ASKPASS_MODE" ||
			key == "BACKUP_GIT_USER" || key == "BACKUP_GIT_TOKEN" ||
			strings.HasPrefix(key, "GIT_CONFIG_KEY_") ||
			strings.HasPrefix(key, "GIT_CONFIG_VALUE_") {
			continue
		}
		env = append(env, variable)
	}
	return append(env,
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=credential.helper", "GIT_CONFIG_VALUE_0=",
		"GIT_TERMINAL_PROMPT=0", "GIT_ASKPASS="+askpass, "BACKUP_GIT_ASKPASS_MODE=1",
		"BACKUP_GIT_USER="+user, "BACKUP_GIT_TOKEN="+token)
}

func createGithubRepo(token, repo string) error {
	url := "https://api.github.com/user/repos"

	body := map[string]interface{}{
		"name":    repo,
		"private": false,
	}

	jsonData, err := json.Marshal(body)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 201 {
		fmt.Println("✅ Repo creado en GitHub")
		return nil
	}

	if resp.StatusCode == 422 {
		fmt.Println("ℹ️ Repo ya existe en GitHub")
		return nil
	}

	bodyBytes, _ := io.ReadAll(resp.Body)
	return fmt.Errorf("github api (%d): %s", resp.StatusCode, strings.ReplaceAll(string(bodyBytes), token, "[redacted]"))
}
