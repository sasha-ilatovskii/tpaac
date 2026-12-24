package tpaac

import (
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type SummaryOptions struct {
	MaxNodes int
}

type touchOSCDocument struct {
	Root touchOSCNode `xml:"node"`
}

type touchOSCIncludes struct {
	Scripts []touchOSCSharedScript `xml:"include"`
}

type touchOSCSharedScript struct {
	Name   string `xml:"name"`
	Source string `xml:"source"`
}

type touchOSCNode struct {
	ID         string             `xml:"ID,attr"`
	Type       string             `xml:"type,attr"`
	Includes   touchOSCIncludes   `xml:"includes"`
	Properties touchOSCProperties `xml:"properties"`
	Values     touchOSCValues     `xml:"values"`
	Messages   touchOSCMessages   `xml:"messages"`
	Children   touchOSCChildren   `xml:"children"`
}

type touchOSCProperties struct {
	Properties []touchOSCProperty `xml:"property"`
}

type touchOSCProperty struct {
	Type  string              `xml:"type,attr"`
	Key   string              `xml:"key"`
	Value touchOSCPropertyVal `xml:"value"`
}

type touchOSCPropertyVal struct {
	Text string `xml:",chardata"`
	R    string `xml:"r"`
	G    string `xml:"g"`
	B    string `xml:"b"`
	A    string `xml:"a"`
	X    string `xml:"x"`
	Y    string `xml:"y"`
	W    string `xml:"w"`
	H    string `xml:"h"`
}

type touchOSCValues struct {
	Values []touchOSCValue `xml:"value"`
}

type touchOSCValue struct {
	Key     string `xml:"key"`
	Default string `xml:"default"`
}

type touchOSCChildren struct {
	Nodes []touchOSCNode `xml:"node"`
}

type touchOSCMessages struct {
	OSC   []touchOSCOSCMessage   `xml:"osc"`
	MIDI  []touchOSCMIDIMessage  `xml:"midi"`
	Local []touchOSCLocalMessage `xml:"local"`
}

type touchOSCOSCMessage struct {
	Path     touchOSCPartialList `xml:"path"`
	Args     touchOSCPartialList `xml:"arguments"`
	Triggers touchOSCTriggers    `xml:"triggers"`
	Send     string              `xml:"send"`
	Receive  string              `xml:"receive"`
	Feedback string              `xml:"feedback"`
	NoDups   string              `xml:"noDuplicates"`
	Enabled  string              `xml:"enabled"`
	Conn     string              `xml:"connections"`
}

type touchOSCMIDIMessage struct {
	Message  touchOSCMIDIMessageData `xml:"message"`
	Values   touchOSCMIDIValues      `xml:"values"`
	Triggers touchOSCTriggers        `xml:"triggers"`
	Send     string                  `xml:"send"`
	Receive  string                  `xml:"receive"`
	Feedback string                  `xml:"feedback"`
	NoDups   string                  `xml:"noDuplicates"`
	Enabled  string                  `xml:"enabled"`
	Conn     string                  `xml:"connections"`
}

type touchOSCMIDIMessageData struct {
	Type    string `xml:"type"`
	Channel string `xml:"channel"`
	Data1   string `xml:"data1"`
	Data2   string `xml:"data2"`
}

type touchOSCMIDIValues struct {
	Values []touchOSCMIDIValue `xml:"value"`
}

type touchOSCMIDIValue struct {
	Type     string `xml:"type"`
	Key      string `xml:"key"`
	ScaleMin string `xml:"scaleMin"`
	ScaleMax string `xml:"scaleMax"`
}

type touchOSCLocalMessage struct {
	Type       string           `xml:"type"`
	Conversion string           `xml:"conversion"`
	Value      string           `xml:"value"`
	ScaleMin   string           `xml:"scaleMin"`
	ScaleMax   string           `xml:"scaleMax"`
	DstType    string           `xml:"dstType"`
	DstVar     string           `xml:"dstVar"`
	DstID      string           `xml:"dstID"`
	Triggers   touchOSCTriggers `xml:"triggers"`
	Enabled    string           `xml:"enabled"`
}

type touchOSCPartialList struct {
	Partials []touchOSCPartial `xml:"partial"`
}

type touchOSCPartial struct {
	Type       string `xml:"type"`
	Conversion string `xml:"conversion"`
	Value      string `xml:"value"`
	ScaleMin   string `xml:"scaleMin"`
	ScaleMax   string `xml:"scaleMax"`
}

type touchOSCTriggers struct {
	Triggers []touchOSCTrigger `xml:"trigger"`
}

type touchOSCTrigger struct {
	Var       string `xml:"var"`
	Condition string `xml:"condition"`
}

type touchOSCStats struct {
	Nodes         int
	Types         map[string]int
	OSCMessages   int
	MIDIMessages  int
	LocalMessages int
	Scripts       int
	SharedScripts int
}

type touchOSCFrame struct {
	X  int
	Y  int
	W  int
	H  int
	OK bool
}

func SummarizeTouchOSCXML(reader io.Reader, options SummaryOptions) (string, error) {
	var doc touchOSCDocument
	decoder := xml.NewDecoder(reader)
	if err := decoder.Decode(&doc); err != nil {
		return "", err
	}
	if doc.Root.Type == "" && doc.Root.name() == "" {
		return "", fmt.Errorf("TouchOSC XML did not contain a root node")
	}
	if options.MaxNodes <= 0 {
		options.MaxNodes = 200
	}

	stats := collectTouchOSCStats(&doc.Root)
	stats.SharedScripts = len(doc.Root.Includes.Scripts)
	var out strings.Builder
	out.WriteString("# TouchOSC XML Summary\n\n")
	writeStats(&out, stats)
	writeTree(&out, &doc.Root, options.MaxNodes)
	writeRepeatedPatterns(&out, &doc.Root)
	writeMessageDetails(&out, &doc.Root)
	writeScripts(&out, &doc.Root)
	writeSharedScripts(&out, doc.Root.Includes.Scripts)
	writeUnusualProperties(&out, &doc.Root)
	return out.String(), nil
}

func collectTouchOSCStats(root *touchOSCNode) touchOSCStats {
	stats := touchOSCStats{Types: map[string]int{}}
	walkTouchOSCNodes(root, func(node *touchOSCNode) {
		stats.Nodes++
		stats.Types[node.Type]++
		stats.OSCMessages += len(node.Messages.OSC)
		stats.MIDIMessages += len(node.Messages.MIDI)
		stats.LocalMessages += len(node.Messages.Local)
		if node.prop("script") != "" {
			stats.Scripts++
		}
	})
	return stats
}

func writeStats(out *strings.Builder, stats touchOSCStats) {
	out.WriteString("## Stats\n\n")
	fmt.Fprintf(out, "- Nodes: %d\n", stats.Nodes)
	out.WriteString("- Node types: ")
	var types []string
	for typ := range stats.Types {
		types = append(types, typ)
	}
	sort.Strings(types)
	for i, typ := range types {
		if i > 0 {
			out.WriteString(", ")
		}
		fmt.Fprintf(out, "%s=%d", typ, stats.Types[typ])
	}
	out.WriteString("\n")
	fmt.Fprintf(out, "- Messages: osc=%d, midi=%d, local=%d\n", stats.OSCMessages, stats.MIDIMessages, stats.LocalMessages)
	fmt.Fprintf(out, "- Scripts: %d\n", stats.Scripts)
	fmt.Fprintf(out, "- Shared scripts: %d\n\n", stats.SharedScripts)
}

func writeTree(out *strings.Builder, root *touchOSCNode, maxNodes int) {
	out.WriteString("## Compact Tree\n\n")
	count := 0
	truncated := false
	var writeNode func(*touchOSCNode, int)
	writeNode = func(node *touchOSCNode, depth int) {
		if count >= maxNodes {
			truncated = true
			return
		}
		count++
		out.WriteString(strings.Repeat("  ", depth))
		fmt.Fprintf(out, "- %s %s %s", node.Type, node.name(), node.frameString())
		extra := node.treeExtras()
		if extra != "" {
			fmt.Fprintf(out, " %s", extra)
		}
		out.WriteString("\n")
		for i := range node.Children.Nodes {
			writeNode(&node.Children.Nodes[i], depth+1)
		}
	}
	writeNode(root, 0)
	if truncated {
		fmt.Fprintf(out, "- ... truncated at %d nodes\n", maxNodes)
	}
	out.WriteString("\n")
}

func writeRepeatedPatterns(out *strings.Builder, root *touchOSCNode) {
	var patterns []string
	walkTouchOSCNodes(root, func(node *touchOSCNode) {
		patterns = append(patterns, siblingPatterns(node.Children.Nodes)...)
	})
	out.WriteString("## Repeated Layout Patterns\n\n")
	if len(patterns) == 0 {
		out.WriteString("- None detected\n\n")
		return
	}
	for _, pattern := range patterns {
		fmt.Fprintf(out, "- %s\n", pattern)
	}
	out.WriteString("\n")
}

func siblingPatterns(nodes []touchOSCNode) []string {
	type groupKey struct {
		Type   string
		Prefix string
		W      int
		H      int
	}
	type namedNode struct {
		Node   *touchOSCNode
		Number int
	}
	groups := map[groupKey][]namedNode{}
	for i := range nodes {
		node := &nodes[i]
		prefix, num, ok := splitNumberedName(node.name())
		frame := node.frame()
		if !ok || !frame.OK {
			continue
		}
		key := groupKey{Type: node.Type, Prefix: prefix, W: frame.W, H: frame.H}
		groups[key] = append(groups[key], namedNode{Node: node, Number: num})
	}

	var out []string
	for key, group := range groups {
		if len(group) < 3 {
			continue
		}
		sort.Slice(group, func(i, j int) bool { return group[i].Number < group[j].Number })
		if group[len(group)-1].Number-group[0].Number != len(group)-1 {
			continue
		}
		frames := make([]touchOSCFrame, 0, len(group))
		midiData1 := make([]int, 0, len(group))
		midiType := ""
		for _, item := range group {
			frames = append(frames, item.Node.frame())
			if len(item.Node.Messages.MIDI) == 1 {
				msg := item.Node.Messages.MIDI[0].Message
				if midiType == "" {
					midiType = msg.Type
				}
				if midiType == msg.Type {
					if value, err := strconv.Atoi(strings.TrimSpace(msg.Data1)); err == nil {
						midiData1 = append(midiData1, value)
					}
				}
			}
		}

		dim := gridDimensions(frames)
		line := fmt.Sprintf("%s %s%d..%s%d: %s, %s", key.Type, key.Prefix, group[0].Number, key.Prefix, group[len(group)-1].Number, dim, framePattern(frames))
		if len(midiData1) == len(group) {
			sort.Ints(midiData1)
			line += fmt.Sprintf(", %s data1=%s", midiType, intRange(midiData1))
		}
		out = append(out, line)
	}
	sort.Strings(out)
	return out
}

type messageOccurrence struct {
	Order        int
	ParentPath   string
	NodePath     string
	NodeType     string
	NodeName     string
	NamePrefix   string
	NameNumber   int
	NumberedName bool
	Kind         string
	Template     string
	Line         string
	Variants     map[string]string
}

type messageGroup struct {
	Key         string
	FirstOrder  int
	Occurrences []messageOccurrence
}

func writeMessageDetails(out *strings.Builder, root *touchOSCNode) {
	idPaths := map[string]string{}
	buildNodeIDPaths(root, "", idPaths)
	var occurrences []messageOccurrence
	var order int
	collectMessageOccurrences(root, "", "", idPaths, &occurrences, &order)

	out.WriteString("## Message Details\n\n")
	if len(occurrences) == 0 {
		out.WriteString("- No messages\n\n")
		return
	}

	groups := groupMessageOccurrences(occurrences)
	for _, group := range groups {
		fmt.Fprintf(out, "- %s:\n", messageOwnerLabel(group.Occurrences))
		for _, line := range messageGroupLines(group) {
			fmt.Fprintf(out, "  %s\n", line)
		}
	}
	out.WriteString("\n")
}

func collectMessageOccurrences(node *touchOSCNode, parentPath, currentPath string, idPaths map[string]string, occurrences *[]messageOccurrence, order *int) {
	name := node.name()
	if currentPath == "" {
		currentPath = name
	}

	prefix, number, numbered := splitNumberedName(name)
	base := messageOccurrence{
		ParentPath:   parentPath,
		NodePath:     currentPath,
		NodeType:     node.Type,
		NodeName:     name,
		NamePrefix:   prefix,
		NameNumber:   number,
		NumberedName: numbered,
	}

	for _, msg := range node.Messages.MIDI {
		occ := base
		occ.Order = *order
		(*order)++
		occ.Kind = "MIDI"
		occ.Template, occ.Line, occ.Variants = midiMessageSummary(msg)
		*occurrences = append(*occurrences, occ)
	}
	for _, msg := range node.Messages.OSC {
		occ := base
		occ.Order = *order
		(*order)++
		occ.Kind = "OSC"
		occ.Template, occ.Line, occ.Variants = oscMessageSummary(msg)
		*occurrences = append(*occurrences, occ)
	}
	for _, msg := range node.Messages.Local {
		occ := base
		occ.Order = *order
		(*order)++
		occ.Kind = "LOCAL"
		occ.Template, occ.Line, occ.Variants = localMessageSummary(msg, idPaths)
		*occurrences = append(*occurrences, occ)
	}

	for i := range node.Children.Nodes {
		child := &node.Children.Nodes[i]
		collectMessageOccurrences(child, currentPath, currentPath+"/"+child.name(), idPaths, occurrences, order)
	}
}

func buildNodeIDPaths(node *touchOSCNode, currentPath string, idPaths map[string]string) {
	name := node.name()
	if currentPath == "" {
		currentPath = name
	}
	if node.ID != "" {
		idPaths[node.ID] = currentPath + "#" + shortID(node.ID)
	}
	for i := range node.Children.Nodes {
		child := &node.Children.Nodes[i]
		buildNodeIDPaths(child, currentPath+"/"+child.name(), idPaths)
	}
}

func groupMessageOccurrences(occurrences []messageOccurrence) []messageGroup {
	byKey := map[string][]messageOccurrence{}
	for _, occ := range occurrences {
		key := occ.ParentPath + "|" + occ.NodeType + "|" + occ.NamePrefix + "|" + occ.Kind + "|" + occ.Template
		byKey[key] = append(byKey[key], occ)
	}

	var groups []messageGroup
	for key, occs := range byKey {
		sort.Slice(occs, func(i, j int) bool { return occs[i].Order < occs[j].Order })
		if canGroupMessages(occs) {
			groups = append(groups, messageGroup{Key: key, FirstOrder: occs[0].Order, Occurrences: occs})
			continue
		}
		for _, occ := range occs {
			groups = append(groups, messageGroup{
				Key:         key,
				FirstOrder:  occ.Order,
				Occurrences: []messageOccurrence{occ},
			})
		}
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].FirstOrder < groups[j].FirstOrder })
	return groups
}

