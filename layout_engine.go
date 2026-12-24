package tpaac

import (
	"fmt"
	"math"

	csslayout "github.com/SCKelemen/layout"
)

type layoutEngineFrame struct {
	X float64
	Y float64
	W float64
	H float64
}

func nativeLayoutRow(args []any) (any, error) {
	frame, weights, gap, err := parseFlexArgs(args)
	if err != nil {
		return nil, err
	}
	return calculateFlexFrames(frame, weights, gap, csslayout.FlexDirectionRow)
}

func nativeLayoutColumn(args []any) (any, error) {
	frame, weights, gap, err := parseFlexArgs(args)
	if err != nil {
		return nil, err
	}
	return calculateFlexFrames(frame, weights, gap, csslayout.FlexDirectionColumn)
}

func nativeLayoutGrid(args []any) (any, error) {
	if len(args) != 5 {
		return nil, fmt.Errorf("layout.grid expects frame, columns, rows, gapX, gapY")
	}
	frame, err := parseLayoutFrame(args[0])
	if err != nil {
		return nil, err
	}
	columns, err := positiveInt(args[1], "columns")
	if err != nil {
		return nil, err
	}
	rows, err := positiveInt(args[2], "rows")
	if err != nil {
		return nil, err
	}
	gapX, err := number(args[3], "gapX")
	if err != nil {
		return nil, err
	}
	gapY, err := number(args[4], "gapY")
	if err != nil {
		return nil, err
	}

	root := &csslayout.Node{Style: csslayout.Style{
		Display:             csslayout.DisplayGrid,
		Width:               csslayout.Px(frame.W),
		Height:              csslayout.Px(frame.H),
		GridTemplateColumns: repeatedFixedTracks(columns, (frame.W-gapX*float64(columns-1))/float64(columns)),
		GridTemplateRows:    repeatedFixedTracks(rows, (frame.H-gapY*float64(rows-1))/float64(rows)),
		GridColumnGap:       csslayout.Px(gapX),
		GridRowGap:          csslayout.Px(gapY),
	}}
	for range columns * rows {
		root.Children = append(root.Children, &csslayout.Node{})
	}
	csslayout.LayoutSimple(root, csslayout.Tight(frame.W, frame.H))
	return framesForChildren(frame, root.Children), nil
}

func nativeLayoutText(args []any) (any, error) {
	if len(args) != 3 {
		return nil, fmt.Errorf("layout.text expects frame, content and options")
	}
	frame, err := parseLayoutFrame(args[0])
	if err != nil {
		return nil, err
	}
	content, ok := args[1].(string)
	if !ok {
		return nil, fmt.Errorf("layout.text content must be a string")
	}
	opts, err := object(args[2], "options")
	if err != nil {
		return nil, err
	}
	fontSize, err := objectNumber(opts, "fontSize", 14)
	if err != nil {
		return nil, err
	}
	lineHeight, err := objectNumber(opts, "lineHeight", 1.25)
	if err != nil {
		return nil, err
	}
	wrap, err := objectBool(opts, "wrap", true)
	if err != nil {
		return nil, err
	}
	clip, err := objectBool(opts, "clip", true)
	if err != nil {
		return nil, err
	}
	overflow, err := objectString(opts, "overflow", "warn")
	if err != nil {
		return nil, err
	}
	maxLines, err := objectOptionalInt(opts, "maxLines")
	if err != nil {
		return nil, err
	}

	whiteSpace := csslayout.WhiteSpacePreLine
	if !wrap {
		whiteSpace = csslayout.WhiteSpaceNowrap
	}
	text := csslayout.Text(content, csslayout.Style{
		Width: csslayout.Px(frame.W),
		TextStyle: &csslayout.TextStyle{
			FontSize:   fontSize,
			LineHeight: lineHeight,
			WhiteSpace: whiteSpace,
		},
	})
	size := csslayout.LayoutSimple(text, csslayout.Loose(frame.W, math.MaxFloat64))
	lineCount := 0
	maxLineWidth := 0.0
	if text.TextLayout != nil {
		lineCount = len(text.TextLayout.Lines)
		for _, line := range text.TextLayout.Lines {
			maxLineWidth = math.Max(maxLineWidth, line.Width)
		}
	}
	if lineCount == 0 && content != "" {
		lineCount = 1
	}
	tooManyLines := maxLines != nil && lineCount > *maxLines
	tooWide := !wrap && maxLineWidth > frame.W
	fits := !tooManyLines && !tooWide && size.Height <= frame.H
	result := frame
	if overflow == "expand" {
		result.H = math.Max(result.H, size.Height)
	}

	return map[string]any{
		"frame": layoutFrameObject(result),
		"textOpts": map[string]any{
			"textSize": fmtNumber(fontSize),
			"textWrap": boolTouchOSC(wrap),
			"textClip": boolTouchOSC(clip),
		},
		"report": map[string]any{
			"lineCount":      lineCount,
			"requiredHeight": size.Height,
			"fits":           fits,
			"overflow":       overflow,
		},
	}, nil
}

