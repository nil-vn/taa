# Performance tests

Representative search, list and API smoke-load scenarios are added here with explicit thresholds by their owning work packages.

Until an owning work package supplies such a workload, `make test-performance`
reports `NOT RUN` and exits non-zero. The authoritative gate records the
deferral explicitly and does not claim performance evidence.
