// utils/git_helpers.go

package utils

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Create constant Error messages
const (
	SuccessfullClone = iota
	SkippedClone
	FailedClone
	SwitchedBranch
)

// IsGitRepository checks if a directory is a git repository
func IsGitRepository(dir string) bool {
	gitDir := filepath.Join(dir, ".git")
	_, err := os.Stat(gitDir)
	return err == nil
}

// FindGitRepositories Get a slice of all the found git repositories at the given root
func FindGitRepositories(root string) []string {
	var gitRepos []string

	// Use an anonymous function to  check each file found relative to the given root
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err // Return any error encountered during walking
		}
		if info.IsDir() && IsGitRepository(path) {
			gitRepos = append(gitRepos, path)
		}
		return nil // Continue walking
	})
	if err != nil {
		PrintErrorMsg(fmt.Sprintf("Error: %s", err))
	}
	return gitRepos
}

// RunGitCmd Helper method to execute a git command
func RunGitCmd(path string, gitCmd string, envConfig []string, args ...string) (string, error) {
	cmdArgs := append([]string{"-c", "color.ui=always", gitCmd}, args...)
	cmd := exec.Command("git", cmdArgs...)
	cmd.Env = append(os.Environ(), envConfig...)
	cmd.Dir = path

	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(string(output)))
	}
	return string(output), nil
}

// GetGitStatus Execute git status in a given path
func GetGitStatus(path string, plainStatus bool) string {
	var statusArgs []string
	if plainStatus {
		statusArgs = []string{"-sb"}
	}
	output, err := RunGitCmd(path, "status", nil, statusArgs...)
	if err != nil {
		PrintErrorMsg(fmt.Sprintf("Failed to check Git status of %s. Error: %s", path, err))
	}
	return output
}

// GetGitBranch Get current git branch in a given path
func GetGitBranch(path string) string {
	output, err := RunGitCmd(path, "branch", nil, "--show-current")
	if err != nil {
		PrintErrorMsg(fmt.Sprintf("Failed to get current Git branch of %s. Error: %s", path, err))
	}
	if output != "" {
		return strings.TrimSpace(output)
	}
	checkTagArgs := []string{"--points-at", "HEAD"}
	output, err = RunGitCmd(path, "tag", nil, checkTagArgs...)
	if err != nil {
		PrintErrorMsg(fmt.Sprintf("Failed to get current Git branch of %s. Error: %s", path, err))
	}
	return strings.TrimSpace(output)
}

func GetGitCommitSha(path string) string {
	cmdArgs := []string{"--verify", "HEAD"}
	output, err := RunGitCmd(path, "rev-parse", nil, cmdArgs...)
	if err != nil {
		PrintErrorMsg(fmt.Sprintf("Failed to get current Git commit of %s. Error: %s", path, err))
	}
	return strings.TrimSpace(output)
}

func GetGitRemoteURL(path string) string {
	cmdArgs := []string{"get-url", "origin"}
	output, err := RunGitCmd(path, "remote", nil, cmdArgs...)
	if err != nil {
		PrintErrorMsg(fmt.Sprintf("Failed to get URL for the origin remote of %s. Error: %s", path, err))
	}
	return strings.TrimSpace(output)
}

// HasGitRemote Check if a given remote is configured in a git repository
func HasGitRemote(path string, remote string) bool {
	_, err := RunGitCmd(path, "remote", nil, "get-url", remote)
	return err == nil
}

// GetCurrentBranch Get the checked out branch of a given path.
// It returns an empty string when HEAD is detached.
func GetCurrentBranch(path string) string {
	output, err := RunGitCmd(path, "branch", nil, "--show-current")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(output)
}

// PullGitRepo Execute git pull in a given path.
// An optional remote name can be given to pull from that remote instead of
// the one configured for the current branch.
func PullGitRepo(path string, remote ...string) string {
	var pullArgs []string
	if len(remote) > 0 && remote[0] != "" {
		remoteName := remote[0]
		if !HasGitRemote(path, remoteName) {
			PrintErrorMsg(fmt.Sprintf("Failed to pull Git repository %s. Error: remote '%s' is not configured", path, remoteName))
			return ""
		}
		branch := GetCurrentBranch(path)
		if branch == "" {
			PrintErrorMsg(fmt.Sprintf("Failed to pull Git repository %s. Error: HEAD is detached, unable to determine the branch to pull from remote '%s'", path, remoteName))
			return ""
		}
		// git refuses to pull from a remote that is not the one configured for
		// the current branch unless the branch is given explicitly.
		pullArgs = []string{remoteName, branch}
	}
	output, err := RunGitCmd(path, "pull", nil, pullArgs...)
	if err != nil {
		PrintErrorMsg(fmt.Sprintf("Failed to pull Git repository %s. Error: %s", path, err))
	}
	return output
}