func canGroupMessages(occurrences []messageOccurrence) bool {
	if len(occurrences) < 3 {
		return false
	}
	for _, occ := range occurrences {
		if !occ.NumberedName {
			return false
		}
	}
	byNumber := append([]messageOccurrence(nil), occurrences...)
	sort.Slice(byNumber, func(i, j int) bool { return byNumber[i].NameNumber < byNumber[j].NameNumber })
	return byNumber[len(byNumber)-1].NameNumber-byNumber[0].NameNumber == len(byNumber)-1
}

func messageOwnerLabel(occurrences []messageOccurrence) string {
	first := occurrences[0]
	if len(occurrences) == 1 {
		return first.NodeType + " " + first.NodeName
	}
	byNumber := append([]messageOccurrence(nil), occurrences...)
	sort.Slice(byNumber, func(i, j int) bool { return byNumber[i].NameNumber < byNumber[j].NameNumber })
	firstNumbered := byNumber[0]
	lastNumbered := byNumber[len(byNumber)-1]
	return fmt.Sprintf("%s %s%d..%s%d", first.NodeType, first.NamePrefix, firstNumbered.NameNumber, first.NamePrefix, lastNumbered.NameNumber)
}

func messageGroupLines(group messageGroup) []string {
	first := group.Occurrences[0]
	line := first.Template
	for name, values := range collectVariantValues(group.Occurrences) {
		line = strings.ReplaceAll(line, "{"+name+"}", values)
	}
	if len(group.Occurrences) > 1 {
		line += fmt.Sprintf(" x%d", len(group.Occurrences))
	}
	return []string{line}
}

