package kernel

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"errors"
	"fmt"
	"hash"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
)

// GitKind is the storage kind git. It reads with the git program of the
// computer (ADR 0026), with the logins, the ssh keys and the settings of the
// person, and it fetches into a temporary repository that it removes. It asks
// the server for a commit without its files.
type GitKind struct {
	// MaxDownload is the most bytes that git downloads in one read. Zero
	// means 100 MiB.
	MaxDownload int64
	// MaxMemory is the most bytes of memory that git and the programs that it
	// starts use together. Zero means 1 GiB. It is read on Linux only.
	MaxMemory int64
}

var _ StorageKind = GitKind{}

// gitMaxDownload is the limit of one download for a GitKind that sets none.
const gitMaxDownload = 100 << 20

// downloadLook is the time between two looks at the size of a download. A look
// at the few files of the temporary repository costs little, and in this time a
// download grows only a little over the limit.
const downloadLook = 10 * time.Millisecond

// errDownloadTooLarge ends a git that downloads more than the limit.
var errDownloadTooLarge = errors.New("the download is too large")

// commitMediaType is the media type of a commit object.
const commitMediaType = "text/x-git-commit"

// commitID is a full commit id, of a SHA-1 or of a SHA-256 repository.
var commitID = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)

// shortCommitID is hex digits that are too few, or too many, for a full
// commit id, such as the start of one.
var shortCommitID = regexp.MustCompile(`^[0-9a-fA-F]{4,63}$`)

// errNoCommit says that a content id names an object that is no commit.
var errNoCommit = errors.New("no commit")

// Resolve turns the name in a git source into the id of a commit, and reads
// the commit. The name is looked up as a branch, then as a tag, then taken as
// a commit id when it has 40 or 64 hex digits.
func (k GitKind) Resolve(ctx context.Context, src Source) (Pointer, error) {
	ctx, cancel := context.WithTimeout(ctx, ReadTimeout)
	defer cancel()
	repo, remove, err := gitRepository(ctx, src.Place, "sha1")
	if err != nil {
		return Pointer{}, err
	}
	defer remove()
	branch, tag := "refs/heads/"+src.Ref, "refs/tags/"+src.Ref
	// git gives the commit of an annotated tag on a line of its own.
	peeled := tag + "^{}"
	out, err := git(ctx, src.Place, repo, "ls-remote", "--", src.Place, branch, tag, peeled)
	if err != nil {
		return Pointer{}, err
	}
	// git matches the end of a ref name and reads a pattern, so only a line
	// with exactly one of these refs counts.
	refs := map[string]string{}
	for line := range strings.Lines(string(out)) {
		id, name, _ := strings.Cut(strings.TrimRight(line, "\n"), "\t")
		refs[name] = id
	}
	var id, what string
	// A ref name of git never holds ^, so such a name is no branch and no tag.
	if !strings.Contains(src.Ref, "^") {
		switch {
		case refs[branch] != "":
			id, what = refs[branch], "branch"
		case refs[peeled] != "":
			id, what = refs[peeled], "tag"
		case refs[tag] != "":
			id, what = refs[tag], "tag"
		}
	}
	if id == "" {
		switch full := strings.ToLower(src.Ref); {
		case commitID.MatchString(full):
			id, what = full, "commit id"
		case shortCommitID.MatchString(src.Ref):
			return Pointer{}, fmt.Errorf("no branch or tag %q at %s, and a commit id must be given in full", src.Ref, WithoutLogin(src.Place))
		default:
			return Pointer{}, fmt.Errorf("no branch or tag %q at %s", src.Ref, WithoutLogin(src.Place))
		}
	}
	if _, err := k.Read(ctx, src.Place, id); err != nil {
		if errors.Is(err, errNoCommit) {
			return Pointer{}, fmt.Errorf("the %s %q at %s names no commit", what, src.Ref, WithoutLogin(src.Place))
		}
		return Pointer{}, fmt.Errorf("the %s %q: %w", what, src.Ref, err)
	}
	return Pointer{Place: src.Place, ContentID: id, MediaType: commitMediaType}, nil
}

