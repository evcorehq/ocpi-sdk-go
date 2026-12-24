# ocpi-sdk-go

[![CI](https://github.com/evcorehq/ocpi-sdk-go/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/ocpi-sdk-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/ocpi-sdk-go.svg)](https://pkg.go.dev/github.com/evcorehq/ocpi-sdk-go)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/ocpi-sdk-go?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`ocpi-sdk-go` helps to write a module of the EVCore OCPI engine in Go.

> **Status:** in development, before v1.0.0. The API can change in any
> commit. [CHANGELOG.md](CHANGELOG.md) lists each change.

## Overview

A module of the engine is a program that follows the
[contract](https://github.com/evcorehq/ocpi-contract). This package takes the
common work off its hands: it reads the party headers, writes the OCPI
response envelope, handles pagination, and calls the Core API and the gateway.

No module needs this package. The contract is enough, in any language.

The package is empty. Milestone M4 extracts it from the first module,
Locations, and not before. Today the repository holds only its tooling.

| It does | It never does, and where that lives |
| --- | --- |
| Read the party headers and write the OCPI response format | Define them: [ocpi-contract](https://github.com/evcorehq/ocpi-contract) |
| Call the Core API and send requests through the gateway | Hold a token or call another party: [ocpi-gateway](https://github.com/evcorehq/ocpi-gateway) |
| Serve and follow paginated lists | Know the objects of one module: `ocpi-module-<name>` and the OCPI types libraries |

`ocpi-sdk-go` is one piece of the EVCore OCPI engine. Every piece can be
used alone, by any project.

## Requirements

- Go 1.26 or later.
- Docker, only to run the integration and end-to-end tests.

## Dependencies

The standard library comes first. This module uses only these outside
modules:

| Module | Why |
| --- | --- |
| None | `ocpi-sdk-go` uses the standard library only. |

## Documentation

- [docs/](docs/README.md): design notes and architecture decision records.
- [docs/testing.md](docs/testing.md): the testing policy: the test
  levels, what a change owes, and how to run each level.
- [AGENTS.md](AGENTS.md): the commands and rules for people and coding
  agents who change this repository.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). By opening a pull request you accept
the [Contributor License Agreement](CLA.md).

## License

[MIT](LICENSE), copyright Alexis Sánchez.