func collectVariantValues(occurrences []messageOccurrence) map[string]string {
	values := map[string][]int{}
	strValues := map[string][]string{}
	for _, occ := range occurrences {
		for name, value := range occ.Variants {
			if intValue, err := strconv.Atoi(strings.TrimSpace(value)); err == nil {
				values[name] = append(values[name], intValue)
			} else {
				strValues[name] = append(strValues[name], value)
			}
		}
	}
	out := map[string]string{}
	for name, nums := range values {
		sort.Ints(nums)
		out[name] = intRange(nums)
	}
	for name, vals := range strValues {
		out[name] = compactStringValues(vals)
	}
	return out
}

func midiMessageSummary(msg touchOSCMIDIMessage) (string, string, map[string]string) {
	variants := map[string]string{"data1": msg.Message.Data1}
	parts := []string{
		"MIDI",
		emptyDefault(msg.Message.Type, "?"),
		"ch=" + emptyDefault(msg.Message.Channel, "0"),
		"data1={data1}",
		"data2=" + emptyDefault(msg.Message.Data2, "0"),
	}
	parts = append(parts, commonMessageFlags(msg.Enabled, msg.Send, msg.Receive, msg.Feedback, msg.NoDups, msg.Conn)...)
	if trigger := triggerSummary(msg.Triggers); trigger != "" {
		parts = append(parts, "tr="+trigger)
	}
	if vals := midiValuesSummary(msg.Values); vals != "" {
		parts = append(parts, "vals=["+vals+"]")
	}
	template := strings.Join(parts, " ")
	line := strings.ReplaceAll(template, "{data1}", msg.Message.Data1)
	return template, line, variants
}

