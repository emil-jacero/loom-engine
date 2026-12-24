# outside-calls Specification

## Purpose

How a step reaches a service outside Loom through the gateway of the kernel: what a workflow declares, what a person connects, what the gateway refuses, and what the journal holds of each call. A step never holds the credential.

## Requirements

### Requirement: A step declares what it may reach

An `agent` or `process` step MAY declare a list `grants`. A `workflow` step MAY declare one too, as the most that a step of its inner run may have. Each grant SHALL be one of two: a `connection` with `acts` and `on`, or a list `hosts`. The kernel SHALL refuse a manifest with a grant that is neither or both, a grant for a connection with no `acts` or no `on`, a host with a scheme or a path, and grants on a gate.

#### Scenario: A grant that leaves the acts open is refused
- **WHEN** a step declares a grant with a `connection` and no `acts`
- **THEN** `loom check` fails and names the step, the grant and the connection

### Requirement: A star names many hosts

In a grant, the host `*` SHALL stand for every public host, and `*.example.org` for each host whose name ends in `.example.org`. Neither SHALL lead to an address in a private network or on this computer. The kernel SHALL refuse a manifest with a `*` at any other place of a host.

#### Scenario: A step reads the whole web
- **WHEN** a step has a grant for the host `*`, and opens a public page and then a page at an address inside
- **THEN** the first read passes, the second is refused, and the journal holds both

### Requirement: An entry of a grant covers a thing and its parts

An entry of `on` SHALL cover the thing that it names with every part of it after a `#`. An entry that ends in `*` SHALL cover each thing that begins with the text before it. The text `{run}` in `on` SHALL stand for the id of the run.

#### Scenario: A grant for a repo covers its branches
- **WHEN** a step has the grant `push` on `owner/repo`, and another step has it on `owner/repo#loom/{run}`
- **THEN** the first may push to `owner/repo#main`, and the second only to the branch `loom/` with the id of its run

### Requirement: A person connects a service in a file outside every repo

The kernel SHALL read the connections from the file that `LOOM_CONNECTIONS` names, or from `loom/connections.json` in the folder for the settings of the person. An entry SHALL name its connector, where the credential is found (`env://`, `file://` or `cmd://`) and the acts that it allows at most. It MAY limit what the acts act on and which workflows use it.

#### Scenario: A run that could not work does not start
- **WHEN** a step has a grant for a connection that the file does not have, for an act that the connection does not allow, or on a thing that it does not allow
- **THEN** `loom start` fails, names the step and the connection, and starts no run

### Requirement: A connection that is not safe is refused

The kernel SHALL refuse a connection whose `credential` names no place, and one whose address is not `https`, except on this computer. No error SHALL hold what stands in `credential`, or anything that was read from the place that it names.

#### Scenario: A key in the place of its address is not repeated
- **WHEN** a person writes the key itself into `credential`
- **THEN** the command fails, and its error does not hold the key

### Requirement: A step gets an address and never the credential

For each connection that a step has a grant for, the kernel SHALL open an address at the gateway for that launch, and SHALL pass it to the function `run` as the argument `connection_<name>`, a Dagger secret that comes from the variable `LOOM_CONNECTION_<NAME>`. The gateway SHALL add the credential to a call after it left the step.

#### Scenario: A step uses a service whose key it cannot find
- **WHEN** a step calls a stand-in service with curl and with git through its address, and then searches its variables, its files and the secrets that a module can ask Dagger for
- **THEN** the service got the credential with each call, and the step finds it nowhere

### Requirement: The credential is nowhere that a step or a reader looks

The credential SHALL be in no bundle, variable, file or output that the step can read, and in no journal entry, stored body or error text. When a reply holds the credential, in plain form or as base64, and each also escaped for a URL, for JSON or for HTML, the gateway SHALL replace it before the step and the store get the reply.

#### Scenario: A service that repeats the credential
- **WHEN** a service answers with the headers that it got
- **THEN** the reply that the step gets, and the kept reply, hold asterisks in place of the credential

