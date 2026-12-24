// Deterministic, build-time layout helpers for TouchOSC's fixed canvas.
//
// All geometry arguments are numbers (not strings). The returned objects are
// ordinary frames and can be passed directly to t.*Node helpers.
{
  frame(x, y, w, h):: {
    x: x,
    y: y,
    w: w,
    h: h,
  },

  edges(top=0, right=0, bottom=0, left=0):: {
    top: top,
    right: right,
    bottom: bottom,
    left: left,
  },

  pad(value=0):: local l = self; l.edges(value, value, value, value),

  inset(frm, edge):: local l = self; l.frame(
    frm.x + edge.left,
    frm.y + edge.top,
    frm.w - edge.left - edge.right,
    frm.h - edge.top - edge.bottom,
  ),

  // Returns a fixed-height header and the remaining content area below it.
  takeTop(frm, height, gap=0):: local l = self; {
    top: l.frame(frm.x, frm.y, frm.w, height),
    rest: l.frame(frm.x, frm.y + height + gap, frm.w, frm.h - height - gap),
  },

  // Returns a fixed-width sidebar and the remaining content area beside it.
  takeLeft(frm, width, gap=0):: local l = self; {
    left: l.frame(frm.x, frm.y, width, frm.h),
    rest: l.frame(frm.x + width + gap, frm.y, frm.w - width - gap, frm.h),
  },

  // These calls are resolved by the Go SCKelemen/layout engine. Keeping the
  // small Jsonnet API lets projects describe geometry without a Go-shaped DSL.
  row(frm, weights, gap=0):: std.native('tpaacLayoutRow')(frm, weights, gap),

  column(frm, weights, gap=0):: std.native('tpaacLayoutColumn')(frm, weights, gap),

  // Row-major frames. Use at() to give a frame a readable name.
  grid(frm, columns, rows, gapX=0, gapY=gapX):: std.native('tpaacLayoutGrid')(frm, columns, rows, gapX, gapY),

  at(frames, columns, row, column):: frames[row * columns + column],

  text(frm, content, opts={}):: std.native('tpaacLayoutText')(frm, content, opts),

  // Turns an engine text-layout failure into a Jsonnet build error with the
  // most useful dimensions. This makes a copy change fail near its declaration.
  assertFits(block, name='text')::
    if block.report.fits then block
    else error 'layout text does not fit: ' + name +
      ' needs height ' + std.toString(block.report.requiredHeight) +
      ' in frame height ' + std.toString(block.frame.h),
}