func oscMessageSummary(msg touchOSCOSCMessage) (string, string, map[string]string) {
	parts := []string{
		"OSC",
		"path=" + partialListDetailedString(msg.Path),
	}
	if args := partialListDetailedString(msg.Args); args != "" {
		parts = append(parts, "args=["+args+"]")
	}
	parts = append(parts, commonMessageFlags(msg.Enabled, msg.Send, msg.Receive, msg.Feedback, msg.NoDups, msg.Conn)...)
	if trigger := triggerSummary(msg.Triggers); trigger != "" {
		parts = append(parts, "tr="+trigger)
	}
	line := strings.Join(parts, " ")
	return line, line, map[string]string{}
}

func localMessageSummary(msg touchOSCLocalMessage, idPaths map[string]string) (string, string, map[string]string) {
	dst := msg.DstID
	if resolved := idPaths[msg.DstID]; resolved != "" {
		dst = resolved
	} else if dst != "" {
		dst = shortID(dst)
	}
	parts := []string{
		"LOCAL",
		emptyDefault(msg.Type, "?"),
		strings.ToLower(emptyDefault(msg.Conversion, "?")),
		"value=" + emptyDefault(msg.Value, "?"),
		"scale=" + emptyDefault(msg.ScaleMin, "0") + ".." + emptyDefault(msg.ScaleMax, "1"),
		"dst=" + emptyDefault(msg.DstType, "?") + "." + emptyDefault(msg.DstVar, "?") + " -> " + emptyDefault(dst, "?"),
	}
	if flags := commonMessageFlags(msg.Enabled, "", "", "", "", ""); len(flags) > 0 {
		parts = append(parts, flags...)
	}
	if trigger := triggerSummary(msg.Triggers); trigger != "" {
		parts = append(parts, "tr="+trigger)
	}
	line := strings.Join(parts, " ")
	return line, line, map[string]string{}
}

