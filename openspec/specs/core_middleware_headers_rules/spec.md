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

### Requirement: Conditions

A rule SHALL run only when every condition of its `when` list is true at that moment. A condition reads the values of a header of any header set, or the status code of the response, which is not a header. It is true when one value matches `pattern`, or when the header exists if there is no `pattern`, and `not` inverts it. The middleware SHALL reject a condition that reads the response or its status in `onRequest`.

#### Scenario: Status and header

- **WHEN** a rule has a condition on `status` and another on the response `Content-Type`
- **THEN** it runs only for the responses that meet both

#### Scenario: Missing header

- **WHEN** a condition has a header, `not: true` and no `pattern`
- **THEN** the rule runs only when that header does not exist

### Requirement: Write only when missing

With `onlyIfMissing`, `set`, `copy` and `move` SHALL NOT change a header that exists, even with an empty value, and a `move` that cannot write SHALL keep the header it read.

#### Scenario: Default value

- **WHEN** a rule sets a response header with `onlyIfMissing` and the backend sends it
- **THEN** the client receives the value of the backend

### Requirement: Values are literal

The middleware SHALL write `value` exactly as configured, so that generated values can be added later as another field without changing existing configurations.

#### Scenario: Text that looks like a variable

- **WHEN** a rule sets a header to `${path}`
- **THEN** the backend receives `${path}`

### Requirement: Host is selected only by name

The middleware SHALL treat `Host` as a request header that only a literal name selects.

#### Scenario: Broad regex

- **WHEN** a rule with `headerRegex: ".*"` deletes request headers
- **THEN** the backend still receives the original Host

### Requirement: Invalid rules stop the middleware from loading

The middleware SHALL reject unknown actions, missing fields, and unknown or unused fields of a rule, with an error that names the phase and the index of the rule. It SHALL also reject unknown options outside the rules, and a `replacement` that uses a group that `pattern` does not have.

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

### Requirement: Names do not depend on the case

A rule or a condition SHALL select a header whatever the case of its name in the header map, which other middlewares can write in a form that is not canonical. A header that no rule changes SHALL keep its name as it is.

#### Scenario: Header of another middleware

- **WHEN** `basicAuth` writes `X-WebAuth-User` and an `onRequest` rule deletes that header
- **THEN** the backend does not receive it

### Requirement: Trailers gain no headers

The middleware SHALL apply the `onResponse` rules to the trailers of a response, with the headers that the response had before the rules, without adding any trailer and without changing the logged request.

#### Scenario: Hidden header sent after the body

- **WHEN** a rule deletes or moves a response header and the backend sends it as a trailer, announced or not
- **THEN** the client does not receive it

### Requirement: Response headers can be logged without reaching the client

The middleware SHALL allow moving response headers to the logged request, and SHALL log a warning at startup when a rule writes a response header to the request and no `onRequest` rule is known to remove the value sent by the client.

#### Scenario: Forged value

- **WHEN** `onRequest` deletes a header that `onResponse` moves to the request, a client sends it and the backend returns none
- **THEN** the access log does not record the value of the client
