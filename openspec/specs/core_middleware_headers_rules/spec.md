# core_middleware_headers_rules Specification

## Purpose

Header rules that the middleware applies to requests and responses.

## Requirements

### Requirement: Rules run in an explicit phase and order

The middleware SHALL run `onRequest` rules before calling the next handler and `onResponse` rules before the response headers are sent, each list in its written order.

#### Scenario: Later rule sees the earlier one

- **WHEN** `onRequest` sets a header and the next rule replaces part of its value
- **THEN** the backend receives the replaced value

#### Scenario: Next handler writes nothing

- **WHEN** the next handler returns without writing a response
- **THEN** the `onResponse` rules still apply

### Requirement: Rules name their header set

Every rule SHALL name the header sets it uses among `request`, `response` and `originalRequest`. The middleware SHALL reject a rule that uses the response in `onRequest`, writes to `originalRequest`, or writes the request `Host` in `onResponse`.

#### Scenario: Request write in the response phase

- **WHEN** an `onResponse` rule sets a request header
- **THEN** the access log records it, and neither the backend nor the client receives it

#### Scenario: Original value after a delete

- **WHEN** `onRequest` deletes a request header and `onResponse` copies it from `originalRequest` to the response
- **THEN** the backend does not receive it and the client receives the value it sent

### Requirement: Actions

The middleware SHALL support `set`, `delete`, `replace`, `case`, `copy` and `move`. A written value SHALL overwrite the destination, unless `append` is true: it is then added as another value, or joined into one value when `separator` is set. A rule whose source header is missing SHALL do nothing.

#### Scenario: Collect by regex

- **WHEN** a `move` with `headerRegex` and `toHeader` matches several headers
- **THEN** the destination holds every value and the matched headers are gone

### Requirement: Host is selected only by name

The middleware SHALL treat `Host` as a request header that only a literal name selects.

#### Scenario: Broad regex

- **WHEN** a rule with `headerRegex: ".*"` deletes request headers
- **THEN** the backend still receives the original Host

### Requirement: Invalid rules stop the middleware from loading

The middleware SHALL reject unknown actions, missing fields, and unknown or unused fields of a rule, with an error that names the phase and the index of the rule. It SHALL also reject unknown options outside the rules.

#### Scenario: Misspelled field

- **WHEN** a rule contains `tarjet: request`
- **THEN** the middleware does not load and the error names `tarjet`

#### Scenario: Unknown option

- **WHEN** the configuration has an option that does not exist
- **THEN** the middleware does not load and the error names the option

### Requirement: Informational responses gain no headers

On a 1xx response other than 101, the middleware SHALL apply the `onResponse` rules to the headers of that response without adding any, and SHALL NOT change the logged request. Every `onResponse` rule SHALL then apply to the final response with its own headers.

#### Scenario: Early hints

- **WHEN** the backend sends a `103` and then the final response
- **THEN** a deleted header is in neither of them, and a header set by a rule is only in the final one

#### Scenario: Redacted value

- **WHEN** a rule redacts a response header, the next one copies it to the request, and the `103` has that header
- **THEN** neither the client nor the access log gets the original value

### Requirement: Response headers can be logged without reaching the client

The middleware SHALL allow moving response headers to the logged request, and SHALL log a warning at startup when a rule writes a response header to the request and no `onRequest` rule is known to remove the value sent by the client.

#### Scenario: Forged value

- **WHEN** `onRequest` deletes a header that `onResponse` moves to the request, a client sends it and the backend returns none
- **THEN** the access log does not record the value of the client