func commonMessageFlags(enabled, send, receive, feedback, noDuplicates, connections string) []string {
	var flags []string
	if enabled != "" && enabled != "1" {
		flags = append(flags, "enabled="+enabled)
	}
	if send == "1" {
		flags = append(flags, "send")
	} else if send != "" && send != "0" {
		flags = append(flags, "send="+send)
	}
	if receive == "1" {
		flags = append(flags, "recv")
	} else if receive != "" && receive != "0" {
		flags = append(flags, "recv="+receive)
	}
	if feedback != "" && feedback != "0" {
		flags = append(flags, "feedback="+feedback)
	}
	if noDuplicates != "" && noDuplicates != "0" {
		flags = append(flags, "noDup="+noDuplicates)
	}
	if connections != "" {
		flags = append(flags, "conn="+connections)
	}
	return flags
}

func triggerSummary(triggers touchOSCTriggers) string {
	if len(triggers.Triggers) == 0 {
		return ""
	}
	var parts []string
	for _, trigger := range triggers.Triggers {
		varName := emptyDefault(trigger.Var, "?")
		condition := strings.ToLower(emptyDefault(trigger.Condition, "any"))
		parts = append(parts, varName+":"+condition)
	}
	return strings.Join(parts, ",")
}

func midiValuesSummary(values touchOSCMIDIValues) string {
	var parts []string
	for _, value := range values.Values {
		kind := strings.ToLower(emptyDefault(value.Type, "?"))
		switch kind {
		case "constant":
			parts = append(parts, "const "+emptyDefault(value.ScaleMin, "0")+".."+emptyDefault(value.ScaleMax, "1"))
		case "value":
			parts = append(parts, "value "+emptyDefault(value.Key, "?")+" "+emptyDefault(value.ScaleMin, "0")+".."+emptyDefault(value.ScaleMax, "1"))
		case "index":
			parts = append(parts, "index "+emptyDefault(value.ScaleMin, "0")+".."+emptyDefault(value.ScaleMax, "1"))
		default:
			parts = append(parts, kind+" "+emptyDefault(value.Key, "?")+" "+emptyDefault(value.ScaleMin, "0")+".."+emptyDefault(value.ScaleMax, "1"))
		}
	}
	return strings.Join(parts, ", ")
}

