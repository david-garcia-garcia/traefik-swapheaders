# Tasks

## 1. Rules

- [ ] 1.1 Add `pkg/rules` with rule validation, and header sets with the six actions
- [ ] 1.2 Cover validation and every action with Go tests

## 2. Plugin

- [ ] 2.1 Run both phases from the interceptor, including 1xx, empty responses and `Host`
- [ ] 2.2 Translate the legacy options to rules and keep their existing tests passing unchanged
- [ ] 2.3 Warn about unknown options and about forgeable logged values
- [ ] 2.4 Cover phases, header sets, isolation and concurrency with Go tests

## 3. Integration

- [ ] 3.1 Extend the test service and the Traefik stack, with ports that can be changed
- [ ] 3.2 Cover every action, phase, header set, provider and htransformation use case in Traefik
- [ ] 3.3 Cover invalid configurations in Traefik

## 4. Documentation

- [ ] 4.1 Document the rules, middleware order and htransformation migration in `README.md`
