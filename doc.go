// Package ocpisdk helps to write a module of the EVCore OCPI engine in Go.
//
// A module of the engine is an HTTP program that follows
// [github.com/evcorehq/ocpi-contract]. This package will take over the work
// that every module has in common: read the party headers, write the OCPI
// response format, serve and follow paginated lists, and call the Core API and
// the gateway. No module needs it: the contract is enough, in any language.
//
// # Status
//
// This package exports nothing yet. Milestone M4 extracts it from the first
// module, Locations. Until then, use these packages to write a module in Go:
//
//   - [github.com/evcorehq/ocpi-contract] reads the party headers.
//   - [github.com/evcorehq/ocpi230http] reads and writes the message IDs, the
//     pagination, the response format and the JSON of each object.
//   - [github.com/evcorehq/ocpi-contract/conformance] checks the module.
package ocpisdk
