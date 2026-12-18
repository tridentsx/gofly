# Contributing to GoFly

Contributions are welcome: bug fixes, aircraft tuning, scenery, documentation
and photographic airfields.

## Contributor licence agreement

Before a pull request can be merged, you sign the
[GoFly Contributor Licence Agreement](CLA.md) once. You keep the copyright in
your work. The CLA lets the maintainer license GoFly, including your
contribution, under any terms in future, for example a commercial edition.

On your first pull request the CLA Assistant bot posts a comment. Reply with
exactly:

> I have read the CLA Document and I hereby sign the CLA

The check then passes for this and all your later pull requests.

## Code and documentation

1. Fork the repository and create a branch from `main`.
2. Follow the [build guide](README.md#build-and-release). Run
   `go test ./...` and `go vet ./...` from the repository root, and the same
   in `desktop/kaiju` with `CGO_ENABLED=0`.
3. Keep changes focused, and describe what you changed and how you tested
   it in the pull request. For visual changes include a screenshot from
   GoFly's `-shot` option.
4. Third-party assets need a licence that allows commercial use and changes,
   such as CC BY 4.0, CC0, MIT or Apache 2.0. Add the source, author and
   licence to [credits](docs/validation/credits.txt).

## Photographic airfields

Follow the [airfield contribution guide](airfields/README.md). Photographs must
be licensed CC BY 4.0 or CC0 1.0, and must be your own or submitted with the
photographer's written permission.

## Licence

GoFly is licensed under the [PolyForm Noncommercial License 1.0.0](LICENSE).
Your contribution is distributed to others under that licence, and the
maintainer may also license it under other terms as described in the CLA.
