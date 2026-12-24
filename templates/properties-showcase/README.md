# TPAAC Properties Showcase

An interactive TouchOSC reference for the control properties and values in the [TouchOSC scripting reference](https://hexler.net/touchosc/manual/script-properties-and-values).

It has six tabs: Common, Text + Buttons, Faders + Encoder, XY + Radar, Radial + Radio, and Pages. The project also exercises TPAAC's `RADIAL`, `RADAR`, `textWrap`, pointer-priority, page-tab style, all shape, outline, orientation, button-type, and radio-type helpers.

The page geometry is expressed with `t.layout`: shared safe margins and header rows, flex-style rows, grids, and fixed sequential sections. Its explanatory text uses `l.assertFits(l.text(...))`, so a copy edit that would overflow fails during validation rather than silently clipping in TouchOSC.

Build from the repository root:

```sh
go run ./cmd/tpaac validate ./templates/properties-showcase
go run ./cmd/tpaac build ./templates/properties-showcase
```

The generated layout is `templates/properties-showcase/project.tosc`.