func partialListDetailedString(list touchOSCPartialList) string {
	var parts []string
	for _, partial := range list.Partials {
		parts = append(parts, partialDetailedString(partial))
	}
	return strings.Join(parts, "")
}

func partialDetailedString(partial touchOSCPartial) string {
	typ := strings.ToUpper(emptyDefault(partial.Type, "?"))
	conv := strings.ToLower(emptyDefault(partial.Conversion, ""))
	value := emptyDefault(partial.Value, "")
	scale := ""
	if partial.ScaleMin != "" || partial.ScaleMax != "" {
		scale = " " + emptyDefault(partial.ScaleMin, "0") + ".." + emptyDefault(partial.ScaleMax, "1")
	}
	switch typ {
	case "CONSTANT":
		if conv == "" || conv == "string" || conv == "float" {
			return value
		}
		return "{const " + conv + " " + value + scale + "}"
	case "VALUE":
		return "{value " + value + optionalWord(conv) + scale + "}"
	case "PROPERTY":
		return "{" + propertyPathAlias(value) + "}"
	default:
		return "{" + strings.ToLower(typ) + optionalWord(value) + optionalWord(conv) + scale + "}"
	}
}

func propertyPathAlias(value string) string {
	switch value {
	case "name":
		return "name"
	case "parent.name":
		return "parent.name"
	case "parent.parent.name":
		return "parent.parent.name"
	default:
		return "prop:" + value
	}
}

func optionalWord(value string) string {
	if value == "" {
		return ""
	}
	return " " + value
}

func compactStringValues(values []string) string {
	seen := map[string]bool{}
	var unique []string
	for _, value := range values {
		if seen[value] {
			continue
		}
		seen[value] = true
		unique = append(unique, value)
	}
	sort.Strings(unique)
	if len(unique) > 5 {
		return fmt.Sprintf("%d values", len(unique))
	}
	return strings.Join(unique, ",")
}

func shortID(id string) string {
	id = strings.TrimSpace(id)
	if len(id) <= 8 {
		return id
	}
	return id[:8]
}

func writeScripts(out *strings.Builder, root *touchOSCNode) {
	out.WriteString("## Scripts\n\n")
	found := false
	walkTouchOSCNodes(root, func(node *touchOSCNode) {
		script := strings.TrimSpace(node.prop("script"))
		if script == "" {
			return
		}
		found = true
		first := firstInterestingScriptLine(script)
		fmt.Fprintf(out, "- %s %s: %d chars", node.Type, node.name(), len(script))
		if first != "" {
			fmt.Fprintf(out, ", hint `%s`", first)
		}
		out.WriteString("\n\n")
		out.WriteString("```lua\n")
		out.WriteString(script)
		if !strings.HasSuffix(script, "\n") {
			out.WriteString("\n")
		}
		out.WriteString("```\n")
	})
	if !found {
		out.WriteString("- None\n")
	}
	out.WriteString("\n")
}

func writeSharedScripts(out *strings.Builder, scripts []touchOSCSharedScript) {
	out.WriteString("## Shared Scripts\n\n")
	if len(scripts) == 0 {
		out.WriteString("- None\n\n")
		return
	}
	for _, script := range scripts {
		source := strings.TrimSpace(script.Source)
		first := firstInterestingScriptLine(source)
		fmt.Fprintf(out, "- %s: %d chars", script.Name, len(source))
		if first != "" {
			fmt.Fprintf(out, ", hint `%s`", first)
		}
		out.WriteString("\n\n```lua\n")
		out.WriteString(source)
		if !strings.HasSuffix(source, "\n") {
			out.WriteString("\n")
		}
		out.WriteString("```\n")
	}
	out.WriteString("\n")
}

