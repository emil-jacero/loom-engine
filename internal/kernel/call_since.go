package kernel

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"slices"
)

// What the end entry of a model call says has changed since the call that it
// goes on from. A provider can read the start of a request from its cache
// only as far as nothing changed, so this says why a call missed the cache.
// The names are in the order in which the parts are compared, and only the
// first change is named.
const (
	ChangedNothing  = "nothing"  // the call only adds to the call before
	ChangedModel    = "model"    // another model
	ChangedTools    = "tools"    // a tool came, went, moved or reads otherwise
	ChangedSystem   = "system"   // the system prompt
	ChangedMessages = "messages" // an earlier message was edited, moved or left out
	ChangedSettings = "settings" // another setting, such as the effort
)

// CallSince ties a model call to an earlier one of the same launch. Both are
// empty for a call that starts a conversation.
type CallSince struct {
	Call    string // the id of the earlier call
	Changed string
}

type digest = [sha256.Size]byte

// callParts are the parts of a request that the prompt cache depends on, as
// digests, so that a launch does not hold the text of all its calls.
type callParts struct {
	call     string
	model    string
	tools    []digest
	system   []digest
	messages []digest // one for each block of each message
	settings digest
}

// looseSettings are the fields of a request that the start of a prompt does
// not depend on. Any other field counts as a setting, also one that is new.
var looseSettings = map[string]bool{
	"stream": true, "max_tokens": true, "stop_sequences": true, "temperature": true, "top_p": true, "top_k": true,
	"metadata": true, "service_tier": true, "diagnostics": true, "cache_control": true,
}

// partsOf reads the parts of a request. Its anthropic-beta header counts as
// a setting.
func partsOf(call string, body []byte, header http.Header) callParts {
	parts := callParts{call: call}
	settings := sha256.New()
	for _, beta := range header.Values("anthropic-beta") {
		settings.Write([]byte(beta + "\n"))
	}
	fields := objectFields(body)
	// The order of the settings says nothing.
	slices.SortStableFunc(fields, func(a, b field) int { return bytes.Compare([]byte(a.name), []byte(b.name)) })
	for _, f := range fields {
		switch {
		case f.name == "model":
			json.Unmarshal(f.value, &parts.model) //nolint:errcheck // an odd model is an empty one
		case f.name == "tools":
			parts.tools = blocksOf(nil, f.value)
		case f.name == "system":
			parts.system = blocksOf(nil, f.value)
		case f.name == "messages":
			for _, message := range listOf(f.value) {
				var content json.RawMessage
				var rest []byte // the role, and what else stands beside the content
				for _, m := range objectFields(message) {
					if m.name == "content" {
						content = m.value
					} else if m.name != "cache_control" {
						rest = append(rest, m.name+":"+string(compact(m.value))+"\n"...)
					}
				}
				blocks := blocksOf(rest, content)
				if len(blocks) == 0 {
					blocks = []digest{sha256.Sum256(rest)}
				}
				parts.messages = append(parts.messages, blocks...)
			}
		case !looseSettings[f.name]:
			settings.Write([]byte(f.name + ":" + string(compact(f.value)) + "\n"))
		}
	}
	settings.Sum(parts.settings[:0])
	return parts
}

// since finds the call that now goes on from: the one with the longest equal
// start, then the one with the most equal messages in the same place, which
// also finds a call whose first message was edited, and the latest of those.
// A call that shares no message with any starts a conversation of its own.
func (now callParts) since(earlier []callParts) CallSince {
	var before *callParts
	start, most := 0, 0
	for i := range earlier {
		from, same := 0, 0
		for j, m := range earlier[i].messages {
			if j < len(now.messages) && now.messages[j] == m {
				if from == j {
					from++
				}
				same++
			}
		}
		if same > 0 && (from > start || from == start && same >= most) {
			before, start, most = &earlier[i], from, same
		}
	}
	if before == nil {
		return CallSince{}
	}
	changed := ChangedNothing
	switch {
	case now.model != before.model:
		changed = ChangedModel
	case !slices.Equal(now.tools, before.tools):
		changed = ChangedTools
	case !slices.Equal(now.system, before.system):
		changed = ChangedSystem
	case len(now.messages) < len(before.messages) || !slices.Equal(now.messages[:len(before.messages)], before.messages):
		changed = ChangedMessages
	case now.settings != before.settings:
		changed = ChangedSettings
	}
	return CallSince{Call: before.call, Changed: changed}
}

// blocksOf gives the digest of each block of a list, with beside in front of
// each. A plain text counts as one text block.
func blocksOf(beside []byte, raw json.RawMessage) []digest {
	list := listOf(raw)
	if text := bytes.TrimSpace(raw); len(text) > 0 && text[0] == '"' {
		list = []json.RawMessage{textBlock(text)}
	}
	digests := make([]digest, 0, len(list))
	for _, block := range list {
		digests = append(digests, sha256.Sum256(append(slices.Clone(beside), unmarked(block)...)))
	}
	return digests
}

func textBlock(text []byte) []byte {
	return slices.Concat([]byte(`{"type":"text","text":`), compact(text), []byte("}"))
}

// unmarked gives a block without its cache marks, which move along from call
// to call and change nothing. The order of its fields stays, because a cache
// compares what was sent.
func unmarked(block json.RawMessage) []byte {
	fields := objectFields(block)
	if fields == nil {
		return compact(block)
	}
	fields = slices.DeleteFunc(fields, func(f field) bool { return f.name == "cache_control" })
	if len(fields) == 2 {
		// The two ways to write a plain text block are one.
		for i, f := range fields {
			if f.name == "text" && fields[1-i].name == "type" && string(fields[1-i].value) == `"text"` {
				return textBlock(f.value)
			}
		}
	}
	var out bytes.Buffer
	for _, f := range fields {
		name, _ := json.Marshal(f.name)
		out.Write(name)
		out.WriteByte(':')
		if inner := listOf(f.value); f.name == "content" && inner != nil {
			// The blocks of a tool result can carry marks of their own.
			out.WriteByte('[')
			for _, b := range inner {
				out.Write(unmarked(b))
				out.WriteByte(',')
			}
			out.WriteString("],")
			continue
		}
		out.Write(compact(f.value))
		out.WriteByte(',')
	}
	return out.Bytes()
}

type field struct {
	name  string
	value json.RawMessage
}

// objectFields gives the fields of a JSON object in their order, or nil for
// anything else.
func objectFields(raw json.RawMessage) []field {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if open, err := dec.Token(); err != nil || open != json.Delim('{') {
		return nil
	}
	fields := []field{}
	for dec.More() {
		name, err := dec.Token()
		if err != nil {
			return nil
		}
		f := field{name: name.(string)} // the name of a field is a string
		if dec.Decode(&f.value) != nil {
			return nil
		}
		fields = append(fields, f)
	}
	return fields
}

// listOf gives the items of a JSON list, or nil for anything else.
func listOf(raw json.RawMessage) []json.RawMessage {
	var list []json.RawMessage
	if json.Unmarshal(raw, &list) != nil {
		return nil
	}
	return list
}

func compact(raw json.RawMessage) []byte {
	var out bytes.Buffer
	if json.Compact(&out, raw) != nil {
		return raw
	}
	return out.Bytes()
}
