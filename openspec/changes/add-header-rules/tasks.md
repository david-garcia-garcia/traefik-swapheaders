# Tasks

## 1. Rules

- [x] 1.1 Add `pkg/rules` with rule validation, and header sets with the six actions
- [x] 1.2 Cover validation and every action with Go tests

## 2. Plugin

- [x] 2.1 Run both phases from the interceptor, including 1xx, empty responses and `Host`
- [x] 2.2 Translate the legacy options to rules and keep their existing tests passing unchanged
- [x] 2.3 Warn about unknown options and about forgeable logged values
- [x] 2.4 Cover phases, header sets, isolation and concurrency with Go tests

## 3. Integration

- [x] 3.1 Extend the test service and the Traefik stack, with ports that can be changed
- [x] 3.2 Cover every action, phase, header set, provider and htransformation use case in Traefik
- [x] 3.3 Cover invalid configurations in Traefik

## 4. Documentation

- [x] 4.1 Document the rules, middleware order and htransformation migration in `README.md`
