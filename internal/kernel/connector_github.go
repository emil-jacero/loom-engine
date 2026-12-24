package kernel

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// githubConnector knows GitHub: git over HTTP, and the REST API. A step
// reaches both at one address, in the way of a GitHub Enterprise server: git
// at <address>/<owner>/<repo>.git, and the API at <address>/api/v3.
//
// What an act acts on is <owner>/<repo>, with a part after a #: a branch as
// it is, a tag as tag/<name>, and a pull request or an issue as pull/<number>
// or issue/<number>. A call that is none of the acts is refused, the GraphQL
// API among them, because one address there does everything.
type githubConnector struct{}

// The acts of the connector github.
const (
	githubRead     = "read"              // clone, fetch, and every GET below a repo
	githubPush     = "push"              // make or move a branch, by force too
	githubPushTag  = "push-tag"          // make, move or delete a tag
	githubDelete   = "delete-branch"     //
	githubOpenPull = "open-pull-request" //
	githubEditPull = "edit-pull-request" // its text, its base, and whether it is open
	githubComment  = "comment"           // on a pull request or an issue
	githubMerge    = "merge"             // merge a pull request
)

var githubActs = []string{githubRead, githubPush, githubPushTag, githubDelete, githubOpenPull, githubEditPull, githubComment, githubMerge}

const githubAPI = "api/v3/"

func init() { connectors["github"] = githubConnector{} }

func (githubConnector) settle(c *Connection) error {
	if c.User != "" || c.Header != "" {
		return errors.New("has a user or a header, and the connector github knows how the credential goes out")
	}
	switch {
	case c.URL == "" && c.APIURL == "":
		c.URL, c.APIURL = "https://github.com", "https://api.github.com"
	case c.URL == "":
		return errors.New("has an api_url and no url")
	case c.APIURL == "":
		c.APIURL = strings.TrimSuffix(c.URL, "/") + "/api/v3"
	}
	return nil
}

func (githubConnector) checkAct(name string) error {
	if slices.Contains(githubActs, name) {
		return nil
	}
	return fmt.Errorf("names the act %q, and the acts of the connector github are %s", name, strings.Join(githubActs, ", "))
}

// githubRepo is the full name of a repo. A name of dots only is a folder.
var githubRepo = regexp.MustCompile(`^[A-Za-z0-9_.-]*[A-Za-z0-9_-][A-Za-z0-9_.-]*/[A-Za-z0-9_.-]*[A-Za-z0-9_-][A-Za-z0-9_.-]*$`)

// checkThing refuses an entry that names something else than one repo. One
// that ends in * may stop anywhere.
func (githubConnector) checkThing(on string) error {
	repo, _, _ := strings.Cut(on, "#")
	if strings.HasSuffix(repo, "*") || githubRepo.MatchString(repo) {
		return nil
	}
	return fmt.Errorf("is on %q, and a repo is written owner/name", on)
}

func (githubConnector) reads(act string) bool { return act == githubRead }

func (githubConnector) route(c Connection, path string) (string, string) {
	if rest, ok := strings.CutPrefix(path, githubAPI); ok {
		return c.APIURL, rest
	}
	return c.URL, path
}

// marks of the API: a reply about a private repo holds a key to clone it, and
// links to its files with a key in them. Each works for some minutes, for
// anybody, and past the gateway.
func (githubConnector) marks(path string) []string {
	if strings.HasPrefix(path, githubAPI) {
		return []string{`"temp_clone_token"`, "?token=", "&token=", `\u0026token=`}
	}
	return nil
}

func (githubConnector) authorize(h http.Header, _ Connection, path, key string) []string {
	if strings.HasPrefix(path, githubAPI) {
		return setHeader(h, "Authorization", "Bearer "+key, key)
	}
	return setHeader(h, "Authorization", basicAuth("x-access-token", key), key)
}

// githubName is the form of the name of an owner and of a repo.
var githubName = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

func (githubConnector) judge(call connectorCall) ([]Act, error) {
	s := call.Segments
	if strings.HasPrefix(call.Path, githubAPI) {
		if len(s) < 5 || s[2] != "repos" || !githubName.MatchString(s[3]) || !githubName.MatchString(s[4]) {
			return nil, errors.New("the connector github knows only the calls below repos/<owner>/<repo> of the REST API")
		}
		return judgeGithubAPI(call, s[3]+"/"+s[4], s[5:])
	}
	if len(s) < 3 || !githubName.MatchString(s[0]) || !githubName.MatchString(s[1]) {
		return nil, errors.New("the connector github knows git at <owner>/<repo>.git and the REST API at api/v3, and this is neither")
	}
	return judgeGit(call, s[0]+"/"+strings.TrimSuffix(s[1], ".git"), strings.Join(s[2:], "/"))
}

