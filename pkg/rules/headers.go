package rules

import "net/http"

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

// Headers is one header set. It changes the map it was created with.
type Headers struct {
	values http.Header

	// Changes to apply later to another map. Nil when they are not recorded.
	replaced map[string]bool
	added    http.Header
}

// NewHeaders returns a header set that writes to values.
func NewHeaders(values http.Header) *Headers {
	return &Headers{values: values}
}

// NewRecordedHeaders returns a header set that also records its changes for ApplyChanges.
func NewRecordedHeaders(values http.Header) *Headers {
	return &Headers{values: values, replaced: make(map[string]bool), added: make(http.Header)}
}

// ApplyChanges repeats the recorded changes on destination. Added values go after the ones
// that destination has, and overwritten or deleted headers replace them.
func (h *Headers) ApplyChanges(destination http.Header) {
	for name := range h.replaced {
		values, ok := h.values[name]
		if !ok {
			delete(destination, name)
			continue
		}
		destination[name] = cloneValues(values)
	}
	for name, values := range h.added {
		destination[name] = append(cloneValues(destination[name]), values...)
	}
}

// has reports whether the header exists, even with an empty value.
func (h *Headers) has(name string) bool {
	return len(h.values[name]) > 0
}

// set overwrites the values of a header.
func (h *Headers) set(name string, values []string) {
	h.values[name] = values
	h.recordReplaced(name)
}

// add adds values to a header.
func (h *Headers) add(name string, values []string) {
	h.values[name] = append(cloneValues(h.values[name]), values...)
	if h.replaced != nil && !h.replaced[name] {
		h.added[name] = append(h.added[name], values...)
	}
}

// remove deletes a header.
func (h *Headers) remove(name string) {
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
