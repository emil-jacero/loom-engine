# A gate is answered through declared methods

Status: decided by the owner, 2026-11-27. Milestone 2 in `docs/roadmap.md`. The first change that builds on it is `add-gate-ui`. Points 2, 3 and 4 are superseded for gates by ADR 0029, 2026-12-22: a gate declares its kind, each method serves the kinds it can, and the page of a review gate, not a method entry, maps its results to the gate's answers. The consequences about the list of methods of a gate hold no longer. Points 1, 5, 6 and 7 stand, and an artifact keeps its list of methods. Since milestone 10, that list also takes `viewer`, the web API, and an artifact with no list allows the command line and the web API.

**Context.** A gate waits for a person's answer. Until now there was one way to give it: `loom answer` on the command line. Milestone 2 adds a second way, a page in the browser that shows an artifact and takes comments on it. Later workflows need more ways: a form with fields, and a gate card in a frontend. The owner wants this to be modular. A gate can be answered in several ways, and the workflow's author says which ways are allowed. The same holds for feedback on an artifact of a run that is delivered, such as a report. The kernel knows no workflow and names no product (principle 7). The wider design is in `docs/loom-v1/feedback-architecture.md`, and the store that every method writes to is in ADR 0008.

## Decided

1. **A person answers a gate through a method.** A method is one way to give the answer. The command line is a method. A page in the browser is a method.
2. **The workflow declares the allowed methods of each gate.** The list is part of the topology, and the workflow's author owns it. A run keeps its own copy of the topology, so the list holds for the whole run.
3. **The command line is a method like any other.** A gate with no list allows the command line only, as before this decision. A gate with a list allows exactly the methods on it. The kernel refuses an answer that comes through a method that the gate does not list.
4. **Each method has a kind, and the kind fixes what comes back.** The kind `command` gives one of the gate's answers, with an optional comment and an optional file of feedback records. The kind `annotate` gives one of two results, approve or feedback, with feedback records on the artifacts that the method shows. The method's entry maps each result to one of the gate's answers. The name `form` is kept for a later kind.
5. **A page method names a module and a function, and the kernel calls that module.** The value is a reference that Dagger resolves. Today it is the name of a module in the modules folder. A reference to a published module fits later, with no change to this decision.
6. **An artifact has the same kind of list.** The workflow declares the methods through which a person gives feedback on an artifact. That covers the report of a run that is delivered, which no gate shows.
7. **The kernel checks every result, whatever the method.** A method only carries an answer and records to the kernel. The kernel checks them and saves them in one transaction (ADR 0008).

## Considered

- **One page per gate, declared as a single block.** This was the first design. Rejected: it allows one way only, and the command line stays a special case outside the workflow.
- **The command line always works, and the list names only the extra methods.** Rejected: an author cannot require that a person looks at the artifact, so the list is only partly the author's.
- **The method names a function of the workflow's own module,** and that function calls the page module. Rejected: every workflow carries a wrapper function, a dependency and generated code for a part that it only wants to configure.
- **A page only at a gate, with a second gate after the report.** Rejected: every run then waits for a person before it is delivered, and feedback that comes days later has no page.
- **A fixed rule in the kernel for what each button of a page means.** Rejected: a gate's answers belong to the workflow, so the workflow maps the results of a kind to them.

## Consequences

- A workflow gets a page with one entry in its topology and no code.
- The topology format grows. It is a public contract.
- The arguments of a page function, and the result of each kind, are a contract between the kernel and every page module.
- `loom answer` is refused at a gate that does not list the command line.
- A gate that lists only a page has no way out when the page cannot start. Loom has no command that ends a waiting run. An author who lists the command line too keeps a way out.
- The journal record of an answer names the method that gave it.

## Review when

A second kind is built, a gate goes to a project role on a team platform, or Dagger settles how a published module is referenced.
