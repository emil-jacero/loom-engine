package schema

import "struct"

// #Workflow is the schema for a loom.workflow/v1 manifest (workflow.json).
#Workflow: {
	schema:    "loom.workflow/v1"
	name:      string & !=""
	entry:     string & !=""
	steps:     #Steps
	memory?:   {[string & !=""]: #Memory}
	snapshot?: #Snapshot
	feedback?: #Feedback
	kinds?:    {[string & !=""]: #Kind}
}

// #Terminal is the closed set of terminal transition targets.
#Terminal: "deliver" | "abandon"

// #Target is a step id or terminal target named in a transition map.
#Target: string & !=""

// #Steps is a non-empty map of step ids to step declarations.
// Reserved terminal names cannot be used as step ids.
#Steps: struct.MinFields(1) & {
	[!="" & !="deliver" & !="abandon"]: #Step
}

// #Step is one state of a workflow: an agent step, a process step, a workflow
// step or a gate.
#Step: #AgentStep | #ProcessStep | #WorkflowStep | #GateStep

// #AgentStep is an LLM-backed workflow step backed by a Dagger module
// exposing the fixed entry function "run".
#AgentStep: {
	kind:           "agent"
	module:         string & !=""
	max_visits?:    int & >0
	config?:        {...}
	secrets?:       {[string & !=""]: string & !=""}
	builtin_tools?: [...(string & =~"^\\p{Lu}")]
	snapshot?:      string & !=""
	takes!:         [...#Take]
	gives!:         [...#Give]
	grants?:        [...#Grant]
	on?:            #AgentTransitions
}

// #ProcessStep is a workflow step that runs a program with no model. Its
// module exposes the same entry function "run" as that of an agent step, and
// it takes, gives and ends in the same way.
#ProcessStep: {
	kind:        "process"
	module:      string & !=""
	max_visits?: int & >0
	config?:     {...}
	secrets?:    {[string & !=""]: string & !=""}
	snapshot?:   string & !=""
	takes!:      [...#Take]
	gives!:      [...#Give]
	grants?:     [...#Grant]
	on?:         #AgentTransitions
}

// #WorkflowStep starts a run inside the run, of the workflow that it names. It
// ends when that run ends, and gives what that run delivered. The workflow is
// one whose folder lies beside this one. The checks after the schema refuse a
// workflow that contains itself, and what the inner workflow does not give.
// With each, it starts one run for every item of a list, and it ends when all
// of them have ended.
#WorkflowStep: {
	kind:        "workflow"
	workflow:    string & !=""
	max_visits?: int & >0
	each?:       #Each
	inputs: {
		question!: #Binding
		prompt?:   #Binding
	}
	memory?: {[string & !=""]: string & !=""}
	gives!:  [...#Give]
	grants?: [...#Grant]
	on?:     #AgentTransitions
}

// #Each is the list of a workflow step that starts one run for every item, and
// how many of those runs may be open at the same time.
#Each: {
	of!:    #Take
	limit!: int & >0
}

// #Binding is what an input of an inner run gets: a source, as an entry of
// takes names it, or the item that the run is for.
#Binding: #Take | {item!: true}

// #Grant is one leave of a step to reach the outside through the gateway: a
// connection of the person with the acts and what they act on, or the hosts
// that the step may read from with no credential. The Go checks after the
// schema refuse an entry that is neither or both.
#Grant: {
	connection?: string & !=""
	acts?:       [...(string & !="")]
	on?:         [...(string & !="")]
	hosts?:      [...(string & !="")]
}

// #Take names one thing that a step gets: an input of the run, a memory, the
// answer of a gate, or a thing that a step gives, by the id of the step and
// its name there. The Go checks after the schema refuse an entry that names no
// source or more than one, and a name that nothing gives.
#Take: {
	input?:  string & !=""
	memory?: string & !=""
	answer?: string & !=""
	step?:   string & !=""
	name?:   string & !=""
}

// #Give is one thing that a step hands over: a member of its output, whose
// media type is application/json, or a file. A name may end in /*, and a media
// type may be type/* or */*.
#Give: {
	name:       string & !=""
	kind?:      string & !=""
	media_type: string & !=""
}

// #AgentTransitions maps Loom's closed step outcomes to targets.
#AgentTransitions: {
	done?:     #Target
	ask?:      #Target
	escalate?: #Target
	limit?:    #Target
	invalid?:  #Target
}