// Read returns the commit object with this id.
func (k GitKind) Read(ctx context.Context, place, contentID string) ([]byte, error) {
	if !commitID.MatchString(contentID) {
		return nil, fmt.Errorf("%q is no full commit id", contentID)
	}
	ctx, cancel := context.WithTimeout(ctx, ReadTimeout)
	defer cancel()
	format, sum := "sha1", hash.Hash(sha1.New())
	if len(contentID) == 2*sha256.Size {
		format, sum = "sha256", sha256.New()
	}
	repo, remove, err := gitRepository(ctx, place, format)
	if err != nil {
		return nil, err
	}
	defer remove()
	// tree:0 leaves out the files. A server that does not allow a filter
	// sends them in spite of that, so the size of the download has a limit.
	// git keeps what it gets as one pack, and does not unpack a small one
	// into a file for each object, so the folder has about the size of what
	// the server sent.
	err = gitDownload(ctx, place, repo, cmp.Or(k.MaxDownload, gitMaxDownload),
		"-c", "fetch.unpackLimit=1",
		"fetch", "--quiet", "--depth=1", "--no-tags", "--filter=tree:0", "--", place, contentID)
	if err != nil {
		return nil, err
	}
	kind, err := git(ctx, place, repo, "cat-file", "-t", contentID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(string(kind)) != "commit" {
		return nil, fmt.Errorf("%s at %s is %w", contentID, WithoutLogin(place), errNoCommit)
	}
	record, err := git(ctx, place, repo, "cat-file", "commit", contentID)
	if err != nil {
		return nil, err
	}
	fmt.Fprintf(sum, "commit %d\x00", len(record))
	sum.Write(record)
	if fmt.Sprintf("%x", sum.Sum(nil)) != contentID {
		return nil, fmt.Errorf("the content at %s does not match the commit id %s", WithoutLogin(place), contentID)
	}
	return record, nil
}

// gitRepository makes an empty repository in a temporary folder, with this
// form of ids and with no template of the person. remove removes it.
func gitRepository(ctx context.Context, place, format string) (dir string, remove func(), err error) {
	dir, err = os.MkdirTemp("", "loom-git-*")
	if err != nil {
		return "", nil, err
	}
	remove = func() { os.RemoveAll(dir) }
	if _, err := git(ctx, place, dir, "init", "--quiet", "--bare", "--template=", "--object-format="+format); err != nil {
		remove()
		return "", nil, err
	}
	return dir, remove, nil
}

// gitRepositoryVariables name a repository, or a part of one. Loom removes
// them, so that git works in its temporary repository only.
var gitRepositoryVariables = []string{
	"GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_INDEX_FILE", "GIT_NAMESPACE",
	"GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_SHALLOW_FILE",
}

// gitEnvironment is the environment of the person, with the rules of Loom:
// only four transports, and no question to the person. An empty GIT_ASKPASS
// stops git from starting any program that asks for a login. git never
// fetches by itself an object that a filter left out. git speaks one fixed
// language, because Loom tells a warning from a cause by the start of a line,
// and git translates that start.
func gitEnvironment() []string {
	var env []string
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if !slices.Contains(gitRepositoryVariables, name) {
			env = append(env, entry)
		}
	}
	// A later entry wins over an earlier one of the same name.
	return append(env,
		"GIT_ALLOW_PROTOCOL=https:http:ssh:file",
		"GIT_TERMINAL_PROMPT=0",
		"GIT_ASKPASS=",
		"SSH_ASKPASS_REQUIRE=never",
		"GCM_INTERACTIVE=never",
		"GIT_NO_LAZY_FETCH=1",
		"LC_ALL=C",
	)
}