func parseFlexArgs(args []any) (layoutEngineFrame, []float64, float64, error) {
	if len(args) != 3 {
		return layoutEngineFrame{}, nil, 0, fmt.Errorf("layout row/column expects frame, weights and gap")
	}
	frame, err := parseLayoutFrame(args[0])
	if err != nil {
		return layoutEngineFrame{}, nil, 0, err
	}
	values, ok := args[1].([]any)
	if !ok {
		return layoutEngineFrame{}, nil, 0, fmt.Errorf("layout weights must be an array")
	}
	weights := make([]float64, len(values))
	for index, value := range values {
		weight, err := number(value, fmt.Sprintf("weights[%d]", index))
		if err != nil {
			return layoutEngineFrame{}, nil, 0, err
		}
		if weight < 0 {
			return layoutEngineFrame{}, nil, 0, fmt.Errorf("layout weights must not be negative")
		}
		weights[index] = weight
	}
	gap, err := number(args[2], "gap")
	if err != nil {
		return layoutEngineFrame{}, nil, 0, err
	}
	return frame, weights, gap, nil
}

func calculateFlexFrames(frame layoutEngineFrame, weights []float64, gap float64, direction csslayout.FlexDirection) (any, error) {
	if len(weights) == 0 {
		return []any{}, nil
	}
	total := 0.0
	for _, weight := range weights {
		total += weight
	}
	if total <= 0 {
		return nil, fmt.Errorf("layout row/column requires weights whose sum is positive")
	}
	root := &csslayout.Node{Style: csslayout.Style{
		Display:       csslayout.DisplayFlex,
		FlexDirection: direction,
		Width:         csslayout.Px(frame.W),
		Height:        csslayout.Px(frame.H),
		FlexGap:       csslayout.Px(gap),
	}}
	available := frame.W - gap*float64(len(weights)-1)
	if direction == csslayout.FlexDirectionColumn {
		available = frame.H - gap*float64(len(weights)-1)
	}
	if available < 0 {
		return nil, fmt.Errorf("layout row/column gaps exceed the available space")
	}
	for _, weight := range weights {
		basis := available * weight / total
		style := csslayout.Style{
			FlexGrow:   0,
			FlexShrink: 0,
			FlexBasis:  csslayout.Px(basis),
		}
		if direction == csslayout.FlexDirectionRow {
			style.Width = csslayout.Px(basis)
			style.Height = csslayout.Px(frame.H)
		} else {
			style.Width = csslayout.Px(frame.W)
			style.Height = csslayout.Px(basis)
		}
		root.Children = append(root.Children, &csslayout.Node{Style: csslayout.Style{
			FlexGrow:   style.FlexGrow,
			FlexShrink: style.FlexShrink,
			FlexBasis:  style.FlexBasis,
			Width:      style.Width,
			Height:     style.Height,
		}})
	}
	csslayout.LayoutSimple(root, csslayout.Tight(frame.W, frame.H))
	return framesForChildren(frame, root.Children), nil
}