// StashGitRepo Execute git stash in a given path
func StashGitRepo(path string, stashCmd string) string {
	output, err := RunGitCmd(path, "stash", nil, []string{stashCmd}...)
	if err != nil {
		PrintErrorMsg(fmt.Sprintf("Failed to run stash with %s Git repository %s. Error: %s", stashCmd, path, err))
	}
	return output
}

// SyncGitRepo Handle syncronization of a git repo.
// An optional remote name can be given to pull from that remote.
func SyncGitRepo(path string, remote ...string) string {
	output := StashGitRepo(path, "push")
	output += PullGitRepo(path, remote...)
	if StashGitRepo(path, "list") != "" {
		output += StashGitRepo(path, "pop")
	}
	return output
}

// IsGitURLValid Check if a git URL is reachable
func IsGitURLValid(url string, version string, enablePrompt bool) (bool, error) {
	var envConfig []string
	if enablePrompt {
		envConfig = []string{"GIT_TERMINAL_PROMPT=1"}
	} else {
		envConfig = []string{"GIT_TERMINAL_PROMPT=0"}
	}

	var urlArgs []string
	var output string
	var err error

	if IsValidSha(version) {
		err = fmt.Errorf("validation of URL given a commit SHA is currently not supported")
	} else {
		if version == "" {
			urlArgs = []string{url}
		} else {
			urlArgs = []string{url, version}
		}
		output, err = RunGitCmd(".", "ls-remote", envConfig, urlArgs...)
	}
	if err != nil || len(output) == 0 {
		return false, err
	}
	return true, nil
}

// GetGitLog Get logs for a given git repository
func GetGitLog(path string, oneline bool, numCommits int) string {
	var cmdArgs []string

	if oneline {
		cmdArgs = []string{"-n", strconv.Itoa(numCommits), "--oneline"}
	} else {
		cmdArgs = []string{"-n", strconv.Itoa(numCommits)}
	}

	output, err := RunGitCmd(path, "log", nil, cmdArgs...)
	if err != nil {
		PrintErrorMsg(fmt.Sprintf("Failed to check Git log of %s. Error: %s", path, err))
	}
	return output
}

// GitSwitch Switch version for a given git repository
func GitSwitch(path string, branch string, createBranch bool, detachHead bool) (string, error) {

	cmdArgs := []string{}

	if detachHead {
		cmdArgs = append(cmdArgs, "--detach")
	} else if createBranch {
		cmdArgs = append(cmdArgs, "--create")
	}
	cmdArgs = append(cmdArgs, branch)

	output, err := RunGitCmd(path, "switch", nil, cmdArgs...)
	if err != nil {
		switchError := fmt.Errorf("failed to switch branch of repository %s to %s. Error: %s", path, branch, err)
		return "", switchError
	}
	return output, nil
}

// IsValidSha Check if sha given is a valid SHA1
func IsValidSha(sha string) bool {
	shaRegex := regexp.MustCompile(`^[a-fA-F0-9]{7,40}$`)
	return shaRegex.MatchString(sha)

}

// fetchMissingSha Fetch the commit of a given SHA if an existing repository lacks it
func fetchMissingSha(path string, sha string, envConfig []string) error {
	if _, err := RunGitCmd(path, "cat-file", nil, "-e", sha+"^{commit}"); err == nil {
		return nil
	}
	shallowOutput, err := RunGitCmd(path, "rev-parse", nil, "--is-shallow-repository")
	if err != nil {
		return err
	}
	// Shallow clones only track the default branch, so request all of them
	fetchArgs := []string{"origin", "+refs/heads/*:refs/remotes/origin/*"}
	if strings.TrimSpace(shallowOutput) == "true" {
		if len(sha) == 40 {
			if _, err := RunGitCmd(path, "fetch", envConfig, "--depth", "1", "origin", sha); err == nil {
				return nil
			}
		}
		fetchArgs = append([]string{"--unshallow"}, fetchArgs...)
	}
	_, err = RunGitCmd(path, "fetch", envConfig, fetchArgs...)
	return err
}

