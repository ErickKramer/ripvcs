package test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"ripvcs/utils"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	// Create temporary directories and files for testing
	createTestFiles()

	// Run tests
	exitVal := m.Run()

	cleanupTestFiles()

	// Exit with the appropriate exit code
	os.Exit(exitVal)
}

func createTestFiles() {
	// Create root directory
	path := "/tmp/testdata/valid_repo/"
	err := os.MkdirAll(path, 0755)
	if err != nil {
		panic(err)
	}
	cmd := exec.Command("git", "init")
	cmd.Dir = path
	_, err = cmd.CombinedOutput()
	if err != nil {
		panic(err)
	}

	// Create nested directories and .git repository
	path = "/tmp/testdata/normal_dir/another_repo/"
	err = os.MkdirAll(path, 0755)
	if err != nil {
		panic(err)
	}
	cmd = exec.Command("git", "init")
	cmd.Dir = path
	_, err = cmd.CombinedOutput()
	if err != nil {
		panic(err)
	}
}

func cleanupTestFiles() {
	err := os.RemoveAll("/tmp/testdata")
	if err != nil {
		panic(err)
	}
}

func TestIsGitRepository(t *testing.T) {
	if !utils.IsGitRepository("/tmp/testdata/valid_repo") {
		t.Errorf("Expected ./valid_repo to be a Git repository")
	}

	if utils.IsGitRepository("/tmp/testdata/normal_dir") {
		t.Errorf("Expected ./normal_dir to not be a Git repository")
	}
}

func TestFindGitRepos(t *testing.T) {
	foundRepos := utils.FindGitRepositories("/tmp/testdata")
	if len(foundRepos) != 2 {
		t.Errorf("Expected two git repositories relative to this test file, but got %v", len(foundRepos))
	}
}

func TestGitStatus(t *testing.T) {
	if utils.GetGitStatus("/tmp/testdata/valid_repo", false) == "" {
		t.Errorf("Failed to check status of a valid repository")
	}
	if utils.GetGitStatus("/tmp/testdata/valid_repo", true) == "" {
		t.Errorf("Failed to check status of a valid repository")
	}
}

func TestGetGitBranch(t *testing.T) {
	testingBranch := "jazzy"
	repoPath := "/tmp/testdata/demos_branch"
	if utils.GitClone("https://github.com/ros2/demos.git", testingBranch, repoPath, true, false, false, false) != utils.SuccessfullClone {
		t.Errorf("Expected to successfully clone git repository")
	}
	if utils.GetGitBranch(repoPath) != testingBranch {
		t.Errorf("Failed to get main branch for valid git repository")
	}
	testingTag := "0.34.0"
	if utils.GitClone("https://github.com/ros2/demos.git", testingTag, repoPath, true, false, false, false) != utils.SuccessfullClone {
		t.Errorf("Expected to successfully clone git repository")
	}
	obtainedTag := utils.GetGitBranch(repoPath)
	if obtainedTag != testingTag {
		t.Errorf("Failed to get tag for the cloned repository. Got %s", obtainedTag)
	}
}

func TestGetGitCommitSha(t *testing.T) {
	testingSha := "839b622bc40ec62307d6ba0615adb9b8bd1cbc30"
	repoPath := "/tmp/testdata/demos_sha"
	if utils.GitClone("https://github.com/ros2/demos.git", testingSha, repoPath, false, false, false, false) != utils.SuccessfullClone {
		t.Errorf("Expected to successfully clone git repository")
	}
	if utils.GetGitCommitSha(repoPath) != testingSha {
		t.Errorf("Failed to get commit sha of the cloned git repository")
	}
}

func TestGetGitRemoteURL(t *testing.T) {
	repoPath := "/tmp/testdata/demos_url"
	remoteUrl := "https://github.com/ros2/demos.git"
	if utils.GitClone(remoteUrl, "", repoPath, false, false, false, false) != utils.SuccessfullClone {
		t.Errorf("Expected to successfully clone git repository")
	}
	if utils.GetGitRemoteURL(repoPath) != remoteUrl {
		t.Errorf("Failed to get remote URL for the git repository")
	}
}

