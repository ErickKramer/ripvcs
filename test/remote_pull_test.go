package test

import (
	"os"
	"path/filepath"
	"ripvcs/utils"
	"strings"
	"testing"
)

// remoteFixture A worker clone with an origin and a mirror remote
type remoteFixture struct {
	root     string
	upstream string
	mirror   string
	worker   string
}

func newRemoteFixture(t *testing.T) remoteFixture {
	t.Helper()
	root := t.TempDir()
	upstream := filepath.Join(root, "upstream.git")
	mirror := filepath.Join(root, "mirror.git")
	worker := filepath.Join(root, "worker")

	runGit(t, root, "init", "--bare", upstream)

	seed := filepath.Join(root, "seed")
	runGit(t, root, "clone", upstream, seed)
	if err := os.WriteFile(filepath.Join(seed, "f.txt"), []byte("a\n"), 0644); err != nil {
		t.Fatal(err)
	}
	runGit(t, seed, "add", ".")
	runGit(t, seed, "commit", "-m", "init")
	runGit(t, seed, "branch", "-M", "main")
	runGit(t, seed, "push", "origin", "main")

	// The mirror starts as a copy of upstream
	runGit(t, root, "clone", "--bare", upstream, mirror)

	runGit(t, root, "clone", "--branch", "main", upstream, worker)
	runGit(t, worker, "remote", "add", "mirror", mirror)

	return remoteFixture{root: root, upstream: upstream, mirror: mirror, worker: worker}
}

// commitToRemote Push a commit that only exists in the given bare remote
func commitToRemote(t *testing.T, f remoteFixture, remotePath string, content string) {
	t.Helper()
	tmp := filepath.Join(f.root, "tmp-"+filepath.Base(remotePath))
	runGit(t, f.root, "clone", "--branch", "main", remotePath, tmp)
	if err := os.WriteFile(filepath.Join(tmp, "f.txt"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	runGit(t, tmp, "add", ".")
	runGit(t, tmp, "commit", "-m", "change")
	runGit(t, tmp, "push", "origin", "main")
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestPullFromExplicitRemote(t *testing.T) {
	f := newRemoteFixture(t)
	commitToRemote(t, f, f.mirror, "from-mirror\n")

	output := utils.PullGitRepo(f.worker, "mirror")
	if !strings.Contains(output, "Fast-forward") && !strings.Contains(output, "Updating") {
		t.Errorf("Expected a fast-forward from the mirror remote. Obtained %s", output)
	}
	if got := readFile(t, filepath.Join(f.worker, "f.txt")); got != "from-mirror\n" {
		t.Errorf("Expected the content of the mirror remote. Obtained %s", got)
	}
}

func TestPullFromExplicitRemoteIgnoresOrigin(t *testing.T) {
	f := newRemoteFixture(t)
	commitToRemote(t, f, f.upstream, "from-origin\n")

	utils.PullGitRepo(f.worker, "mirror")
	if got := readFile(t, filepath.Join(f.worker, "f.txt")); got != "a\n" {
		t.Errorf("Pulling from the mirror must not bring origin commits. Obtained %s", got)
	}
}

func TestPullUnknownRemoteIsReported(t *testing.T) {
	f := newRemoteFixture(t)

	if output := utils.PullGitRepo(f.worker, "does-not-exist"); output != "" {
		t.Errorf("Expected no output for an unknown remote. Obtained %s", output)
	}
	if got := readFile(t, filepath.Join(f.worker, "f.txt")); got != "a\n" {
		t.Errorf("Expected the working tree to stay untouched. Obtained %s", got)
	}
}

func TestPullDetachedHeadIsReported(t *testing.T) {
	f := newRemoteFixture(t)
	commitToRemote(t, f, f.mirror, "from-mirror\n")
	runGit(t, f.worker, "checkout", "--detach", "HEAD")

	if branch := utils.GetCurrentBranch(f.worker); branch != "" {
		t.Errorf("Expected no current branch on a detached HEAD. Obtained %s", branch)
	}
	if output := utils.PullGitRepo(f.worker, "mirror"); output != "" {
		t.Errorf("Expected no output on a detached HEAD. Obtained %s", output)
	}
}

func TestSyncFromExplicitRemoteKeepsLocalChanges(t *testing.T) {
	f := newRemoteFixture(t)
	commitToRemote(t, f, f.mirror, "from-mirror\n")
	if err := os.WriteFile(filepath.Join(f.worker, "local.txt"), []byte("local\n"), 0644); err != nil {
		t.Fatal(err)
	}
	runGit(t, f.worker, "add", "local.txt")

	utils.SyncGitRepo(f.worker, "mirror")

	if got := readFile(t, filepath.Join(f.worker, "f.txt")); got != "from-mirror\n" {
		t.Errorf("Expected the remote change after syncing. Obtained %s", got)
	}
	if _, err := os.Stat(filepath.Join(f.worker, "local.txt")); err != nil {
		t.Errorf("Expected the stashed local file to be restored. Error %v", err)
	}
}

func TestEmptyRemoteFallsBackToDefault(t *testing.T) {
	f := newRemoteFixture(t)

	if output := utils.PullGitRepo(f.worker, ""); !strings.Contains(output, "Already up to date") {
		t.Errorf("Expected an empty remote to behave like the default pull. Obtained %s", output)
	}
}

func TestHasGitRemote(t *testing.T) {
	f := newRemoteFixture(t)

	if !utils.HasGitRemote(f.worker, "origin") || !utils.HasGitRemote(f.worker, "mirror") {
		t.Errorf("Expected origin and mirror to be configured")
	}
	if utils.HasGitRemote(f.worker, "does-not-exist") {
		t.Errorf("Did not expect remote 'does-not-exist' to be configured")
	}
	if branch := utils.GetCurrentBranch(f.worker); branch != "main" {
		t.Errorf("Expected current branch main. Obtained %s", branch)
	}
}