// updateSubmodules Check out the submodule versions expected by the current commit
func updateSubmodules(path string, envConfig []string, extraArgs ...string) error {
	cmdArgs := append([]string{"update", "--init", "--recursive"}, extraArgs...)
	if _, err := RunGitCmd(path, "submodule", envConfig, cmdArgs...); err != nil {
		return fmt.Errorf("failed to update submodules of %s. Error: %w", path, err)
	}
	return nil
}

// shallowCloneSha Clone only the commit of a given full SHA
func shallowCloneSha(url string, sha string, clonePath string, envConfig []string, recurseSubmodules bool) error {
	if _, err := RunGitCmd(".", "init", envConfig, clonePath); err != nil {
		return err
	}
	if _, err := RunGitCmd(clonePath, "remote", envConfig, "add", "origin", url); err != nil {
		return err
	}
	if _, err := RunGitCmd(clonePath, "fetch", envConfig, "--depth", "1", "origin", sha); err != nil {
		return err
	}
	if _, err := GitSwitch(clonePath, sha, false, true); err != nil {
		return err
	}
	if recurseSubmodules {
		return updateSubmodules(clonePath, envConfig, "--depth", "1")
	}
	return nil
}

// GitClone Clone a given repository URL
func GitClone(url string, version string, clonePath string, overwriteExisting bool, shallowClone bool, enablePrompt bool, recurseSubmodules bool) int {

	// Check if clonePath exists
	var skip_clone bool = false
	if _, err := os.Stat(clonePath); err == nil {
		if !overwriteExisting {
			skip_clone = true
		} else {
			// Remove existing clonePath
			if err := os.RemoveAll(clonePath); err != nil {
				PrintErrorMsg(fmt.Sprintf("Failed to remove existing cloning path %s. Error: %s\n", clonePath, err))
				panic(err)
			}
		}
	}

	var envConfig []string
	if enablePrompt {
		envConfig = []string{"GIT_TERMINAL_PROMPT=1"}
	} else {
		envConfig = []string{"GIT_TERMINAL_PROMPT=0"}
	}

	var cmdArgs []string

	versionIsSha := IsValidSha(version)
	if shallowClone && versionIsSha && !skip_clone {
		// Servers only serve commits by their full SHA
		if len(version) == 40 {
			if err := shallowCloneSha(url, version, clonePath, envConfig, recurseSubmodules); err == nil {
				return SuccessfullClone
			}
			if err := os.RemoveAll(clonePath); err != nil {
				PrintErrorMsg(fmt.Sprintf("Failed to remove incomplete clone %s. Error: %s", clonePath, err))
				return FailedClone
			}
		}
		// A shallow clone of the default branch may not contain the commit
		shallowClone = false
	}

	if version == "" || versionIsSha {
		cmdArgs = []string{url, clonePath}
	} else {
		cmdArgs = []string{url, "--branch", version, clonePath}
	}

	if shallowClone {
		cmdArgs = append(cmdArgs, "--depth", "1")
	}
	// Submodules of a SHA are updated after switching to it
	if recurseSubmodules && !versionIsSha {
		cmdArgs = append(cmdArgs, "--recurse-submodules")
		if shallowClone {
			cmdArgs = append(cmdArgs, "--shallow-submodules")
		}
	}
	if !skip_clone {
		if _, err := RunGitCmd(".", "clone", envConfig, cmdArgs...); err != nil {
			PrintErrorMsg(fmt.Sprintf("Failed to clone %s. Error: %s", clonePath, err))
			return FailedClone
		}
	}

	if skip_clone && (GetGitCommitSha(clonePath) == version || GetGitBranch(clonePath) == version) {
		if versionIsSha && recurseSubmodules {
			if err := updateSubmodules(clonePath, envConfig); err != nil {
				PrintErrorMsg(err.Error())
				return FailedClone
			}
		}
		return SkippedClone
	}

	if versionIsSha {
		// Without its own .git, git would act on a parent repository
		if skip_clone && IsGitRepository(clonePath) {
			if err := fetchMissingSha(clonePath, version, envConfig); err != nil {
				PrintErrorMsg(fmt.Sprintf("Failed to fetch %s in %s. Error: %s", version, clonePath, err))
				return FailedClone
			}
		}
		if _, err := GitSwitch(clonePath, version, false, true); err != nil {
			PrintErrorMsg(err.Error())
			return FailedClone
		}
		if recurseSubmodules {
			if err := updateSubmodules(clonePath, envConfig); err != nil {
				PrintErrorMsg(err.Error())
				return FailedClone
			}
		}
		if skip_clone {
			return SwitchedBranch
		}
	} else if skip_clone {
		if _, err := GitSwitch(clonePath, version, false, false); err != nil {
			PrintErrorMsg(err.Error())
			return FailedClone
		}
		return SwitchedBranch
	}

	return SuccessfullClone
}

