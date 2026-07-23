# Contributing

This is primarily a personal learning repository, but issues and suggestions are welcome.

## Ground rules

- **Implementation is written from scratch.** The whole point is understanding the
  mechanisms, so please don't submit drop-in consensus/replication libraries.
- **Test-first.** Every change to a lab starts with a failing test (red → green →
  refactor). See each lab's `README.md` for its acceptance test.
- **Chaos-verified.** A test that only passes on a healthy network doesn't count. Run
  `make test` (which uses `-race`).

## Workflow

1. Open (or comment on) an issue describing the lab or fix. Labs use the `lab:NN` labels.
2. Branch with a conventional name: `feat/lab-01-dedup`, `fix/election-timeout`, etc.
3. Commit with [Conventional Commits](https://www.conventionalcommits.org/):
   `feat(lab01): add server-side dedup table`.
4. Ensure `make check` passes (gofmt, vet, race tests).
5. Open a PR linked to the issue.

## Commit scope convention

Use the lab as the scope: `feat(lab03): randomized election timeout`,
`docs(roadmap): clarify Lab 05 exit criteria`, `test(lab01): add stable-request-id case`.
