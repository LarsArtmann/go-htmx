package htmxtest

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"html"
	"maps"
	"net/http"
	"net/textproto"
	"slices"
	"strings"
)

const (
	htmxHeaderPrefix = "Hx-"

	idAttribute      = "id"
	oobAttribute     = "hx-swap-oob"
	dataOOBAttribute = "data-hx-swap-oob"

	commentOpen  = "<!--"
	commentClose = "-->"
	scriptOpen   = "<script"
)

// TriggerNames returns the event names of an Hx-Trigger style header value:
// Hx-Trigger, Hx-Trigger-After-Swap or Hx-Trigger-After-Settle. Both vendored
// runtimes read the value in two forms, and so does TriggerNames: a JSON
// object names its keys, in sorted order; anything else is a comma separated
// list of names, each trimmed. An empty name is dropped: the runtimes
// dispatch it and no listener has it. A value that starts with a brace but
// is no JSON object names no event, which is what the runtimes dispatch for
// it.
func TriggerNames(headerValue string) []string {
	value := strings.TrimSpace(headerValue)
	if value == "" {
		return nil
	}

	if value[0] == '{' {
		object, ok := triggerObject(value)
		if !ok {
			return nil
		}

		return slices.Sorted(maps.Keys(object))
	}

	names := make([]string, 0, strings.Count(value, ",")+1)
	for part := range strings.SplitSeq(value, ",") {
		if name := strings.TrimSpace(part); name != "" {
			names = append(names, name)
		}
	}

	return names
}

// HasTrigger reports whether an Hx-Trigger style header value names event.
func HasTrigger(headerValue, event string) bool {
	return slices.Contains(TriggerNames(headerValue), event)
}

// TriggerDetail decodes the detail of one event in an Hx-Trigger style header
// value into target. It returns false when the event is absent, carries no
// detail (a name in the comma separated list has none), or when the detail
// does not decode into target. The detail is decoded with encoding/json/v2,
// so a struct field matches its json tag exactly.
func TriggerDetail(headerValue, event string, target any) bool {
	raw, ok := triggerDetail(headerValue, event)
	if !ok {
		return false
	}

	return json.Unmarshal(raw, target) == nil
}

// HtmxHeaders returns the Hx-* response headers of header and their values,
// by canonical name. The Hx-* headers are all that htmx reads in a response,
// so the map is the whole HTMX answer. Several values of one header are
// joined with ", ", as a browser reads them; a header without a value is not
// carried.
func HtmxHeaders(header http.Header) map[string]string {
	carried := make(map[string]string)

	for name, values := range header {
		canonical := textproto.CanonicalMIMEHeaderKey(name)
		if !strings.HasPrefix(canonical, htmxHeaderPrefix) {
			continue
		}

		if value := strings.Join(values, ", "); value != "" {
			carried[canonical] = value
		}
	}

	return carried
}

// HasOOB reports whether body has an out-of-band envelope for the element
// id: an element whose id attribute is id and that carries hx-swap-oob (or
// data-hx-swap-oob), in either attribute order and with any swap value. The
// quotes are double or single, as this library's OOB, templ and a
// hand-written fragment write them.
//
// The scan is textual. An element a script names in its code counts, and
// nesting is not judged, although htmx swaps only a top-level element out of
// band unless allowNestedOobSwaps is set. A comment does not count: nothing
// inside one is an element.
func HasOOB(body, id string) bool {
	for index := 0; index < len(body); {
		next := strings.IndexByte(body[index:], '<')
		if next < 0 {
			return false
		}

		index += next

		var tag string

		tag, index = nextTag(body, index)
		if isOOBTag(tag, id) {
			return true
		}
	}

	return false
}

// HasScript reports whether the body contains a script element, whatever the
// case of the tag. The scan is textual: a script a script names in its code
// counts, a comment does not.
func HasScript(body string) bool {
	for index := 0; index < len(body); {
		next := strings.IndexByte(body[index:], '<')
		if next < 0 {
			return false
		}

		index += next

		switch {
		case strings.HasPrefix(body[index:], commentOpen):
			index = afterComment(body, index)
		case opensScriptTag(body[index:]):
			return true
		default:
			index++
		}
	}

	return false
}

// triggerObject parses the JSON object form of an Hx-Trigger style header
// value. A value that starts with a brace but is no JSON object is no
// object: the runtimes dispatch no event for it.
func triggerObject(headerValue string) (map[string]jsontext.Value, bool) {
	if headerValue == "" || headerValue[0] != '{' {
		return nil, false
	}

	var object map[string]jsontext.Value
	if err := json.Unmarshal([]byte(headerValue), &object); err != nil {
		return nil, false
	}

	return object, true
}