// PrintGitLog Pretty print logs for a given git repository
func PrintGitLog(path string, oneline bool, numCommits int) {
	repoLogs := GetGitLog(path, oneline, numCommits)
	PrintRepoEntry(path, string(repoLogs))
}

// PrintGitStatus Pretty print status for a given git repository
func PrintGitStatus(path string, skipEmpty bool, plainStatus bool) {
	repoStatus := GetGitStatus(path, plainStatus)

	if plainStatus {
		if skipEmpty && strings.Count(repoStatus, "\n") <= 1 {
			return
		}
	} else {
		if skipEmpty && strings.Contains(repoStatus, "working tree clean") {
			return
		}
	}

	PrintRepoEntry(path, string(repoStatus))
}

// PrintGitPull Pretty print git pull output for a given git repository
func PrintGitPull(path string, remote ...string) {
	pullMsg := PullGitRepo(path, remote...)

	PrintRepoEntry(path, string(pullMsg))
}

// PrintGitSync Pretty print git sync output for a given git repository
func PrintGitSync(path string, remote ...string) {
	syncMsg := SyncGitRepo(path, remote...)

	PrintRepoEntry(path, string(syncMsg))
}

// PrintCheckGit Pretty print git url validation
func PrintCheckGit(path string, url string, version string, enablePrompt bool) bool {
	var checkMsg string
	var isURLValid bool
	if isURLValid, err := IsGitURLValid(url, version, enablePrompt); !isURLValid {
		checkMsg = fmt.Sprintf("%sFailed to contact git repository '%s' with version '%s'. Error: %v%s\n", RedColor, url, version, err, ResetColor)
	} else {
		checkMsg = fmt.Sprintf("Successfully contact git repository '%s' with version '%s'\n", url, version)
	}
	PrintRepoEntry(path, checkMsg)
	return isURLValid
}

// PrintGitClone Pretty print git clone
func PrintGitClone(url string, version string, path string, overwriteExisting bool, shallowClone bool, enablePrompt bool, recurseSubmodules bool) bool {
	var cloneMsg string
	var cloneSuccessful bool
	statusClone := GitClone(url, version, path, overwriteExisting, shallowClone, enablePrompt, recurseSubmodules)
	switch statusClone {
	case SuccessfullClone:
		cloneMsg = fmt.Sprintf("Successfully cloned git repository '%s' with version '%s'\n", url, version)
		cloneSuccessful = true
	case SkippedClone:
		cloneMsg = fmt.Sprintf("%sSkipped cloning existing git repository '%s'%s\n", OrangeColor, url, ResetColor)
		cloneSuccessful = true
	case FailedClone:
		cloneMsg = fmt.Sprintf("%sFailed to clone git repository '%s' with version '%s'%s\n", RedColor, url, version, ResetColor)
		cloneSuccessful = false
	case SwitchedBranch:
		cloneMsg = fmt.Sprintf("Successfully switched to version '%s' in existing git repository '%s'\n", version, url)
		cloneSuccessful = true
	default:
		panic("Unexpected behavior!")
	}
	PrintRepoEntry(path, cloneMsg)
	return cloneSuccessful
}

// PrintGitSwitch Pretty print git switch
func PrintGitSwitch(path string, branch string, createBranch bool, detachHead bool) bool {
	switchMsg, err := GitSwitch(path, branch, createBranch, detachHead)
	if err == nil {
		PrintRepoEntry(path, string(switchMsg))
		return true
	}
	errorMsg := fmt.Sprintf("%sError: '%s'%s\n", RedColor, err, ResetColor)
	PrintRepoEntry(path, string(errorMsg))
	return false
}