func judgeGithubAPI(call connectorCall, repo string, s []string) ([]Act, error) {
	if call.Method == http.MethodGet || call.Method == http.MethodHead {
		return []Act{{githubRead, repo}}, nil
	}
	unknown := fmt.Errorf("the connector github does not know the call %s %s", call.Method, call.Path)
	if len(call.Query) > 0 {
		return nil, unknown
	}
	numbered := func(i int) bool {
		if len(s) <= i {
			return false
		}
		n, err := strconv.ParseUint(s[i], 10, 63)
		return err == nil && n > 0
	}
	switch {
	case call.Method == http.MethodPost && slices.Equal(s, []string{"pulls"}):
		return []Act{{githubOpenPull, repo}}, nil
	case call.Method == http.MethodPatch && len(s) == 2 && s[0] == "pulls" && numbered(1):
		return []Act{{githubEditPull, repo + "#pull/" + s[1]}}, nil
	case call.Method == http.MethodPut && len(s) == 3 && s[0] == "pulls" && numbered(1) && s[2] == "merge":
		return []Act{{githubMerge, repo + "#pull/" + s[1]}}, nil
	case call.Method == http.MethodPost && len(s) == 3 && s[0] == "issues" && numbered(1) && s[2] == "comments":
		return []Act{{githubComment, repo + "#issue/" + s[1]}}, nil
	}
	return nil, unknown
}

// judgeGit reads a call of git's smart HTTP protocol.
func judgeGit(call connectorCall, repo, rest string) ([]Act, error) {
	switch {
	case call.Method == http.MethodGet && rest == "info/refs":
		// The list of the branches. git asks for it before a fetch and before
		// a push, and it changes nothing.
		service := call.Query["service"]
		if len(service) == 1 && (service[0] == "git-upload-pack" || service[0] == "git-receive-pack") {
			return []Act{{githubRead, repo}}, nil
		}
	case call.Method == http.MethodPost && rest == "git-upload-pack":
		return []Act{{githubRead, repo}}, nil
	case call.Method == http.MethodPost && rest == "git-receive-pack":
		return judgePush(call.Start, repo)
	}
	return nil, fmt.Errorf("the connector github does not know the call %s %s", call.Method, call.Path)
}

// judgePush reads the commands of a push, which stand before the commits: for
// each branch or tag its old id, its new id and its name. Each one is an act.
// A push with something else in front, or with more commands than the start of
// the body holds, is not judged.
func judgePush(start []byte, repo string) ([]Act, error) {
	acts := []Act{}
	for first := true; ; first = false {
		if len(start) < 4 {
			return nil, errors.New("the push names more branches than the gateway reads, or it cannot be read")
		}
		var size [2]byte
		if _, err := hex.Decode(size[:], start[:4]); err != nil {
			return nil, errors.New("the push cannot be read")
		}
		n := int(size[0])<<8 | int(size[1])
		if n == 0 {
			break
		}
		if n < 4 || n > len(start) {
			return nil, errors.New("the push names more branches than the gateway reads, or it cannot be read")
		}
		line := start[4:n]
		start = start[n:]
		if first || len(acts) == 0 {
			var options []byte
			line, options, _ = bytes.Cut(line, []byte{0})
			if slices.Contains(strings.Fields(string(options)), "push-options") {
				return nil, errors.New("the push has options, which the gateway cannot read")
			}
		}
		text := strings.TrimSuffix(string(line), "\n")
		if strings.HasPrefix(text, "shallow ") {
			continue
		}
		act, err := pushAct(text, repo)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(acts, act) {
			acts = append(acts, act)
		}
	}
	if len(acts) == 0 {
		// git tries the way with an empty push before a large one.
		return []Act{{githubRead, repo}}, nil
	}
	return acts, nil
}

var pushCommand = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64}) ([0-9a-f]{40}|[0-9a-f]{64}) refs/(heads|tags)/([^\x00-\x20\x7f#]+)$`)

func pushAct(command, repo string) (Act, error) {
	m := pushCommand.FindStringSubmatch(command)
	if m == nil {
		return Act{}, errors.New("the push changes something that is no branch and no tag, or has a # in its name")
	}
	name := m[4]
	switch {
	case m[3] == "tags":
		return Act{githubPushTag, repo + "#tag/" + name}, nil
	case strings.Trim(m[2], "0") == "":
		return Act{githubDelete, repo + "#" + name}, nil
	}
	return Act{githubPush, repo + "#" + name}, nil
}