func TestGitPull(t *testing.T) {
	repoPath := "/tmp/testdata/demos_pull"
	if utils.GitClone("https://github.com/ros2/demos.git", "rolling", repoPath, false, false, false, false) != utils.SuccessfullClone {
		t.Errorf("Expected to successfully clone git repository")
	}
	msg := utils.PullGitRepo(repoPath)
	if strings.TrimSpace(msg) != "Already up to date." {
		t.Errorf("Failed to pull valid repository. Obtained %s", msg)
	}
}

func TestGitLog(t *testing.T) {
	if utils.GetGitLog(".", false, 5) == "" {
		t.Errorf("Failed to check logs of a valid repository")
	}

	if utils.GetGitLog(".", true, 5) == "" {
		t.Errorf("Failed to check logs of a valid repository")
	}
}

func TestCheckGitUrl(t *testing.T) {
	if valid, err := utils.IsGitURLValid("https://github.com/ros2/demosasdasd.git", "rolling", false); valid {
		t.Errorf("Expected to return invalid URL. Error %v", err)
	}
	if valid, err := utils.IsGitURLValid("https://github.com/ros2/demos.git", "rolling", false); !valid {
		t.Errorf("Expected to return valid URL given a branch. Error %v", err)
	}
	if valid, err := utils.IsGitURLValid("https://github.com/ros2/demos.git", "", false); !valid {
		t.Errorf("Expected to return valid URL given no branch. Error %v", err)
	}
	if valid, err := utils.IsGitURLValid("https://github.com/ros2/demos.git", "0.34.0", false); !valid {
		t.Errorf("Expected to return valid URL given a tag. Error %v", err)
	}
	if valid, err := utils.IsGitURLValid("https://github.com/ros2/demos.git", "839b622bc40ec62307d6ba0615adb9b8bd1cbc30", false); valid {
		t.Errorf("Expected to return invalid URL given a commit SHA. Error %v", err)
	}
}

func TestIsValidCommitSha(t *testing.T) {
	if !utils.IsValidSha("e69de29bb2d1d6434b8b29ae775ad8c2e48c5391") {
		t.Errorf("Expected to return valid SHA")
	}
	if !utils.IsValidSha("839b622") {
		t.Errorf("Expected to return valid SHA")
	}
	if utils.IsValidSha("INVALIDSHA123456789012345678901234567890") {
		t.Errorf("Expected to return invalid SHA")
	}
	if utils.IsValidSha("11111111111111111111111111111111111111111") {
		t.Errorf("Expected to return invalid SHA. Invalid length (41 chars)")
	}
	if utils.IsValidSha("") {
		t.Errorf("Expected to return invalid SHA. Invalid length (0 chars)")
	}
	if utils.IsValidSha("999999") {
		t.Errorf("Expected to return invalid SHA. Invalid length (6 chars)")
	}
}

func TestCloneGitRepo(t *testing.T) {
	repoPath := "/tmp/testdata/demos_clone"
	if utils.GitClone("https://github.com/ros2/demos.git", "rolling", repoPath, false, false, false, false) != utils.SuccessfullClone {
		t.Errorf("Expected to successfully clone git repository")
	}
	if utils.GitClone("https://github.com/ros2/ros2cli", "", "/tmp/testdata/ros2cli", false, false, false, false) != utils.SuccessfullClone {
		t.Errorf("Expected to successfully clone git repository")
	}
	if utils.GitClone("https://github.com/ros2/sadasdasd.git", "", "/tmp/testdata/sdasda", false, false, false, false) != utils.FailedClone {
		t.Errorf("Expected to fail to clone git repository")
	}
	if utils.GitClone("https://github.com/ros2/demos.git", "rolling", repoPath, false, false, false, false) != utils.SkippedClone {
		t.Errorf("Expected to skip to clone git repository")
	}
	if utils.GitClone("https://github.com/ros2/demos.git", "", repoPath, true, false, false, false) != utils.SuccessfullClone {
		t.Errorf("Expected to overwrite found git repository")
	}
	if utils.GitClone("https://github.com/ros2/demos.git", "jazzy", repoPath, false, false, false, false) != utils.SwitchedBranch {
		t.Errorf("Expected to successfully to switch to a branch")
	}
	if utils.GitClone("https://github.com/ros2/demos.git", "", repoPath, true, true, false, false) != utils.SuccessfullClone {
		t.Errorf("Expected to successfully to clone git repository with shallow enabled")
	}
	if utils.GitClone("https://github.com/cyberbotics/webots_ros2.git", "", "/tmp/testdata/webots_ros2", false, false, false, true) != utils.SuccessfullClone {
		t.Errorf("Expected to successfully to clone git repository with submodules")
	}
	if utils.GitClone("https://github.com/cyberbotics/webots_ros2.git", "", "/tmp/testdata/webots_ros2", true, true, false, true) != utils.SuccessfullClone {
		t.Errorf("Expected to successfully to clone git repository with submodules and shallow enabled")
	}
	count, err := utils.RunGitCmd(repoPath, "rev-list", nil, []string{"--all", "--count"}...)
	if err != nil || strings.TrimSpace(count) != "1" {
		t.Errorf("Expected to have a shallow clone of the git repository")
	}

	testingSha := "839b622bc40ec62307d6ba0615adb9b8bd1cbc30"
	if utils.GitClone("https://github.com/ros2/demos.git", testingSha, repoPath, true, false, false, false) != utils.SuccessfullClone {
		t.Errorf("Expected to successfully clone git repository given a SHA")
	}
}