// gitDownload runs a git command that downloads into the repository at dir. It
// ends git when the folder has more than max bytes, while git runs, and it
// refuses a download that is over max when git has ended.
func gitDownload(ctx context.Context, place, dir string, max int64, args ...string) error {
	watched, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	done := make(chan struct{})
	var watch sync.WaitGroup
	watch.Go(func() {
		look := time.NewTicker(downloadLook)
		defer look.Stop()
		for {
			select {
			case <-done:
				return
			case <-look.C:
				if folderSize(dir) > max {
					stop(errDownloadTooLarge)
					return
				}
			}
		}
	})
	_, err := git(watched, place, dir, args...)
	close(done)
	watch.Wait()
	// A fast download can end between two looks, so the size is looked at
	// once more. The limit is said before what git made of its end.
	if errors.Is(context.Cause(watched), errDownloadTooLarge) || folderSize(dir) > max {
		return fmt.Errorf("cannot read %s: the download has more than %s, which is the limit", WithoutLogin(place), size(max))
	}
	return err
}

// folderSize is the number of bytes of the files in a folder. git can write
// into the folder during the look: a file that is gone is no error, and a file
// with two names for a moment counts once.
func folderSize(dir string) (sum int64) {
	seen := map[uint64]bool{}
	filepath.WalkDir(dir, func(_ string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return nil
		}
		if file, ok := info.Sys().(*syscall.Stat_t); ok {
			if seen[file.Ino] {
				return nil
			}
			seen[file.Ino] = true
		}
		sum += info.Size()
		return nil
	})
	return sum
}

// git runs git in the repository at dir and returns what it printed, at most
// MaxRecord bytes. The place is named in an error, with no login in it.
func git(ctx context.Context, place, dir string, args ...string) ([]byte, error) {
	bin, err := exec.LookPath("git")
	if err != nil {
		return nil, errors.New("git is missing: a git commit is read with the git program")
	}
	// No maintenance runs on after the command, which could write into the
	// folder after it is removed.
	cmd := exec.CommandContext(ctx, bin, append([]string{
		"--git-dir=" + dir, "-c", "gc.auto=0", "-c", "maintenance.auto=false",
	}, args...)...)
	cmd.Dir, cmd.Env = dir, gitEnvironment()
	stdout, stderr := &cappedBuffer{max: MaxRecord}, &cappedBuffer{max: 64 << 10}
	cmd.Stdout, cmd.Stderr = stdout, stderr
	// A session of its own has no terminal, so ssh cannot ask on it. It is
	// also a process group, so the helpers of git end with git.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 5 * time.Second
	err = cmd.Run()
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return nil, fmt.Errorf("cannot read %s: the time of %s is over", WithoutLogin(place), ReadTimeout)
	case ctx.Err() != nil:
		return nil, ctx.Err()
	case stdout.over:
		return nil, fmt.Errorf("cannot read %s: the record has more than %d MiB", WithoutLogin(place), MaxRecord>>20)
	case err != nil:
		said := causeLine(stderr.buf.String())
		if said == "" {
			said = err.Error()
		}
		return nil, fmt.Errorf("cannot read %s: %s", WithoutLogin(place), WithoutLogin(said))
	}
	return stdout.buf.Bytes(), nil
}

// causeLine is the line of the error output that says why git failed: the first
// one that is no warning. git or ssh can warn before they fail, such as a git
// that asks for a filter at a server that allows none. It is the first line
// when all lines are warnings.
func causeLine(output string) string {
	lines := strings.Split(strings.TrimSpace(output), "\n")
	for _, line := range lines {
		if !strings.HasPrefix(strings.ToLower(line), "warning:") {
			return line
		}
	}
	return lines[0]
}

// login is the user name and the password of an address.
var login = regexp.MustCompile(`://[^/\s'"]*@`)

// WithoutLogin removes the login of each address in a text, for a message
// that repeats what a person typed.
func WithoutLogin(text string) string {
	return login.ReplaceAllString(text, "://")
}

// cappedBuffer keeps the first max bytes that are written to it, and notes
// that there were more.
type cappedBuffer struct {
	buf  bytes.Buffer
	max  int
	over bool
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	keep := min(len(p), b.max-b.buf.Len())
	b.buf.Write(p[:keep])
	b.over = b.over || keep < len(p)
	return len(p), nil
}