#### Scenario: A service that spells the credential in another way
- **WHEN** a service repeats the credential as base64 with no padding, or as JSON with a backslash before each slash
- **THEN** the step and the kept reply hold asterisks in its place

#### Scenario: A step asks for a reply in parts
- **WHEN** a step sends a `Range` header to a service that repeats the credential
- **THEN** the header does not go out, and the step gets the whole reply with asterisks in place of the credential

### Requirement: The way a reply arrives says nothing of the credential

The sizes of the pieces in which a step gets a reply, and their delay, SHALL NOT depend on whether the text of the reply is a part of the credential.

#### Scenario: A step guesses the credential one character at a time
- **WHEN** a step reads back texts that it chose, and some of them end with the first characters of the credential
- **THEN** each reply arrives in the same pieces as one of the same length with any other text

### Requirement: A key that GitHub hands out stays inside

GitHub puts keys of its own into some replies of its API: one to clone a private repo, and links with a key in them. The gateway SHALL replace them before the step and the store get the reply.

#### Scenario: A step reads about a private repo
- **WHEN** a step with the grant `read` asks the API about a private repo, and the reply holds `temp_clone_token`
- **THEN** the step and the kept reply hold asterisks in its place

### Requirement: The address ends with the launch

When a launch ends, its addresses SHALL stop working, and a call that is still passing through SHALL be cut off. A call at an ended address SHALL be refused.

#### Scenario: An address is used after its launch
- **WHEN** a program that a step left behind calls the address after the launch has ended
- **THEN** the call is refused with the status 403 and does not reach the service

### Requirement: The gateway refuses what no grant covers

The gateway SHALL ask the connector of the connection which acts a call is, and on what. It SHALL pass a call on only when a grant of the step covers each of the acts and the connection allows each of them. It SHALL refuse a call that the connector cannot read. A refused call SHALL NOT reach the service, SHALL get the status 403 with the reason, and SHALL be in the journal. The gateway SHALL NOT follow a redirect.

#### Scenario: A call without a grant
- **WHEN** a step with the grant `GET` on `/items` sends a `POST` to `/items`
- **THEN** the service gets no call, the step gets the status 403, and the journal holds the call with the outcome `refused` and the reason

#### Scenario: One push with two branches
- **WHEN** a step may push to one branch, and pushes to it and to `main` in one push
- **THEN** the whole push is refused

#### Scenario: A redirect inside the service
- **WHEN** a service answers with a redirect to `/items`, with its own address in front or without
- **THEN** the step gets the address of `/items` at the gateway, and a call there is checked like any other

### Requirement: The connector for GitHub knows its acts

The connector `github` SHALL know the acts `read`, `push`, `push-tag`, `delete-branch`, `open-pull-request`, `edit-pull-request`, `comment` and `merge`. It SHALL serve git at `<address>/<owner>/<repo>.git` and the REST API at `<address>/api/v3`. It SHALL read the branches and tags of a push from its body. It SHALL refuse every other call, GraphQL among them.

#### Scenario: A pull request and a merge
- **WHEN** a step may push to its own branch and open a pull request, and then also tries to merge it
- **THEN** the push and the pull request pass, and the merge is refused

### Requirement: A read without a credential passes by its host

A step with a grant for `hosts` SHALL get the gateway as a web proxy, in the argument `gateway_proxy`. The gateway SHALL pass on an encrypted connection, and a plain `GET` or `HEAD`, to a host that a grant names, and SHALL refuse any other host. A name that leads to this computer or into a private network SHALL be refused, unless the grant names that address itself.

#### Scenario: A package from a named host
- **WHEN** a step with a grant for `dl-cdn.alpinelinux.org` installs a package from there and then reads from `github.com`
- **THEN** the package is installed, the read from `github.com` is refused, and the journal holds both with their hosts

### Requirement: An encrypted read is for the host that a grant names

