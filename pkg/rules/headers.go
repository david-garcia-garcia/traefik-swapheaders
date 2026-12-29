package rules

import (
	"net/http"
	"sort"
)

// HostHeader is the name under which a request header set holds the request host,
// which Go keeps out of the header map.
const HostHeader = "Host"

// HeaderSets are the headers that the rules of one request can use.
// A set that no rule uses can be nil.
type HeaderSets struct {
	Original *Headers
	Request  *Headers
	Response *Headers

	// Status is the status code of the response, for the conditions.
	Status int
	// Path is the path of the request, for the logs.
	Path string
}

// isHeaderSet reports whether a header set has this name.
func isHeaderSet(name string) bool {
	return name == SetRequest || name == SetResponse || name == SetOriginalRequest
}

// byName returns the header set that a rule names.
func (s HeaderSets) byName(name string) *Headers {
	switch name {
	case SetOriginalRequest:
		return s.Original
	case SetResponse:
		return s.Response
	default:
		return s.Request
	}
}

// clone returns a copy of the sets that rules can change.
func (s HeaderSets) clone() HeaderSets {
	if s.Request != nil {
		s.Request = NewHeaders(s.Request.values.Clone())
	}
	if s.Response != nil {
		s.Response = NewHeaders(s.Response.values.Clone())
	}
	return s
}

// Headers is one header set. It changes the map it was created with.
type Headers struct {
	values http.Header

	// Names of values that are not canonical, by the canonical one. Other middlewares can write
	// them, such as the headerField of basicAuth. Nil in almost every request.
	spellings map[string][]string

	// Changes to apply later to another map. Nil when they are not recorded.
	replaced map[string]bool
	added    http.Header
}

// NewHeaders returns a header set that writes to values.
func NewHeaders(values http.Header) *Headers {
	headers := &Headers{values: values}
	for name := range values {
		canonical := http.CanonicalHeaderKey(name)
		if canonical == name || canonical == HostHeader {
			continue
		}
		if headers.spellings == nil {
			headers.spellings = make(map[string][]string)
		}
		headers.spellings[canonical] = append(headers.spellings[canonical], name)
	}
	for _, names := range headers.spellings {
		sort.Strings(names) // so that the result is always the same
	}
	return headers
}

// NewRecordedHeaders returns a header set that also records its changes for ApplyChanges.
func NewRecordedHeaders(values http.Header) *Headers {
	headers := NewHeaders(values)
	headers.replaced = make(map[string]bool)
	headers.added = make(http.Header)
	return headers
}

// ApplyChanges repeats the recorded changes on destination. Added values go after the ones
// that destination has, and overwritten or deleted headers replace them.
func (h *Headers) ApplyChanges(destination http.Header) {
	changed := NewHeaders(destination)
	for name := range h.replaced {
		if values, ok := h.values[name]; ok {
			changed.set(name, cloneValues(values))
		} else {
			changed.remove(name)
		}
	}
	for name, values := range h.added {
		changed.add(name, values)
	}
}

// names returns the canonical name of every header.
func (h *Headers) names() []string {
	names := make([]string, 0, len(h.values))
	for name := range h.values {
		if h.spellings == nil || len(h.spellings[http.CanonicalHeaderKey(name)]) == 0 {
			names = append(names, name)
		}
	}
	for name := range h.spellings {
		names = append(names, name)
	}
	return names
}

// get returns the values of a header, whatever the case of its name.
func (h *Headers) get(name string) []string {
	others := h.spellings[name]
	if len(others) == 0 {
		return h.values[name]
	}
	values := cloneValues(h.values[name])
	for _, other := range others {
		values = append(values, h.values[other]...)
	}
	return values
}

// removeSpellings deletes the names of a header that are not canonical.
func (h *Headers) removeSpellings(name string) {
	for _, other := range h.spellings[name] {
		delete(h.values, other)
	}
	delete(h.spellings, name)
}

// has reports whether the header exists, even with an empty value.
func (h *Headers) has(name string) bool {
	return len(h.get(name)) > 0
}

// set overwrites the values of a header.
func (h *Headers) set(name string, values []string) {
	h.removeSpellings(name)
	h.values[name] = values
	h.recordReplaced(name)
}

// add adds values to a header.
func (h *Headers) add(name string, values []string) {
	all := append(cloneValues(h.get(name)), values...)
	h.removeSpellings(name)
	h.values[name] = all
	if h.replaced != nil && !h.replaced[name] {
		h.added[name] = append(h.added[name], values...)
	}
}

// remove deletes a header.
func (h *Headers) remove(name string) {
	h.removeSpellings(name)
	delete(h.values, name)
	h.recordReplaced(name)
}

// recordReplaced notes that the header no longer depends on its previous values.
func (h *Headers) recordReplaced(name string) {
	if h.replaced == nil {
		return
	}
	h.replaced[name] = true
	delete(h.added, name)
}

// cloneValues returns a copy, so that two header sets never share a slice.
func cloneValues(values []string) []string {
	return append([]string(nil), values...)
}
