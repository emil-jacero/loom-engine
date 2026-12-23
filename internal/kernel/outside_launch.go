package kernel

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// outsideLaunch is what the runner of Dagger gives a step for the outside: an
// address for each connection. A step is a function of a module, and nothing
// from outside can set the environment of its container. So the address goes
// the way of a secret: it is a variable of the dagger command, and the
// function gets it as an argument. As a secret of Dagger it stays out of the
// logs and the cache.
type outsideLaunch struct {
	launch *GatewayLaunch // nil for a step with no grant
	args   []string
	vars   []string // NAME=value
	hidden []string // variables that hold the credential of a connection
}

// connectionVariable is the variable that holds the address of a connection.
func connectionVariable(name string) string {
	return "LOOM_CONNECTION_" + strings.ToUpper(strings.ReplaceAll(name, "-", "_"))
}

// connectionArgument is the argument of a step function that takes the
// address of a connection.
func connectionArgument(name string) string {
	return "connection_" + strings.ReplaceAll(name, "-", "_")
}

// The variable and the argument that hold the address of the gateway as a web
// proxy, for a step that may read from hosts.
const (
	proxyVariable = "LOOM_GATEWAY_PROXY"
	proxyArgument = "gateway_proxy"
)

// outsideArguments returns the arguments of a step function that take the
// addresses of its grants.
func outsideArguments(grants []Grant) []string {
	var arguments []string
	for _, name := range grantedConnections(grants) {
		arguments = append(arguments, connectionArgument(name))
	}
	if slices.ContainsFunc(grants, func(g Grant) bool { return len(g.Hosts) > 0 }) {
		arguments = append(arguments, proxyArgument)
	}
	return arguments
}

// grantedConnections returns the connections that the grants name, sorted.
func grantedConnections(grants []Grant) []string {
	var names []string
	for _, g := range grants {
		if g.Connection != "" && !slices.Contains(names, g.Connection) {
			names = append(names, g.Connection)
		}
	}
	slices.Sort(names)
	return names
}

// openOutside opens the addresses of one launch at the gateway.
func (d Dagger) openOutside(ctx context.Context, s Step, run, step string) (outsideLaunch, error) {
	var o outsideLaunch
	g := d.Proxy.Gateway()
	if g == nil {
		if len(s.Grants) > 0 {
			return o, fmt.Errorf("step %s has grants, and this runner has no gateway", s.ID)
		}
		return o, nil
	}
	// No module reaches the environment of the dagger command. The
	// credentials are kept out of it all the same.
	if connections, err := g.Connections(); err == nil {
		o.hidden = envOfCredentials(connections)
	}
	if len(s.Grants) == 0 {
		return o, nil
	}
	l, err := g.Open(launchCaller(ctx, run, step), s.Grants)
	if err != nil {
		return o, err
	}
	o.launch = l
	add := func(argument, variable, value string) {
		o.args = append(o.args, "--"+strings.ReplaceAll(argument, "_", "-"), "env://"+variable)
		o.vars = append(o.vars, variable+"="+value)
	}
	for _, name := range grantedConnections(s.Grants) {
		add(connectionArgument(name), connectionVariable(name), l.ConnectionURL(name))
	}
	if proxy := l.ProxyURL(); proxy != "" {
		add(proxyArgument, proxyVariable, proxy)
	}
	return o, nil
}

// environ is the environment of the dagger command, with the addresses and
// without the credentials of the connections. A variable that the step still
// takes as a secret in the old way stays.
func (o outsideLaunch) environ(environ []string, s Step) []string {
	env := slices.DeleteFunc(slices.Clone(environ), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(name, "LOOM_CONNECTION_") || name == proxyVariable {
			return true
		}
		// The key of the model still goes the way of Dagger.
		if !slices.Contains(o.hidden, name) || strings.HasPrefix(name, "ANTHROPIC_") {
			return false
		}
		for _, variable := range s.Secrets {
			if variable == name {
				return false
			}
		}
		return true
	})
	return append(env, o.vars...)
}

// withoutCredentials is the environment of a dagger command that runs no
// step, such as that of a review page, without the credentials of the
// connections. With a file of connections that cannot be read nothing is
// known of them, and the command gets what it got before.
func withoutCredentials(environ []string) []string {
	path, err := ConnectionsFile()
	if err != nil {
		return environ
	}
	connections, err := ReadConnections(path)
	if err != nil {
		return environ
	}
	return outsideLaunch{hidden: envOfCredentials(connections)}.environ(environ, Step{})
}

// close ends the addresses, and returns an error when a call of the launch
// is not on record.
func (o outsideLaunch) close() error {
	if o.launch == nil {
		return nil
	}
	return o.launch.Close()
}
