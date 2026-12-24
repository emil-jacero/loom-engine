package kernel

import (
	"errors"
	"fmt"
	"net"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Grant is one leave of a step: through a connection, for the acts, on the
// things; or to read from the hosts, with no credential. A manifest declares
// the grants of a step before a run starts, and nothing widens them.
type Grant struct {
	Connection string   `json:"connection,omitempty"`
	Acts       []string `json:"acts,omitempty"`
	On         []string `json:"on,omitempty"`
	Hosts      []string `json:"hosts,omitempty"`
}

// covers reports whether the grant allows the act. The caller has checked
// that the grant is for the connection of the call.
func (g Grant) covers(a Act) bool {
	return slices.Contains(g.Acts, a.Name) && coversThing(g.On, a.On)
}

// coversThing reports whether one of the patterns covers the thing.
func coversThing(patterns []string, on string) bool {
	return slices.ContainsFunc(patterns, func(p string) bool { return patternCovers(p, on) })
}

// patternCovers reports whether a pattern covers a thing. A pattern covers
// the thing that it names, with every part of it: owner/repo also covers
// owner/repo#main. A pattern that ends in * covers each thing that begins
// with what stands before the *.
func patternCovers(pattern, on string) bool {
	if start, ok := strings.CutSuffix(pattern, "*"); ok {
		return strings.HasPrefix(on, start)
	}
	return on == pattern || strings.HasPrefix(on, pattern+"#")
}

// checkPattern refuses a pattern that is empty or has a * before its end.
func checkPattern(pattern string) error {
	if strings.TrimSpace(pattern) == "" {
		return errors.New("is empty")
	}
	if i := strings.IndexByte(pattern, '*'); i >= 0 && i != len(pattern)-1 {
		return errors.New("has a * before its end, and a * stands for the rest of a name")
	}
	return nil
}

// check refuses a grant that is neither for a connection nor for hosts, or
// that leaves open which acts it allows or on what.
func (g Grant) check() error {
	switch {
	case g.Connection == "" && len(g.Hosts) == 0:
		return errors.New("names neither a connection nor hosts")
	case g.Connection != "" && len(g.Hosts) > 0:
		return errors.New("names a connection and hosts, and a grant is for one of the two")
	case g.Connection == "":
		if len(g.Acts) > 0 || len(g.On) > 0 {
			return errors.New("is for hosts and has acts or on, and a step only reads from a host")
		}
		for _, host := range g.Hosts {
			if wholeMemoryValue(host) {
				continue
			}
			if err := CheckHost(host); err != nil {
				return fmt.Errorf("names the host %q, which %w", host, err)
			}
		}
		return nil
	}
	if err := checkName(g.Connection); err != nil {
		return fmt.Errorf("names the connection %q, which %w", g.Connection, err)
	}
	if len(g.Acts) == 0 {
		return fmt.Errorf("for the connection %q lists no acts", g.Connection)
	}
	if len(g.On) == 0 {
		return fmt.Errorf("for the connection %q does not say in on what the acts may act on (\"*\" is everything that the connection allows)", g.Connection)
	}
	for _, on := range g.On {
		if err := checkPattern(on); err != nil {
			return fmt.Errorf("for the connection %q has the entry %q in on, which %w", g.Connection, on, err)
		}
	}
	return nil
}

// CheckHost refuses what is no plain name of a host, with a port or without.
func CheckHost(host string) error {
	if host == anyHost {
		return nil
	}
	name := host
	if under, ok := strings.CutPrefix(host, "*."); ok {
		// With a port, or for an address, a * would say more than it seems to.
		if !hostPattern.MatchString(under) || !strings.Contains(under, ".") || addressEnd.MatchString(under) {
			return errors.New("has a * before something that is no name with a dot, such as *.example.org")
		}
		return nil
	}
	if h, port, err := net.SplitHostPort(host); err == nil && !strings.Contains(host, "/") {
		if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 {
			return errors.New("has no port that can be read")
		}
		name = h
	}
	if net.ParseIP(name) != nil {
		return nil
	}
	if !hostPattern.MatchString(name) {
		return errors.New("is no name of a host in lowercase, such as pypi.org, with no scheme and no path (*.example.org is every name under example.org, and * every public host)")
	}
	return nil
}

// addressEnd is the end of an address, because no name ends in a number.
var addressEnd = regexp.MustCompile(`(^|\.)[0-9]+$`)

var hostPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*$`)

// checkGrants refuses grants on a gate, a grant that is not well formed, and
// a connection whose argument is already one of the function of the step.
func (s Step) checkGrants() error {
	if s.Grants == nil {
		return nil
	}
	if s.Kind == KindGate {
		return fmt.Errorf("topology: gate %q has grants, and a gate reaches nothing outside", s.ID)
	}
	for i, g := range s.Grants {
		if err := g.check(); err != nil {
			return fmt.Errorf("topology: step %q: grant %d %w", s.ID, i+1, err)
		}
	}
	for _, argument := range outsideArguments(s.Grants) {
		if _, ok := s.Secrets[argument]; ok || s.Snapshot == argument {
			return fmt.Errorf("topology: step %q: the argument %q takes the address of a grant, and is also a secret or the snapshot argument of the step", s.ID, argument)
		}
	}
	return nil
}

// CheckGrants checks the grants of every step of a workflow against the
// person's file of connections, before a run starts. A workflow that needs no
// connection does not read the file.
func (t Topology) CheckGrants() error {
	var connections map[string]Connection
	for _, s := range t.Steps {
		if s.Inner != nil {
			if err := s.Inner.Topology.CheckGrants(); err != nil {
				return fmt.Errorf("step %s: %w", s.ID, err)
			}
		}
		if len(grantedConnections(s.Grants)) == 0 {
			continue
		}
		if connections == nil {
			path, err := ConnectionsFile()
			if err != nil {
				return err
			}
			if connections, err = ReadConnections(path); err != nil {
				return err
			}
			if len(connections) == 0 {
				return fmt.Errorf("step %s needs the connection %q, and the file of connections %s holds none", s.ID, grantedConnections(s.Grants)[0], path)
			}
		}
		if err := CheckConnections(t.Name, s.ID, s.Grants, connections); err != nil {
			return err
		}
	}
	return nil
}

// runPlaceholder stands for the id of the run in the on of a grant, so that a
// workflow can name a branch of the run.
const runPlaceholder = "{run}"

// forRun returns the grants of a step for one run.
func forRun(grants []Grant, run string) []Grant {
	out := slices.Clone(grants)
	for i, g := range out {
		out[i].On = slices.Clone(g.On)
		for j, on := range g.On {
			out[i].On[j] = strings.ReplaceAll(on, runPlaceholder, run)
		}
	}
	return out
}
