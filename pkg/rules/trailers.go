package rules

import (
	"net/http"
	"strings"
)

// ForTrailers returns the function that runs the rules on the trailers, which are the headers
// that a service sends after the body. It has to be called before Apply, because the rules see
// the same headers as in the response. As in an informational response, they add no trailers
// and log nothing.
func (l *List) ForTrailers(sets HeaderSets) func(header http.Header) {
	before := sets.clone()
	return func(header http.Header) {
		trailers := trailerNames(header)
		if len(trailers) == 0 {
			return
		}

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