func repeatedFixedTracks(count int, size float64) []csslayout.GridTrack {
	tracks := make([]csslayout.GridTrack, count)
	for index := range tracks {
		tracks[index] = csslayout.FixedTrack(csslayout.Px(size))
	}
	return tracks
}

func framesForChildren(parent layoutEngineFrame, children []*csslayout.Node) []any {
	frames := make([]any, len(children))
	for index, child := range children {
		frames[index] = layoutFrameObject(layoutEngineFrame{
			X: parent.X + child.Rect.X,
			Y: parent.Y + child.Rect.Y,
			W: child.Rect.Width,
			H: child.Rect.Height,
		})
	}
	return frames
}

func parseLayoutFrame(value any) (layoutEngineFrame, error) {
	obj, err := object(value, "frame")
	if err != nil {
		return layoutEngineFrame{}, err
	}
	x, err := objectNumber(obj, "x", 0)
	if err != nil {
		return layoutEngineFrame{}, err
	}
	y, err := objectNumber(obj, "y", 0)
	if err != nil {
		return layoutEngineFrame{}, err
	}
	w, err := objectNumber(obj, "w", 0)
	if err != nil {
		return layoutEngineFrame{}, err
	}
	h, err := objectNumber(obj, "h", 0)
	if err != nil {
		return layoutEngineFrame{}, err
	}
	return layoutEngineFrame{X: x, Y: y, W: w, H: h}, nil
}

func layoutFrameObject(frame layoutEngineFrame) map[string]any {
	return map[string]any{
		"x": snapLayoutNumber(frame.X),
		"y": snapLayoutNumber(frame.Y),
		"w": snapLayoutNumber(frame.W),
		"h": snapLayoutNumber(frame.H),
	}
}

// snapLayoutNumber keeps generated TouchOSC frames readable and stable when an
// engine calculation lands within floating-point noise of a whole pixel.
func snapLayoutNumber(value float64) float64 {
	rounded := math.Round(value)
	if math.Abs(value-rounded) < 1e-9 {
		return rounded
	}
	return value
}

func object(value any, label string) (map[string]any, error) {
	obj, ok := value.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("layout %s must be an object", label)
	}
	return obj, nil
}

func objectNumber(obj map[string]any, key string, fallback float64) (float64, error) {
	value, ok := obj[key]
	if !ok || value == nil {
		return fallback, nil
	}
	return number(value, key)
}

func objectBool(obj map[string]any, key string, fallback bool) (bool, error) {
	value, ok := obj[key]
	if !ok || value == nil {
		return fallback, nil
	}
	got, ok := value.(bool)
	if !ok {
		return false, fmt.Errorf("layout %s must be a boolean", key)
	}
	return got, nil
}

func objectString(obj map[string]any, key, fallback string) (string, error) {
	value, ok := obj[key]
	if !ok || value == nil {
		return fallback, nil
	}
	got, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("layout %s must be a string", key)
	}
	return got, nil
}

func objectOptionalInt(obj map[string]any, key string) (*int, error) {
	value, ok := obj[key]
	if !ok || value == nil {
		return nil, nil
	}
	got, err := positiveInt(value, key)
	if err != nil {
		return nil, err
	}
	return &got, nil
}

func number(value any, label string) (float64, error) {
	got, ok := value.(float64)
	if !ok {
		return 0, fmt.Errorf("layout %s must be a number", label)
	}
	if math.IsNaN(got) || math.IsInf(got, 0) {
		return 0, fmt.Errorf("layout %s must be finite", label)
	}
	return got, nil
}

func positiveInt(value any, label string) (int, error) {
	got, err := number(value, label)
	if err != nil {
		return 0, err
	}
	if got <= 0 || math.Trunc(got) != got {
		return 0, fmt.Errorf("layout %s must be a positive integer", label)
	}
	return int(got), nil
}

func fmtNumber(value float64) string {
	return fmt.Sprintf("%g", value)
}

func boolTouchOSC(value bool) string {
	if value {
		return "1"
	}
	return "0"
}
