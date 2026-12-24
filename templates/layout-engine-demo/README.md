# NOVA MIXER — Layout Engine Demo

An interactive TouchOSC surface that demonstrates the build-time `SCKelemen/layout` integration.

- Header transport: weighted flex row with labelled PLAY / LOOP / HOLD / STOP controls.
- 4 × 3 performance pads: CSS-grid placement.
- Scene column: a selected scene plus four labelled alternatives in a weighted vertical flex layout.
- Mixer: five flex strips, where MASTER is 1.45× a channel width.
- Copy panels: `l.text` plus `l.assertFits`.

```sh
go run ./cmd/tpaac validate ./templates/layout-engine-demo
go run ./cmd/tpaac build ./templates/layout-engine-demo
```

The generated layout is `templates/layout-engine-demo/project.tosc`. Buttons, pads and faders emit OSC under `/nova/...`; configure TouchOSC connection 1 to observe it.