// triggerDetail returns the raw JSON detail of one event of the object form.
func triggerDetail(headerValue, event string) (jsontext.Value, bool) {
	object, ok := triggerObject(headerValue)
	if !ok {
		return nil, false
	}

	raw, ok := object[event]

	return raw, ok
}

// nextTag scans body from the "<" at start and returns the text of the
// opening tag between its brackets, and the index just past its ">" or at
// the end of body. Anything else the "<" starts is no opening tag: a closing
// tag, a comment, a declaration, or a less-than sign in text. The text is
// empty then, and the index moves past it, a whole comment included.
func nextTag(body string, start int) (string, int) {
	switch {
	case strings.HasPrefix(body[start:], commentOpen):
		return "", afterComment(body, start)
	case start+1 >= len(body) || !isTagNameStart(body[start+1]):
		return "", start + 1
	}

	for index := start + 1; index < len(body); {
		switch body[index] {
		case '>':
			return body[start+1 : index], index + 1
		case '"', '\'':
			closing := strings.IndexByte(body[index+1:], body[index])
			if closing < 0 {
				return "", len(body)
			}

			index += closing + len(`""`)
		default:
			index++
		}
	}

	return "", len(body)
}

// afterComment returns the index just past the comment that starts at start,
// or the end of body for a comment that never closes.
func afterComment(body string, start int) int {
	closing := strings.Index(body[start+len(commentOpen):], commentClose)
	if closing < 0 {
		return len(body)
	}

	return start + len(commentOpen) + closing + len(commentClose)
}

// isOOBTag reports whether tag, the text of an opening tag, is an
// out-of-band envelope for the element id.
func isOOBTag(tag, id string) bool {
	value, ok := attribute(tag, idAttribute)
	if !ok || html.UnescapeString(value) != id {
		return false
	}

	_, oob := attribute(tag, oobAttribute)
	if !oob {
		_, oob = attribute(tag, dataOOBAttribute)
	}

	return oob
}

// attribute returns the value of the attribute name in tag, the text of an
// opening tag, and reports whether the tag carries the attribute. Names
// compare without regard to case, as HTML reads them; a bare attribute has
// the empty value.
func attribute(tag, name string) (string, bool) {
	for index := 0; index < len(tag); {
		index = skipSeparators(tag, index)
		if index == len(tag) {
			break
		}

		nameStart := index
		for index < len(tag) && !isAttributeNameEnd(tag[index]) {
			index++
		}

		attributeName := tag[nameStart:index]
		index = skipBlanks(tag, index)

		var value string
		if index < len(tag) && tag[index] == '=' {
			value, index = attributeValue(tag, skipBlanks(tag, index+1))
		}

		if strings.EqualFold(attributeName, name) {
			return value, true
		}
	}

	return "", false
}

// attributeValue scans the value of the attribute that starts at index in
// tag and returns it with the index just past it: a quoted value ends at its
// quote, an unquoted one at the next blank.
func attributeValue(tag string, index int) (string, int) {
	if index == len(tag) {
		return "", index
	}

	quote := tag[index]
	if quote == '"' || quote == '\'' {
		end := scanUntil(tag, index+1, func(current byte) bool { return current == quote })

		return tag[index+1 : end], min(end+1, len(tag))
	}

	end := scanUntil(tag, index, isBlank)

	return tag[index:end], end
}

// opensScriptTag reports whether body starts with a script opening tag, "<"
// followed by the tag name and a blank, ">" or "/".
func opensScriptTag(body string) bool {
	if len(body) <= len(scriptOpen) || !strings.EqualFold(body[:len(scriptOpen)], scriptOpen) {
		return false
	}

	return isBlank(body[len(scriptOpen)]) ||
		body[len(scriptOpen)] == '>' ||
		body[len(scriptOpen)] == '/'
}

// scanUntil returns the first index at or after start where stop holds, or
// the end of s.
func scanUntil(s string, start int, stop func(byte) bool) int {
	index := start
	for index < len(s) && !stop(s[index]) {
		index++
	}

	return index
}

// skipBlanks returns the first index at or after start that is no blank.
func skipBlanks(s string, start int) int {
	return scanUntil(s, start, func(current byte) bool { return !isBlank(current) })
}

// skipSeparators returns the first index at or after start that is neither a
// blank nor the slash of a self-closing tag.
func skipSeparators(s string, start int) int {
	return scanUntil(
		s,
		start,
		func(current byte) bool { return !isBlank(current) && current != '/' },
	)
}

func isAttributeNameEnd(current byte) bool {
	return isBlank(current) || current == '=' || current == '/'
}

func isTagNameStart(current byte) bool {
	return current >= 'a' && current <= 'z' || current >= 'A' && current <= 'Z'
}

// isBlank reports whether current is an HTML blank: space, tab, form feed,
// carriage return or line feed.
func isBlank(current byte) bool {
	return current == ' ' || current == '\t' || current == '\f' || current == '\r' ||
		current == '\n'
}
