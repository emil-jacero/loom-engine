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
	"io"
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
	"unicode"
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

// The limits of one git for a GitKind that sets none.
const (
	gitMaxDownload = 100 << 20
	gitMaxMemory   = 1 << 30
)

// gitLine is the most bytes of one line of git that Loom keeps. It is far more
// than a line with one of the names that a source can ask for.
const gitLine = 64 << 10

// gitLook is the time between two looks at a git that runs. A look costs
// little, and in this time git grows only a little over a limit.
const gitLook = 10 * time.Millisecond

// The limit that a git went over.
var (
	errDownloadTooLarge = errors.New("the download is too large")
	errMemoryTooLarge   = errors.New("git uses too much memory")
)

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
	repo, remove, err := k.repository(ctx, src.Place, "sha1")
	if err != nil {
		return Pointer{}, err
	}
	defer remove()
	branch, tag := "refs/heads/"+src.Ref, "refs/tags/"+src.Ref
	// git gives the commit of an annotated tag on a line of its own.
	peeled := tag + "^{}"
	// git matches the end of a ref name and reads a pattern, so only a line
	// with exactly one of these refs counts. The list of names can be long, so
	// Loom reads it line by line and keeps these lines only.
	refs := map[string]string{}
	list := &lineWriter{each: func(line string) {
		id, name, _ := strings.Cut(line, "\t")
		if name == branch || name == tag || name == peeled {
			refs[name] = id
		}
	}}
	if err := repo.run(ctx, list, "ls-remote", "--", src.Place, branch, tag, peeled); err != nil {
		return Pointer{}, err
	}
	list.end()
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
	repo, remove, err := k.repository(ctx, place, format)
	if err != nil {
		return nil, err
	}
	defer remove()
	// tree:0 leaves out the files. A server that does not allow a filter
	// sends them in spite of that, so the size of the download has a limit.
	// git keeps what it gets as one pack, and does not unpack a small one
	// into a file for each object, so the folder has about the size of what
	// the server sent.
	_, err = repo.git(ctx, "-c", "fetch.unpackLimit=1",
		"fetch", "--quiet", "--depth=1", "--no-tags", "--filter=tree:0", "--", place, contentID)
	if err != nil {
		return nil, err
	}
	kind, err := repo.git(ctx, "cat-file", "-t", contentID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(string(kind)) != "commit" {
		return nil, fmt.Errorf("%s at %s is %w", contentID, WithoutLogin(place), errNoCommit)
	}
	record, err := repo.git(ctx, "cat-file", "commit", contentID)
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

// tempRepository is the temporary repository of one read, with the place that
// the read is from and the limits of each git that works in it.
type tempRepository struct {
	place, dir             string
	maxDownload, maxMemory int64
}

// repository makes an empty repository in a temporary folder, with this form of
// ids and with no template of the person. remove removes it.
func (k GitKind) repository(ctx context.Context, place, format string) (repo tempRepository, remove func(), err error) {
	dir, err := os.MkdirTemp("", "loom-git-*")
	if err != nil {
		return tempRepository{}, nil, err
	}
	repo = tempRepository{
		place: place, dir: dir,
		maxDownload: cmp.Or(k.MaxDownload, gitMaxDownload),
		maxMemory:   cmp.Or(k.MaxMemory, gitMaxMemory),
	}
	remove = func() { os.RemoveAll(dir) }
	if _, err := repo.git(ctx, "init", "--quiet", "--bare", "--template=", "--object-format="+format); err != nil {
		remove()
		return tempRepository{}, nil, err
	}
	return repo, remove, nil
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
// language, because Loom tells the cause of a failure by the start of a line,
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

// watch looks at a git that runs, which leads the process group with this
// number, until done is closed. It kills the group when the repository has more
// bytes than a download may have, or when git and the programs that it starts
// use more memory than the limit, and returns which of the two it was.
func (r tempRepository) watch(group int, done <-chan struct{}) error {
	look := time.NewTicker(gitLook)
	defer look.Stop()
	memory := sessionMemory{session: group}
	for {
		select {
		case <-done:
			return nil
		case <-look.C:
		}
		var over error
		switch {
		case memory.bytes() > r.maxMemory:
			over = errMemoryTooLarge
		case folderSize(r.dir) > r.maxDownload:
			over = errDownloadTooLarge
		default:
			continue
		}
		syscall.Kill(-group, syscall.SIGKILL)
		return over
	}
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

// git runs git in the temporary repository and returns what it printed, at most
// MaxRecord bytes.
func (r tempRepository) git(ctx context.Context, args ...string) ([]byte, error) {
	stdout := &cappedBuffer{max: MaxRecord}
	if err := r.run(ctx, stdout, args...); err != nil {
		return nil, err
	}
	if stdout.over {
		return nil, r.refused("the record has more than %d MiB", MaxRecord>>20)
	}
	return stdout.buf.Bytes(), nil
}

// refused says why the place of the repository cannot be read, with no login
// in the place.
func (r tempRepository) refused(format string, values ...any) error {
	return fmt.Errorf("cannot read %s: "+format, append([]any{WithoutLogin(r.place)}, values...)...)
}

// run runs git in the temporary repository and writes what it prints to stdout.
// It stops git at a limit of the download or of the memory.
func (r tempRepository) run(ctx context.Context, stdout io.Writer, args ...string) error {
	bin, err := exec.LookPath("git")
	if err != nil {
		return errors.New("git is missing: a git commit is read with the git program")
	}
	// No maintenance runs on after the command, which could write into the
	// folder after it is removed.
	cmd := exec.CommandContext(ctx, bin, append([]string{
		"--git-dir=" + r.dir, "-c", "gc.auto=0", "-c", "maintenance.auto=false",
	}, args...)...)
	cmd.Dir, cmd.Env = r.dir, gitEnvironment()
	var said gitReason
	stderr := &lineWriter{each: said.read}
	cmd.Stdout, cmd.Stderr = stdout, stderr
	// A session of its own has no terminal, so ssh cannot ask on it. It is
	// also a process group, so the helpers of git end with git.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 5 * time.Second
	var over error
	if err = cmd.Start(); err == nil {
		done := make(chan struct{})
		var watch sync.WaitGroup
		watch.Go(func() { over = r.watch(cmd.Process.Pid, done) })
		err = cmd.Wait()
		close(done)
		watch.Wait()
	}
	// A fast download can end between two looks, so the size is looked at
	// once more. A limit is said before what git made of its end.
	if over == nil && folderSize(r.dir) > r.maxDownload {
		over = errDownloadTooLarge
	}
	switch {
	case over == errMemoryTooLarge:
		return r.refused("git used more than %s of memory, which is the limit", size(r.maxMemory))
	case over == errDownloadTooLarge:
		return r.refused("the download has more than %s, which is the limit", size(r.maxDownload))
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return r.refused("the time of %s is over", ReadTimeout)
	case ctx.Err() != nil:
		return ctx.Err()
	case err != nil:
		stderr.end()
		return r.refused("%s", WithoutLogin(cmp.Or(said.line(), err.Error())))
	}
	return nil
}

// gitReason finds, in the lines of the error output of git, the one that says why
// git failed. git, ssh and a server can warn or explain before that line, in
// many forms, and git starts its own reason with "fatal:" or "error:".
type gitReason struct {
	// found is the reason that a line of git ends the search with. known is the
	// first line that is known to give a reason of ssh, or of a server through
	// it, and local is the first such one that does not start with "remote:".
	// last is the last line so far when Loom knows it neither as a reason nor
	// as a part of a warning. first is for an output with no other reason.
	found, known, local, last, first string
	// framed says that a frame of at signs started a warning of ssh.
	framed bool
}

// gitLostServer is what git says after ssh, or the server, failed. It names no
// reason: a line before it does.
const gitLostServer = "fatal: Could not read from remote repository."

// saysNoReason says whether a line of git says no more than that the answer of
// the server ended.
func saysNoReason(line string) bool {
	return line == gitLostServer || slices.ContainsFunc([]string{
		"fatal: the remote end hung up", "fatal: expected flush after", "fatal: early EOF",
	}, func(start string) bool { return strings.HasPrefix(line, start) })
}

// gitLastLine starts the line of a reason that holds the last line before that
// of git, which can say why or not.
const gitLastLine = "The last line before it: "

// terminalCode is a code that a terminal acts on: ESC and [, or U+009B, then
// its parameters and its last letter.
var terminalCode = regexp.MustCompile("(\x1b\\[|\u009b)[0-?]*[ -/]*[\\x40-~]")

// withoutControls takes each terminal code and each other control character
// out of a line, so that a message repeats none of a server. A tab stands
// between words, so a space takes its place.
func withoutControls(line string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\t':
			return ' '
		case unicode.IsControl(r):
			return -1
		}
		return r
	}, terminalCode.ReplaceAllString(line, ""))
}

