# Simple Mk2 Template

This template is a maintainable Jsonnet remake of `Simple Mk2.xml`.

It keeps the original 320x480 TouchOSC shape:

- four pager pages
- faders, toggles, push buttons, XY pad, and multitoggle grid
- TouchOSC MIDI messages for direct output
- OSC mirror messages
- one Lua script for the custom multitoggle reset behavior

Build it with:

```sh
tpaac build project.jsonnet
```

The generated TouchOSC file is written to:

```txt
project.tosc
```
