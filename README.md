# plugin-endpoint

The capability type `endpoint`: a port that the software of one node serves and another node calls.

## What it provides

- `type:endpoint` — an entry of `provide:` that says where the software is reached, and an entry of `need:` or `use:`
  that asks for it by name.

## Use it

A repository that names the type declares this plugin in its `charly.yml`, unless its charly has the type built in:

```yaml
plugin:
  endpoint: '@github.com/opencharly/plugin-endpoint:<release>'
```

`<release>` is one of the [tags of this repository](https://github.com/opencharly/plugin-endpoint/tags). Without the
declaration, `charly box validate` answers that no plugin serves the type.

The node that serves says where, and the one that calls names it:

```yaml
docs-server:
  description: Serves the documentation to agents.
  provide:
    endpoint:
      docs: {port: 8811, protocol: mcp, path: /mcp}

assistant:
  description: Answers questions from the documentation.
  need:
    endpoint:
      docs: {protocol: mcp}
```

- `port` is where the software listens. `transport` is `tcp` unless you write `udp`.
- `protocol` is `http`, `mcp` or `grpc`. A server that speaks something else, such as a database, leaves it
  out. Another node then cannot ask for that endpoint, because an entry of `need:` or `use:` always names a protocol.
- `path` and `host` tell apart several endpoints on one port.
- Under `need:`, the deployment ends with an error when no node provides an endpoint of that name. Under `use:`, it
  starts without it.
- The endpoint must speak the protocol that `need:` or `use:` asks for. Otherwise the deployment ends with an error
  that names both protocols.
- Providing an endpoint does not open it to the network. A deployment does that with `publish:`.

`charly box validate`, run in the repository's root, checks how the entries are written.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-endpoint/plugin-endpoint/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