func (c *gitReason) read(line string) {
	line = strings.TrimSpace(withoutControls(line))
	switch {
	case c.found != "" || line == "":
	case strings.HasPrefix(strings.ToLower(line), "warning:") || strings.HasPrefix(line, "** "):
		c.last = ""
	case strings.HasPrefix(line, "Offending key for ") || strings.HasPrefix(line, "Matching host key in "):
		// ssh explains a warning about the key of an IP address with these
		// lines, and no frame stands before them.
		c.last = ""
	case strings.HasPrefix(line, "@@@"):
		c.framed = true
		c.last = ""
	case saysNoReason(line):
		switch {
		case c.known != "":
			c.found = c.known
		case c.last != "":
			c.found = line + "\n" + gitLastLine + c.last
		default:
			c.found = line
		}
	case strings.HasPrefix(line, "fatal:") || strings.HasPrefix(line, "error:"):
		// A text of a web server, which git prints after "remote:", can look
		// like a reason of ssh, so it does not stand in place of this line.
		c.found = cmp.Or(c.local, line)
	case sshReason(line):
		c.known = cmp.Or(c.known, line)
		if !strings.HasPrefix(line, "remote:") {
			c.local = cmp.Or(c.local, line)
		}
	case c.framed:
		// ssh explains its warning on more lines, in many forms, so after a
		// frame only a line that is known to give a reason counts.
	default:
		c.first = cmp.Or(c.first, line)
		// A server can frame its text with lines of signs only.
		if strings.ContainsFunc(strings.TrimPrefix(line, "remote:"), func(r rune) bool {
			return unicode.IsLetter(r) || unicode.IsDigit(r)
		}) {
			c.last = line
		}
	}
}

