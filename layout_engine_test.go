package tpaac

import "testing"

func TestSCKelemenLayoutBridgeResolvesFlexGridAndText(t *testing.T) {
	frame := map[string]any{"x": float64(10), "y": float64(20), "w": float64(100), "h": float64(60)}

	row, err := nativeLayoutRow([]any{frame, []any{float64(1), float64(2), float64(1)}, float64(10)})
	if err != nil {
		t.Fatalf("nativeLayoutRow returned error: %v", err)
	}
	frames := row.([]any)
	if got := frames[0].(map[string]any); got["x"] != float64(10) || got["w"] != float64(20) {
		t.Fatalf("unexpected first flex frame: %#v", got)
	}
	if got := frames[1].(map[string]any); got["x"] != float64(40) || got["w"] != float64(40) {
		t.Fatalf("unexpected second flex frame: %#v", got)
	}

	grid, err := nativeLayoutGrid([]any{frame, float64(2), float64(2), float64(10), float64(20)})
	if err != nil {
		t.Fatalf("nativeLayoutGrid returned error: %v", err)
	}
	gridFrames := grid.([]any)
	if got := gridFrames[3].(map[string]any); got["x"] != float64(65) || got["y"] != float64(60) || got["w"] != float64(45) || got["h"] != float64(20) {
		t.Fatalf("unexpected grid frame: %#v", got)
	}

	text, err := nativeLayoutText([]any{
		map[string]any{"x": float64(0), "y": float64(0), "w": float64(70), "h": float64(20)},
		"A line that should wrap in the text layout engine.",
		map[string]any{"fontSize": float64(14), "lineHeight": float64(1.2), "wrap": true},
	})
	if err != nil {
		t.Fatalf("nativeLayoutText returned error: %v", err)
	}
	report := text.(map[string]any)["report"].(map[string]any)
	if report["lineCount"].(int) < 2 || report["fits"].(bool) {
		t.Fatalf("expected wrapped text not to fit one line-height frame: %#v", report)
	}
}