// #Kind declares the fields of a kind of artifact that a step gives.
#Kind: {
	fields: {[string & !=""]: #KindField}
}

// #KindField is a value inside the JSON of an artifact: its type, its place as
// a JSON Pointer, and for a one_of its values in the order in which they sort.
#KindField: {
	type:    "text" | "number" | "time" | "one_of"
	at:      string
	values?: [...string]
}

// #GateStep pauses the run until a person or caller supplies a declared answer.
// A gate declares its gate kind; a gate with no gate_kind is a choice. A
// review declares the artifacts it shows, and may name the page that serves
// it. The Go checks after the schema refuse shows and page on a gate that is
// not a review, fields on a gate that is not a form, a form with no field, a
// pick with no values, values on a field that is not a pick, a review that
// shows nothing, a page that shows other than
// one artifact, and a page result that maps to an undeclared answer. A gate
// lists no methods. The title and the text say what the gate asks, for a list
// of the gates that wait, and asks names a thing that a step gives, a JSON
// object with a title and a text of its own for each run. A person can switch an
// optional gate off when a run starts, and the run then goes on with the
// answer when_off.
#GateStep: {
	kind:        "gate"
	answers:     [string & !="", ...(string & !="")]
	max_visits?: int & >0
	gate_kind?:  #GateKind
	optional?:   bool
	when_off?:   string & !=""
	shows?:      [string & !="", ...(string & !="")]
	page?:       #GatePage
	fields?:     {[string & !=""]: #GateField}
	title?:      string & !=""
	text?:       string & !=""
	asks?:       {step!: string & !="", name!: string & !=""}
	on?: {
		for a in answers {
			(a)?: #Target
		}
		if max_visits != _|_ {
			limit?: #Target
		}
	}
}

// #GateKind is what a gate asks of a person.
#GateKind: "choice" | "review" | "form"

// #GateField is one field of a form gate.
#GateField: {
	type:      "text" | "number" | "boolean" | "one_of"
	required?: bool
	values?:   [...string]
}

// #GatePage is the page of a review gate: a module function that shows the
// one artifact of the review and maps its results to answers of the gate.
// Its function defaults to "annotate" when omitted.
#GatePage: {
	module:   string & !=""
	function: *"annotate" | (string & !="")
	results: {
		approve:  string & !=""
		feedback: string & !=""
	}
}

// #ArtifactMethod is one way a person can give feedback on an artifact.
#ArtifactMethod: #CommandMethod | #ViewerMethod | #ArtifactAnnotateMethod

// #CommandMethod gives feedback through the command line.
#CommandMethod: {
	kind: "command"
}

// #ViewerMethod gives feedback over the web API, as the Pane does.
#ViewerMethod: {
	kind: "viewer"
}

// #ArtifactAnnotateMethod serves a review page for an artifact.
// Its function defaults to "annotate" when omitted.
#ArtifactAnnotateMethod: {
	kind:     "annotate"
	module:   string & !=""
	function: *"annotate" | (string & !="")
}

// #Memory declares a named memory, bound to a project artifact when a run
// starts. The media type says what it takes, and with none it takes text only.
#Memory: {
	description: string & !=""
	write?:      bool
	media_type?: string & !=""
}

// #Snapshot declares that the workflow reads a frozen snapshot of feedback
// and run records.
#Snapshot: {
	description: string & !=""
}

// #Feedback declares what a person can rate and correct on a run.
#Feedback: {
	scopes?:    {[string & !=""]: string & !=""}
	artifacts?: {[string & !=""]: #FeedbackArtifact}
}

// #FeedbackArtifact declares ratings, correctable items, and methods for one artifact.
#FeedbackArtifact: {
	ratings?: {[string & !=""]: #Rating}
	items?:   #FeedbackItems
	methods?: [#ArtifactMethod, ...#ArtifactMethod]
}

// #Rating is either "thumbs" or a bounded integer scale with a pass mark.
#Rating: "thumbs" | #ScaleRating

// #ScaleRating is a two-element [low, high] scale with a pass mark.
#ScaleRating: {
	scale: [int, int]
	pass:  int
}

// #FeedbackItems declares correctable items inside a JSON artifact.
#FeedbackItems: {
	path:    string & !=""
	key:     string & !=""
	fields?: {[string & !=""]: [string, ...string]}
}
