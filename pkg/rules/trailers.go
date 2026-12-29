package rules

import (
	"net/http"
	"strings"
)

// HasTrailers reports whether the headers of a response that has finished include trailers, which
// are the headers that a service sends after the body.
func HasTrailers(header http.Header) bool {
	if len(header["Trailer"]) > 0 {
		return true
	}
	for name := range header {
		if strings.HasPrefix(name, http.TrailerPrefix) {
			return true
		}
	}
	return false
}

// ApplyTrailers runs every rule on the trailers. The sets are the ones that the response had
// before the rules, so that a trailer gets the same decisions as a header. As in an informational
// response, the rules add no trailers and log nothing.
func (l *List) ApplyTrailers(before HeaderSets, header http.Header) {
	trailers := trailerNames(header)
	response := before.Response.values
	for key, name := range trailers {
		response[name] = cloneValues(header[key])
	}
	l.ApplyInformational(before, response)
	for key, name := range trailers {
		if values, ok := response[name]; ok {
			header[key] = values
		} else {
			delete(header, key)
		}
	}
}

// trailerNames returns the name of each trailer, by its key in the headers of the response. Go
// uses the name itself when the Trailer header announces it, and adds a prefix when it does not.
func trailerNames(header http.Header) map[string]string {
	names := make(map[string]string)
	for key := range header {
		if strings.HasPrefix(key, http.TrailerPrefix) {
			names[key] = http.CanonicalHeaderKey(strings.TrimPrefix(key, http.TrailerPrefix))
		}
	}
	for _, announced := range header["Trailer"] {
		for _, name := range strings.Split(announced, ",") {
			name = http.CanonicalHeaderKey(strings.TrimSpace(name))
			if _, ok := header[name]; ok {
				names[name] = name
			}
		}
	}
	return names
}
