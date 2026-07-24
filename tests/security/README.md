# Security tests

Tenant isolation, authorization, CSRF, upload and other adversarial suites are added here by their owning work packages.

Security cases that exercise backend unit or integration contracts remain in
their owning centralized package and use a `TestSEC_<AREA>_<number>_*` Go test
name. `make test-security` selects those cases explicitly and fails if it does
not execute at least one passing security case. Standalone adversarial suites
will be added in this directory by their owning work packages.