func writeUnusualProperties(out *strings.Builder, root *touchOSCNode) {
	counts := map[string]map[string]int{}
	walkTouchOSCNodes(root, func(node *touchOSCNode) {
		if counts[node.Type] == nil {
			counts[node.Type] = map[string]int{}
		}
		for _, prop := range node.Properties.Properties {
			if prop.Key == "name" || prop.Key == "frame" || prop.Key == "script" {
				continue
			}
			counts[node.Type][prop.Key+"="+prop.Value.String()]++
		}
	})
	majority := map[string]map[string]string{}
	for typ, props := range counts {
		majority[typ] = map[string]string{}
		for keyValue, count := range props {
			key, value, _ := strings.Cut(keyValue, "=")
			current := majority[typ][key]
			if current == "" || count > props[key+"="+current] {
				majority[typ][key] = value
			}
		}
	}

	out.WriteString("## Unusual Properties\n\n")
	written := 0
	walkTouchOSCNodes(root, func(node *touchOSCNode) {
		if written >= 30 {
			return
		}
		var diffs []string
		for _, prop := range node.Properties.Properties {
			if skipPropertyInUnusual(prop.Key) {
				continue
			}
			value := prop.Value.String()
			if majority[node.Type][prop.Key] != "" && majority[node.Type][prop.Key] != value {
				diffs = append(diffs, prop.Key+"="+value)
			}
		}
		if len(diffs) == 0 {
			return
		}
		written++
		fmt.Fprintf(out, "- %s %s: %s\n", node.Type, node.name(), strings.Join(diffs, ", "))
	})
	if written == 0 {
		out.WriteString("- None beyond type-majority defaults\n")
	}
	out.WriteString("\n")
}

func walkTouchOSCNodes(node *touchOSCNode, visit func(*touchOSCNode)) {
	visit(node)
	for i := range node.Children.Nodes {
		walkTouchOSCNodes(&node.Children.Nodes[i], visit)
	}
}

func (node *touchOSCNode) name() string {
	name := node.prop("name")
	if name == "" {
		return "(unnamed)"
	}
	return name
}

func (node *touchOSCNode) prop(key string) string {
	for _, prop := range node.Properties.Properties {
		if prop.Key == key {
			return prop.Value.String()
		}
	}
	return ""
}

func (node *touchOSCNode) frame() touchOSCFrame {
	for _, prop := range node.Properties.Properties {
		if prop.Key == "frame" {
			return prop.Value.Frame()
		}
	}
	return touchOSCFrame{}
}

func (node *touchOSCNode) frameString() string {
	frame := node.frame()
	if !frame.OK {
		return "frame=?"
	}
	return fmt.Sprintf("frame=%d,%d,%d,%d", frame.X, frame.Y, frame.W, frame.H)
}

func (node *touchOSCNode) treeExtras() string {
	var parts []string
	if len(node.Messages.OSC)+len(node.Messages.MIDI)+len(node.Messages.Local) > 0 {
		parts = append(parts, fmt.Sprintf("[osc=%d midi=%d local=%d]", len(node.Messages.OSC), len(node.Messages.MIDI), len(node.Messages.Local)))
	}
	if script := node.prop("script"); script != "" {
		parts = append(parts, fmt.Sprintf("[script=%d chars]", len(script)))
	}
	if text := node.valueDefault("text"); text != "" {
		parts = append(parts, fmt.Sprintf("text=%q", text))
	}
	if node.Type == "GRID" {
		parts = append(parts, fmt.Sprintf("grid=%sx%s", node.prop("gridX"), node.prop("gridY")))
	}
	return strings.Join(parts, " ")
}

func (node *touchOSCNode) valueDefault(key string) string {
	for _, value := range node.Values.Values {
		if value.Key == key {
			return value.Default
		}
	}
	return ""
}

func (value touchOSCPropertyVal) String() string {
	if value.X != "" || value.Y != "" || value.W != "" || value.H != "" {
		return fmt.Sprintf("%s,%s,%s,%s", value.X, value.Y, value.W, value.H)
	}
	if value.R != "" || value.G != "" || value.B != "" || value.A != "" {
		return fmt.Sprintf("rgba(%s,%s,%s,%s)", value.R, value.G, value.B, value.A)
	}
	return strings.TrimSpace(value.Text)
}

