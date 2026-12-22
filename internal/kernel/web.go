package kernel

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// The limits of one read of a web page for a WebReader that sets none: 60
// seconds and 100 MiB.
const (
	webTimeout  = 60 * time.Second
	webMaxBytes = 100 << 20
)

// maxRedirects is the most redirects that one read follows.
const maxRedirects = 10

// errOutOfWeb says that a page leads to an address that is no web address.
var errOutOfWeb = errors.New("the page leads to an address that is not http or https")

// WebReader reads a web page. A field of zero means the limit of the spec:
// a Timeout of 60 seconds and MaxBytes of 100 MiB. The Timeout covers the
// whole read, with each redirect and the body. MaxBytes counts the bytes of
// the page after decompression.
type WebReader struct {
	Timeout  time.Duration
	MaxBytes int64
}

// Read returns the content of the page at the address and the media type that
// the server names, with no control character and no character for the
// direction of the text, or application/octet-stream when nothing is named. It
// follows a redirect to an http or https address, and sends no login and no
// cookie. It fails for an answer that is no success, for an answer with no
// content and for a page over a limit. An error names the address as given,
// and holds no login of an address that the page leads to.
func (r WebReader) Read(ctx context.Context, address string) (content []byte, mediaType string, err error) {
	timeout := cmp.Or(r.Timeout, webTimeout)
	maxBytes := cmp.Or(r.MaxBytes, webMaxBytes)
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	refused := func(why string) ([]byte, string, error) {
		// The time can end any step of a read, so it is said before what the
		// step made of it.
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			why = fmt.Sprintf("the time limit of %s is over", timeout)
		}
		return nil, "", fmt.Errorf("cannot read %s: %s", address, why)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return refused(webCause(err))
	}
	req.Header.Set("User-Agent", "loom")
	// No connection is kept, because a command reads one page.
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DisableKeepAlives = true
	seen := &locations{next: transport}
	client := &http.Client{Transport: seen, CheckRedirect: followInWeb}
	resp, err := client.Do(req)
	if err != nil {
		// The text of an error can repeat an address that the page leads to,
		// or a part of one.
		if seen.unreadable {
			return refused("the page leads to an address that cannot be read")
		}
		return refused(webCause(err))
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return refused("the server answered with the status " + status(resp.StatusCode))
	}
	// One byte over the limit tells that the page is too large.
	content, err = io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	switch {
	case int64(len(content)) > maxBytes:
		return refused("the page has more than " + size(maxBytes) + ", which is the limit")
	case err != nil || ctx.Err() != nil:
		return refused("the answer of the server broke off")
	case len(content) == 0:
		return refused("the page is empty")
	}
	mediaType = strings.TrimSpace(withoutControls(resp.Header.Get("Content-Type")))
	return content, cmp.Or(mediaType, "application/octet-stream"), nil
}

// followInWeb follows a redirect to an http or https address, with the login
// of the address taken out, so that it is not sent.
func followInWeb(req *http.Request, via []*http.Request) error {
	if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
		return errOutOfWeb
	}
	// via also holds the first request, so its length is the number of the
	// redirect at hand.
	if len(via) > maxRedirects {
		return fmt.Errorf("the page was redirected more than %d times", maxRedirects)
	}
	req.URL.User = nil
	return nil
}

// locations notes whether an answer leads to an address that cannot be read as
// an address. Go repeats such an address in its error, whole or in part, and it
// can hold a login. Of an address that can be read, an error holds no more than
// the host and the port once the login is taken out.
type locations struct {
	next       http.RoundTripper
	unreadable bool
}

func (l *locations) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := l.next.RoundTrip(req)
	if err == nil {
		// The client reads the address of a redirect in the same way.
		if _, bad := req.URL.Parse(resp.Header.Get("Location")); bad != nil {
			l.unreadable = true
		}
	}
	return resp, err
}

// webCause says why a call failed, without the address that net/http puts in
// front of it. The error can repeat a name of a server, such as one of its
// certificate, so it holds no control character of it.
func webCause(err error) string {
	var call *url.Error
	if errors.As(err, &call) {
		err = call.Err
	}
	return WithoutLogin(withoutControls(err.Error()))
}

// size is a number of bytes for a message, in GiB or in MiB when it is a whole
// number of them.
func size(bytes int64) string {
	if bytes%(1<<30) == 0 {
		return fmt.Sprintf("%d GiB", bytes>>30)
	}
	if bytes%(1<<20) == 0 {
		return fmt.Sprintf("%d MiB", bytes>>20)
	}
	return fmt.Sprintf("%d bytes", bytes)
}
