package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// repo is a throwaway repository holding a copy of version.sh.
type repo struct {
	t   *testing.T
	dir string
}

func newRepo(t *testing.T) repo {
	t.Helper()
	r := repo{t, t.TempDir()}
	script, err := os.ReadFile("version.sh")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(r.dir, "scripts"), 0o755); err != nil {
		t.Fatal(err)
	}
	r.write("scripts/version.sh", string(script))
	r.write("VERSION", "1.0\n")
	return r
}

func (r repo) write(name, content string) {
	r.t.Helper()
	if err := os.WriteFile(filepath.Join(r.dir, name), []byte(content), 0o755); err != nil {
		r.t.Fatal(err)
	}
}

func (r repo) run(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = r.dir
	// Nothing from the settings of the user, nor from a hook that runs the tests.
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + r.dir, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_CEILING_DIRECTORIES=" + filepath.Dir(r.dir),
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com"}
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func (r repo) git(args ...string) {
	r.t.Helper()
	if out, err := r.run("git", args...); err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func (r repo) commit() {
	r.t.Helper()
	r.git("add", "-A")
	r.git("commit", "-q", "--allow-empty", "-m", "change")
}

func (r repo) expect(want string) {
	r.t.Helper()
	if got, err := r.run("sh", "scripts/version.sh"); err != nil || got != want {
		r.t.Errorf("version = %q (%v), want %q", got, err, want)
	}
}

func TestVersion(t *testing.T) {
	r := newRepo(t)
	r.expect("dev") // no history
	r.git("init", "-q")
	r.commit()
	r.expect("1.0.0")
	r.commit()
	r.commit()
	r.expect("1.0.2")

	r.write("other", "in progress")
	r.expect("1.0.2-dev")
	r.commit()
	r.expect("1.0.3")

	r.write("VERSION", "1.1\n")
	r.expect("1.1.0-dev")
	r.commit()
	r.expect("1.1.0")
	r.commit()
	r.expect("1.1.1")
}

func TestVersionRefusesAnythingButMajorMinor(t *testing.T) {
	r := newRepo(t)
	r.git("init", "-q")
	r.write("VERSION", "1.0.4\n")
	r.commit()
	if out, err := r.run("sh", "scripts/version.sh"); err == nil {
		t.Errorf("accepted: %q", out)
	}
}

func TestVersionRefusesAShallowClone(t *testing.T) {
	r := newRepo(t)
	r.git("init", "-q")
	r.commit()
	r.commit()
	r.git("clone", "-q", "--depth=1", "file://"+r.dir, "copy")
	if out, err := r.run("sh", "copy/scripts/version.sh"); err == nil {
		t.Errorf("accepted: %q", out)
	}
}

// The version of the repository itself must be readable.
func TestVersionFile(t *testing.T) {
	content, err := os.ReadFile("../VERSION")
	if err != nil {
		t.Fatal(err)
	}
	r := newRepo(t)
	r.git("init", "-q")
	r.write("VERSION", string(content))
	r.commit()
	r.expect(strings.TrimSpace(string(content)) + ".0")
}