func (value touchOSCPropertyVal) Frame() touchOSCFrame {
	x, xerr := strconv.Atoi(strings.TrimSpace(value.X))
	y, yerr := strconv.Atoi(strings.TrimSpace(value.Y))
	w, werr := strconv.Atoi(strings.TrimSpace(value.W))
	h, herr := strconv.Atoi(strings.TrimSpace(value.H))
	return touchOSCFrame{X: x, Y: y, W: w, H: h, OK: xerr == nil && yerr == nil && werr == nil && herr == nil}
}

var numberedNamePattern = regexp.MustCompile(`^(.*?)(\d+)$`)

func splitNumberedName(name string) (string, int, bool) {
	match := numberedNamePattern.FindStringSubmatch(name)
	if match == nil {
		return "", 0, false
	}
	value, err := strconv.Atoi(match[2])
	if err != nil {
		return "", 0, false
	}
	return match[1], value, true
}

func gridDimensions(frames []touchOSCFrame) string {
	xs := uniqueInts(func() []int {
		var values []int
		for _, frame := range frames {
			values = append(values, frame.X)
		}
		return values
	}())
	ys := uniqueInts(func() []int {
		var values []int
		for _, frame := range frames {
			values = append(values, frame.Y)
		}
		return values
	}())
	if len(xs) > 1 && len(ys) > 1 && len(xs)*len(ys) == len(frames) {
		return fmt.Sprintf("%dx%d grid", len(xs), len(ys))
	}
	if len(xs) == len(frames) {
		return fmt.Sprintf("%d horizontal controls", len(frames))
	}
	if len(ys) == len(frames) {
		return fmt.Sprintf("%d vertical controls", len(frames))
	}
	return fmt.Sprintf("%d controls", len(frames))
}

func framePattern(frames []touchOSCFrame) string {
	xs := uniqueInts(func() []int {
		var values []int
		for _, frame := range frames {
			values = append(values, frame.X)
		}
		return values
	}())
	ys := uniqueInts(func() []int {
		var values []int
		for _, frame := range frames {
			values = append(values, frame.Y)
		}
		return values
	}())
	parts := []string{fmt.Sprintf("size=%dx%d", frames[0].W, frames[0].H)}
	if len(xs) > 0 {
		parts = append(parts, "x="+intSequence(xs))
	}
	if len(ys) > 0 {
		parts = append(parts, "y="+intSequence(ys))
	}
	return strings.Join(parts, ", ")
}

func intRange(values []int) string {
	if len(values) == 0 {
		return "?"
	}
	if values[0] == math.MinInt {
		return "mixed"
	}
	if values[0] == values[len(values)-1] {
		return strconv.Itoa(values[0])
	}
	if values[len(values)-1]-values[0] == len(values)-1 {
		return fmt.Sprintf("%d..%d", values[0], values[len(values)-1])
	}
	return intSequence(values)
}

func intSequence(values []int) string {
	if len(values) == 0 {
		return "?"
	}
	if len(values) == 1 {
		return strconv.Itoa(values[0])
	}
	sort.Ints(values)
	if values[0] == values[len(values)-1] {
		return strconv.Itoa(values[0])
	}
	step := values[1] - values[0]
	linear := step != 0
	for i := 2; i < len(values); i++ {
		if values[i]-values[i-1] != step {
			linear = false
			break
		}
	}
	if linear {
		return fmt.Sprintf("%d..%d step %d", values[0], values[len(values)-1], step)
	}
	if len(values) > 8 {
		return fmt.Sprintf("%d values %d..%d", len(values), values[0], values[len(values)-1])
	}
	var parts []string
	for _, value := range values {
		parts = append(parts, strconv.Itoa(value))
	}
	return strings.Join(parts, ",")
}

func uniqueInts(values []int) []int {
	seen := map[int]bool{}
	var out []int
	for _, value := range values {
		if seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	sort.Ints(out)
	return out
}

func emptyDefault(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}

func firstInterestingScriptLine(script string) string {
	for _, line := range strings.Split(script, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "--") {
			continue
		}
		if len(line) > 80 {
			return line[:77] + "..."
		}
		return line
	}
	return ""
}

func skipPropertyInUnusual(key string) bool {
	switch key {
	case "name", "frame", "script", "locked", "pointerPriority", "visible":
		return true
	default:
		return false
	}
}