An encrypted read SHALL stay encrypted from end to end. The gateway SHALL refuse one whose greeting names another site than the host, and a connection that does not begin as an encrypted read.

#### Scenario: Another site behind a named host
- **WHEN** a step opens a connection to a host that a grant names, and begins an encrypted read for another site there
- **THEN** the read is refused, nothing of it reaches the host, and the journal names the site

### Requirement: A caller that is no step uses the same gateway

A part of the kernel that is no step, such as a trigger, SHALL reach the outside through one function of the gateway, with its actor and its grants: through a connection, or as a `GET` or `HEAD` from a host with no credential. The same rules and the same entries of the journal SHALL hold, with no run in them. The entry of such a read from a host SHALL also hold its path and its reply.

#### Scenario: A trigger reads a page
- **WHEN** a trigger with a grant for one host reads a page there, and then a page of another host
- **THEN** it gets the first page, the second read is refused, and the journal holds both with the actor

### Requirement: A program outside the kernel calls the outside over the web API

`POST /api/outside-calls` SHALL make one call as a caller that is no step. The request SHALL name the actor, of a kind that may start a run, the grants, the method, and either a `url` or a `connection` with a `path`. An actor of the kind `automation` or `live-data` SHALL name in `for` the person that it acts for. A request that is not well formed SHALL be answered with 400, and SHALL be no call.

#### Scenario: An automation reads a feed
- **WHEN** a program calls a connection for the automation `new advisories` of the person `local`, with a grant that covers the call
- **THEN** the service gets the credential, the program gets the reply with no credential in it, and the entry names the automation and the person

#### Scenario: A grant names a value of a memory
- **WHEN** a grant of the request holds `{memory:targets/repo}`
- **THEN** the answer is 400 and nothing goes out, because only a run has a memory

### Requirement: A program gets the reply of the service in the answer

A call that the service answered SHALL be answered with 200, with the status, the headers and the body of its reply, and the id of the entry in the journal. A body that is no text SHALL come as base64.

#### Scenario: The service does not have the page
- **WHEN** the service answers with the status 404
- **THEN** the program gets 200 with the status 404 in the answer

### Requirement: A refused call of a program is told apart from a broken one

A call that no grant or connection covers SHALL be answered with 403, and one that gave no whole reply with 502, both with the outcome and the id of the entry in the journal. A reply of more than 64 MiB, and one that takes longer than two minutes, SHALL count as broken. A connection that names `workflows` SHALL refuse a caller that is no step.

#### Scenario: A program asks for a path that no grant covers
- **WHEN** a program has the grant `GET` on `/items`, and calls `/secrets`
- **THEN** it gets 403 with the outcome `refused`, the service gets no call, and the journal holds the call

### Requirement: A web page makes no call to the outside

A request to `POST /api/outside-calls` with an `Origin` or a `Sec-Fetch-Site` SHALL be answered with 403 and SHALL be no call, also when the page is one of Loom itself.

#### Scenario: A page that a person has open
- **WHEN** a page of another site, of another program on the computer, or of the viewer sends a call that a grant covers
- **THEN** it is answered with 403, and nothing goes out

### Requirement: A program can leave the reply out of the store

With `keep_reply` set to `false`, the store SHALL NOT keep the body of the reply, and the entry SHALL hold its digest and its size.

#### Scenario: Live data is read again and again
- **WHEN** a program reads a page with `keep_reply` set to `false`
- **THEN** it gets the page, and the entry names the reply with `kept` set to `false`

### Requirement: A person sees the calls that belong to no run

`loom calls` SHALL list the newest calls of callers that are no step, each with its time, its actor, whom it acts for, and what came of it. A call that went out and has no end in the journal SHALL be listed as such.

#### Scenario: What happened this night
- **WHEN** an automation made two calls and a step made one, and a person runs `loom calls`
- **THEN** the two calls of the automation are listed, and that of the step is not

#### Scenario: Loom was killed in the middle of a call
- **WHEN** the journal holds the start of a call and no end
- **THEN** `loom calls` lists it, and says that it may have gone out

