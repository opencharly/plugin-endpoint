# DESIGN.md — plugin-endpoint: the type `endpoint`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of
the capability type `endpoint`, which this repository serves. Its rules have ids of their own,
`D-ENDPOINT-<n>`.

**D-ENDPOINT-1 The capability type `endpoint` names a port that the software of one node serves and another
node calls.** Under `provide:` a node says where its software is reached — by name, with its port,
transport, protocol, host and path (`schema.#Endpoint`); under `need:` or `use:` a node names the endpoint
it asks for and the protocol it speaks there.

**D-ENDPOINT-2 An endpoint's address is its port, transport, protocol, host and path together.** Endpoints of
one stack may share a port and transport where their `path` or `host` differs, and never a whole address.

**D-ENDPOINT-3 The `bind` of `endpoint` answers `invalid` unless the provide states the `protocol` that the
need or use states.**

**D-ENDPOINT-4 A check, a document or a test reaches an endpoint by its name, never by a host port.** The
`status` command shows each node's resolved endpoint → address:port, which the publication store answers
from state: a pinned or a derived one also while the node is stopped, because it stays the same; the one
of an `auto` port only while it runs; and none for a node that is not realized.
