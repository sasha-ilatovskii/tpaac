# TPAAC Basic Template

This is a generic TouchOSC project. It does not include oscgard, norns, monome, grid, or arc modules.

The controls in `project.jsonnet` use TouchOSC messages for direct OSC output:

- the XY pad sends `/pad` with `x` and `y`
- each fader sends `/<name>` with its `x` value
- each toggle sends `/<name>` with its `x` value

Use Lua only when messages are not enough, for example custom state, value transformations, dynamic behavior, or TouchOSC callbacks.

Build it with:

```sh
tpaac build project.jsonnet
```

The generated TouchOSC file is written to:

```txt
project.tosc
```
