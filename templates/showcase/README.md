# TPAAC Showcase

This project exercises every node helper currently exposed by TPAAC: `BOX`, `GROUP`, `TEXT`, `LABEL`, `BUTTON`, `ENCODER`, `FADER`, `XY`, `RADIO`, `GRID`, and `PAGER`.

It also includes OSC, MIDI, and local messages, a control Lua script, a build-time Lua library import, and a named TouchOSC Shared Script.

Build it from the repository root:

```sh
go run ./cmd/tpaac validate ./templates/showcase
go run ./cmd/tpaac build ./templates/showcase
```

The generated artifact is `templates/showcase/project.tosc`. Open it in TouchOSC to verify the rendered controls, messages, and scripts.