func runGit(t *testing.T, path string, args ...string) string {
	t.Helper()
	args = append([]string{"-C", path, "-c", "user.name=test", "-c", "user.email=test@test", "-c", "commit.gpgsign=false"}, args...)
	output, err := exec.Command("git", args...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %s", args, output)
	}
	return strings.TrimSpace(string(output))
}

// commitEmpty Create an empty commit and return its SHA
func commitEmpty(t *testing.T, path string, msg string) string {
	t.Helper()
	runGit(t, path, "commit", "--allow-empty", "-m", msg)
	return runGit(t, path, "rev-parse", "HEAD")
}

func setProtocolVersion(t *testing.T, version string) {
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "protocol.version")
	t.Setenv("GIT_CONFIG_VALUE_0", version)
}

func TestShallowCloneGivenSha(t *testing.T) {
	remotePath := t.TempDir()
	runGit(t, remotePath, "init")
	commitEmpty(t, remotePath, "first")
	pinnedSha := commitEmpty(t, remotePath, "pinned")
	commitEmpty(t, remotePath, "newest")

	tests := []struct {
		name            string
		version         string
		protocolVersion string
		expectedCommits string
	}{
		{"full sha is shallow", pinnedSha, "2", "1"},
		{"short sha falls back to full clone", pinnedSha[:10], "2", "2"},
		// Protocol v0 servers refuse to serve unadvertised commits by default
		{"refused fetch falls back to full clone", pinnedSha, "0", "2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setProtocolVersion(t, tt.protocolVersion)

			repoPath := filepath.Join(t.TempDir(), "clone")
			if utils.GitClone("file://"+remotePath, tt.version, repoPath, false, true, false, false) != utils.SuccessfullClone {
				t.Fatalf("Expected to successfully clone git repository given a SHA with shallow enabled")
			}
			if sha := utils.GetGitCommitSha(repoPath); sha != pinnedSha {
				t.Errorf("Expected HEAD at %s. Got %s", pinnedSha, sha)
			}
			count, err := utils.RunGitCmd(repoPath, "rev-list", nil, "HEAD", "--count")
			if err != nil || strings.TrimSpace(count) != tt.expectedCommits {
				t.Errorf("Expected %s commits. Got %s", tt.expectedCommits, count)
			}
		})
	}
}

func TestSwitchExistingCloneToMissingSha(t *testing.T) {
	tests := []struct {
		name            string
		shallow         bool
		shortSha        bool
		protocolVersion string
		expectedCommits string
	}{
		{"shallow clone stays shallow", true, false, "2", "1"},
		{"shallow clone given short sha", true, true, "2", "3"},
		{"shallow clone with refused fetch", true, false, "0", "3"},
		{"full clone keeps its history", false, false, "2", "3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setProtocolVersion(t, tt.protocolVersion)
			remotePath := t.TempDir()
			runGit(t, remotePath, "init")
			commitEmpty(t, remotePath, "first")
			commitEmpty(t, remotePath, "second")

			repoPath := filepath.Join(t.TempDir(), "clone")
			if utils.GitClone("file://"+remotePath, "", repoPath, false, tt.shallow, false, false) != utils.SuccessfullClone {
				t.Fatalf("Expected to successfully clone git repository")
			}

			// Neither the default branch nor the tip of any other branch
			runGit(t, remotePath, "switch", "--create", "other")
			pinnedSha := commitEmpty(t, remotePath, "pinned")
			commitEmpty(t, remotePath, "newest")

			version := pinnedSha
			if tt.shortSha {
				version = pinnedSha[:10]
			}
			if utils.GitClone("file://"+remotePath, version, repoPath, false, tt.shallow, false, false) != utils.SwitchedBranch {
				t.Fatalf("Expected to switch existing git repository to a new SHA")
			}
			if sha := utils.GetGitCommitSha(repoPath); sha != pinnedSha {
				t.Errorf("Expected HEAD at %s. Got %s", pinnedSha, sha)
			}
			if count := runGit(t, repoPath, "rev-list", "HEAD", "--count"); count != tt.expectedCommits {
				t.Errorf("Expected %s commits. Got %s", tt.expectedCommits, count)
			}
		})
	}
}