// sshReason says whether a line is one in which ssh, or a server through it,
// says why it failed.
func sshReason(line string) bool {
	if strings.Contains(line, "Permission denied (") {
		return true
	}
	line = strings.TrimSpace(strings.TrimPrefix(line, "remote:"))
	return slices.ContainsFunc([]string{
		"ssh: ", "Host key verification failed", "Connection closed", "Connection reset",
		"Connection timed out", "kex_exchange_identification", "Received disconnect",
		"Disconnected from", "Unable to negotiate", "ERROR:",
	}, func(start string) bool { return strings.HasPrefix(line, start) })
}

// line is the reason, of one line or of two. With no line of git that ends the
// search, it is the first line that is known to give a reason, else the first
// line that is no warning and no explanation of one. It is empty when there is
// no such line.
func (c *gitReason) line() string {
	return cmp.Or(c.found, c.known, c.first)
}

// lineWriter gives each line that is written to it to each, without the end of
// the line. It keeps at most gitLine bytes of a line, and no line after it.
type lineWriter struct {
	each func(string)
	line []byte
}

func (w *lineWriter) Write(p []byte) (int, error) {
	written := len(p)
	for {
		part, rest, ends := bytes.Cut(p, []byte("\n"))
		w.line = append(w.line, part[:min(len(part), gitLine-len(w.line))]...)
		if !ends {
			return written, nil
		}
		w.end()
		p = rest
	}
}

// end ends the line that is being written, such as a last one with no newline.
func (w *lineWriter) end() {
	w.each(string(w.line))
	w.line = w.line[:0]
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