### Requirement: Each call to the outside is in the journal

Before a call goes out, the kernel SHALL write the entry `loom.outside_call.start`, and when it has ended, or was refused, the entry `loom.outside_call`. The second entry SHALL hold the actor, the connection, the acts with what they act on, each grant that allowed it, the outcome (`passed`, `refused`, `failed` or `cut`), the reason, the HTTP status, the sizes, the duration, and the digest of the kept reply. `loom status` and the viewer SHALL show each entry of a run.

#### Scenario: A reply can be read again
- **WHEN** a step reads from a service
- **THEN** the store gives back the reply as the step got it, by the digest in the entry

#### Scenario: The kernel dies in the middle of a call
- **WHEN** `loom serve` is killed while a call waits for its reply
- **THEN** the journal holds the start entry of the call with its acts, and no second entry

### Requirement: A call that cannot be recorded does not count

A call whose start entry cannot be written SHALL NOT go out. A launch in which the last entry of a call cannot be written SHALL fail. A reply of more than 64 MiB SHALL reach the step whole, and the entry SHALL hold only its digest and its size.

#### Scenario: A store that refuses the start entry
- **WHEN** the store refuses the start entry of a call
- **THEN** the service gets no call, and the step gets an error

### Requirement: A credential that does not come holds nothing up

When the command for a credential does not end within 30 seconds, the kernel SHALL stop it with all that it started, and the call SHALL fail. The end of a launch SHALL stop it too.

#### Scenario: A command that waits for an answer
- **WHEN** the command for a credential waits for a person
- **THEN** the call fails, the journal says that the command did not end, and other runs go on

### Requirement: A secret in the old way still works

A step that names `secrets` in its manifest SHALL get them as before.

#### Scenario: A step with a secret and no grant
- **WHEN** a step has an entry in `secrets` and no `grants`
- **THEN** its function gets the value as a Dagger secret, and the file of connections is not needed

### Requirement: A grant may read a value of a memory

An entry of `on` MAY hold `{memory:<name>/<pointer>}`, and an entry of `hosts` MAY be one. It SHALL stand for the value at that JSON Pointer in the memory of the run. The kernel SHALL put the value in before the launch, and the gateway SHALL see a grant like any other. In `on` the value SHALL be one text with no space and none of `*`, `#`, `{` and `}`. In `hosts` it SHALL be a list of hosts, and a list that is empty or not there SHALL give the step no host.

#### Scenario: One text says which repo and which hosts
- **WHEN** a step has a grant to read `{memory:repo/repo}` and a grant for the hosts `{memory:repo/hosts}`, and the memory `repo` holds `{"repo": "me/shop", "hosts": ["pypi.org"]}`
- **THEN** the step may read `me/shop` and reach `pypi.org`, and nothing else

#### Scenario: A value that is not exactly one repo
- **WHEN** the memory holds the repo `me/*`, `me/shop#main`, `me`, `me/shop/api` or `me/..`, and the connection is one to GitHub
- **THEN** `loom start` fails and starts no run

### Requirement: Only a person writes what a grant reads

A memory that a grant reads SHALL be declared and taken by the step, SHALL be JSON, and SHALL NOT have `write`. `loom start` SHALL refuse a run when that memory is bound to nothing, or to a revision that a run or a program made. `loom go-on` SHALL refuse the same for the memory that the new run is bound to, whether the earlier run was bound to it or the person binds it now.

#### Scenario: A step could choose what it may reach
- **WHEN** a workflow has a grant that reads a memory with `write`
- **THEN** `loom check` fails and names the step and the memory

#### Scenario: A run wrote the revision
- **WHEN** a person binds a revision to that memory that a run made, or one that a program made
- **THEN** `loom start` fails, says that no person made it, and starts no run

#### Scenario: A run that goes on with what a program wrote
- **WHEN** a person goes on from a run and binds the memory that a grant reads to a revision that a program made
- **THEN** the command fails, says that no person made it, and starts no run