func TestSubmodulesMatchSha(t *testing.T) {
	// Git blocks local submodules by default
	t.Setenv("GIT_ALLOW_PROTOCOL", "file")

	subPath := t.TempDir()
	runGit(t, subPath, "init")
	oldSubSha := commitEmpty(t, subPath, "old")

	remotePath := t.TempDir()
	runGit(t, remotePath, "init")
	runGit(t, remotePath, "submodule", "add", "file://"+subPath, "sub")
	oldSha := commitEmpty(t, remotePath, "old")

	newSubSha := commitEmpty(t, subPath, "new")
	runGit(t, filepath.Join(remotePath, "sub"), "pull")
	runGit(t, remotePath, "commit", "--all", "-m", "new")
	newSha := runGit(t, remotePath, "rev-parse", "HEAD")

	for _, shallow := range []bool{false, true} {
		t.Run(fmt.Sprintf("shallow=%t", shallow), func(t *testing.T) {
			repoPath := filepath.Join(t.TempDir(), "clone")
			clonedSubPath := filepath.Join(repoPath, "sub")
			importSha := func(version string, expectedStatus int, expectedSubSha string) {
				t.Helper()
				if status := utils.GitClone("file://"+remotePath, version, repoPath, false, shallow, false, true); status != expectedStatus {
					t.Fatalf("Expected status %d. Got %d", expectedStatus, status)
				}
				if sha := utils.GetGitCommitSha(clonedSubPath); sha != expectedSubSha {
					t.Errorf("Expected submodule at %s. Got %s", expectedSubSha, sha)
				}
			}

			importSha(oldSha, utils.SuccessfullClone, oldSubSha)
			importSha(newSha, utils.SwitchedBranch, newSubSha)
			importSha(oldSha[:10], utils.SwitchedBranch, oldSubSha)

			// Importing the current SHA again repairs outdated submodules
			runGit(t, clonedSubPath, "switch", "--detach", newSubSha)
			importSha(oldSha, utils.SkippedClone, oldSubSha)
		})
	}
}

func TestRunGitCmdReportsGitError(t *testing.T) {
	_, err := utils.RunGitCmd(t.TempDir(), "switch", nil, "nonexisting")
	if err == nil || !strings.Contains(err.Error(), "not a git repository") {
		t.Errorf("Expected the error to include the output of git. Got %v", err)
	}
}

func TestGitSwitch(t *testing.T) {
	repoPath := "/tmp/testdata/switch_test"
	if utils.GitClone("https://github.com/ros2/demos.git", "rolling", repoPath, false, false, false, false) != utils.SuccessfullClone {
		t.Errorf("Expected to successfully clone git repository")
	}
	_, err := utils.GitSwitch(repoPath, "humble", false, false)
	if err != nil {
		t.Errorf("Expected to successfully to switch to a branch. Error %s", err)
	}

	_, err = utils.GitSwitch(repoPath, "nonexisting", false, false)
	if err == nil {
		t.Errorf("Expected to fail to switch to a nonexisting branch.\nError %s", err)
	}
	_, err = utils.GitSwitch(repoPath, "nonexisting", true, false)
	if err != nil {
		t.Errorf("Expected to successfully to create a new branch.\nError %s", err)
	}
	_, err = utils.GitSwitch(repoPath, "0.34.0", false, true)
	if err != nil {
		t.Errorf("Expected to successfully to switch to a tag.\nError %s", err)
	}
}
