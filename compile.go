package tpaac

import (
	"fmt"
	"math"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// compileProject evaluates a project, resolves its referenced Lua, validates
// the resulting TouchOSC document, and serializes it. Build and Validate both
// use this function so a successful validation is a reliable build preflight.
func compileProject(projectFile string) (compiledProject, error) {
	luaBundler := NewLuaBundler(filepath.Dir(projectFile))
	manifested, err := LoadProjectJsonnet(projectFile, luaBundler)
	if err != nil {
		return compiledProject{}, err
	}
	xml, err := compileTouchOSCManifest(manifested)
	if err != nil {
		return compiledProject{}, err
	}
	return compiledProject{xml: xml, bundle: luaBundler.Bundle()}, nil
}

type compiledProject struct {
	xml    string
	bundle LuaBundle
}

var (
	touchOSCNodeTypes = map[string]bool{
		"BOX": true, "GROUP": true, "TEXT": true, "LABEL": true,
		"BUTTON": true, "ENCODER": true, "FADER": true, "XY": true,
		"RADIAL": true, "RADAR": true, "RADIO": true, "GRID": true,
		"PAGER": true,
	}
	touchOSCPropertyTypes = map[string]bool{"b": true, "c": true, "f": true, "i": true, "r": true, "s": true}
	uuidRE                = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

type documentValidator struct {
	nodesByID   map[string]*validatedNode
	names       map[string]string
	localChecks []localMessageCheck
}

type validatedNode struct {
	path       string
	values     map[string]bool
	properties map[string]bool
}

type localMessageCheck struct {
	path    string
	message *jsonObject
	source  *validatedNode
}

func validateTouchOSCDocument(root *jsonValue) error {
	if root.Object == nil {
		return documentError("$", "document root must be an object")
	}
	lexml := objectEntry(root.Object, "lexml")
	if lexml == nil || lexml.Object == nil || lexml.Array != nil {
		return documentError("lexml", "must be an object")
	}
	version, ok := objectScalar(lexml.Object, "+@version")
	if !ok || (version != "5" && version != "6") {
		return documentError("lexml.@version", "must be TouchOSC layout version 5 or 6")
	}
	node := objectEntry(lexml.Object, "node")
	if node == nil || node.Object == nil || node.Array != nil {
		return documentError("lexml.node", "must contain exactly one root node object")
	}

	validator := documentValidator{nodesByID: map[string]*validatedNode{}, names: map[string]string{}}
	if err := validator.validateNode(node, "lexml.node", "$", version == "6"); err != nil {
		return err
	}
	assignStableNodeIDs(root)
	if err := validator.indexNodeIDs(node, "lexml.node"); err != nil {
		return err
	}
	for _, check := range validator.localChecks {
		if err := validator.validateLocalMessage(check); err != nil {
			return err
		}
	}
	return nil
}

func (v *documentValidator) validateNode(value *jsonValue, path, scope string, layoutV6 bool) error {
	if value.Object == nil || value.Array != nil {
		return documentError(path, "node must be an object")
	}
	typ, ok := objectScalar(value.Object, "+@type")
	if !ok || !touchOSCNodeTypes[typ] {
		return documentError(path+".@type", "unsupported node type %q", typ)
	}
	properties, err := validateNodeProperties(value.Object, path)
	if err != nil {
		return err
	}
	name := properties.name
	scopedName := scope + "\x00" + name
	if previous, exists := v.names[scopedName]; exists {
		return documentError(path, "duplicate node name %q; first used at %s", name, previous)
	}
	v.names[scopedName] = path
	node := &validatedNode{path: path, values: map[string]bool{}, properties: properties.keys}
	if err := validateNodeValues(value.Object, path, node.values); err != nil {
		return err
	}
	if err := v.validateIncludes(value.Object, path, layoutV6); err != nil {
		return err
	}
	if err := v.validateMessages(value.Object, path, node); err != nil {
		return err
	}
	children := objectEntry(value.Object, "children")
	if children == nil {
		return nil
	}
	if children.Object == nil || children.Array != nil {
		return documentError(path+".children", "must be an object")
	}
	childNodes := objectEntry(children.Object, "node")
	if childNodes == nil {
		return nil
	}
	return forEachObject(childNodes, path+".children.node", func(child *jsonValue, childPath string) error {
		return v.validateNode(child, childPath, path, layoutV6)
	})
}

type nodeProperties struct {
	name string
	keys map[string]bool
}

func validateNodeProperties(node *jsonObject, path string) (nodeProperties, error) {
	properties := objectEntry(node, "properties")
	if properties == nil || properties.Object == nil || properties.Array != nil {
		return nodeProperties{}, documentError(path+".properties", "must be an object")
	}
	entries := objectEntry(properties.Object, "property")
	if entries == nil {
		return nodeProperties{}, documentError(path+".properties.property", "is required")
	}
	result := nodeProperties{keys: map[string]bool{}}
	err := forEachObject(entries, path+".properties.property", func(property *jsonValue, propertyPath string) error {
		typ, ok := objectScalar(property.Object, "+@type")
		if !ok || !touchOSCPropertyTypes[typ] {
			return documentError(propertyPath+".@type", "unsupported property type %q", typ)
		}
		key, ok := objectScalar(property.Object, "key")
		if !ok || key == "" {
			return documentError(propertyPath+".key", "must be a non-empty scalar")
		}
		if result.keys[key] {
			return documentError(propertyPath+".key", "duplicate property %q", key)
		}
		if expected, known := touchOSCPropertyTypeForKey(key); known && typ != expected {
			return documentError(propertyPath+".@type", "property %q must use type %s", key, expected)
		}
		result.keys[key] = true
		propertyValue := objectEntry(property.Object, "value")
		if propertyValue == nil {
			return documentError(propertyPath+".value", "is required")
		}
		if err := validatePropertyValue(typ, propertyValue, propertyPath+".value"); err != nil {
			return err
		}
		if key == "name" {
			if typ != "s" {
				return documentError(propertyPath, "name must use property type s")
			}
			result.name, _ = scalarValue(*propertyValue)
			if strings.TrimSpace(result.name) == "" {
				return documentError(propertyPath+".value", "node name must not be empty")
			}
		}
		return nil
	})
	if err != nil {
		return nodeProperties{}, err
	}
	if result.name == "" {
		return nodeProperties{}, documentError(path+".properties", "must define a name property")
	}
	if !result.keys["frame"] {
		return nodeProperties{}, documentError(path+".properties", "must define a frame property")
	}
	return result, nil
}

func touchOSCPropertyTypeForKey(key string) (string, bool) {
	types := map[string]string{
		"background": "b", "color": "c", "cornerRadius": "f", "frame": "r",
		"grabFocus": "b", "interactive": "b", "locked": "b", "name": "s",
		"orientation": "i", "outline": "b", "outlineStyle": "i", "pointerPriority": "i",
		"script": "s", "shape": "i", "tabColorOff": "c", "tabColorOn": "c",
		"tabLabel": "s", "textColorOff": "c", "textColorOn": "c", "tag": "s", "visible": "b",
		"font": "i", "textAlignH": "i", "textAlignV": "i", "textClip": "b", "textColor": "c",
		"textSize": "i", "textWrap": "b", "textLength": "i", "buttonType": "i", "press": "b",
		"release": "b", "valuePosition": "b", "cursor": "b", "cursorDisplay": "i", "grid": "b",
		"gridColor": "c", "gridSteps": "i", "response": "i", "responseFactor": "i", "bar": "b",
		"barDisplay": "i", "centered": "b", "inverted": "b", "gridStepsX": "i", "gridStepsY": "i",
		"lines": "b", "linesDisplay": "i", "lockX": "b", "lockY": "b",
		"radioType": "i", "steps": "i", "exclusive": "b", "gridNaming": "i", "gridOrder": "i",
		"gridStart": "i", "gridType": "i", "tabLabels": "b", "tabbar": "b", "tabbarDoubleTap": "b",
		"tabbarSize": "i", "textSizeOff": "i", "textSizeOn": "i",
	}
	typ, ok := types[key]
	return typ, ok
}

func validatePropertyValue(typ string, value *jsonValue, path string) error {
	switch typ {
	case "b":
		text, ok := scalarValue(*value)
		if !ok || (text != "0" && text != "1" && text != "true" && text != "false") {
			return documentError(path, "boolean property must be 0 or 1")
		}
	case "i":
		if _, err := scalarInteger(*value); err != nil {
			return documentError(path, "integer property must be finite")
		}
	case "f":
		if _, err := scalarFloat(*value); err != nil {
			return documentError(path, "floating-point property must be finite")
		}
	case "s":
		if _, ok := scalarValue(*value); !ok {
			return documentError(path, "string property must be a scalar")
		}
	case "c":
		if value.Object == nil || value.Array != nil {
			return documentError(path, "color must be an object with r, g, b, and a")
		}
		for _, component := range []string{"r", "g", "b", "a"} {
			componentValue := objectEntry(value.Object, component)
			componentFloat, err := scalarFloatPtr(componentValue)
			if err != nil || componentFloat < 0 || componentFloat > 1 {
				return documentError(path+"."+component, "must be a finite number between 0 and 1")
			}
		}
	case "r":
		if value.Object == nil || value.Array != nil {
			return documentError(path, "frame must be an object with x, y, w, and h")
		}
		for _, component := range []string{"x", "y", "w", "h"} {
			componentValue := objectEntry(value.Object, component)
			componentFloat, err := scalarFloatPtr(componentValue)
			if err != nil {
				return documentError(path+"."+component, "must be a finite number")
			}
			if (component == "w" || component == "h") && componentFloat <= 0 {
				return documentError(path+"."+component, "must be greater than zero")
			}
		}
	}
	return nil
}

func validateNodeValues(node *jsonObject, path string, values map[string]bool) error {
	container := objectEntry(node, "values")
	if container == nil {
		return documentError(path+".values", "is required")
	}
	if container.Object == nil || container.Array != nil {
		return documentError(path+".values", "must be an object")
	}
	entries := objectEntry(container.Object, "value")
	if entries == nil {
		return documentError(path+".values.value", "is required")
	}
	return forEachObject(entries, path+".values.value", func(entry *jsonValue, entryPath string) error {
		key, ok := objectScalar(entry.Object, "key")
		if !ok || key == "" {
			return documentError(entryPath+".key", "must be a non-empty scalar")
		}
		if values[key] {
			return documentError(entryPath+".key", "duplicate value %q", key)
		}
		if defaultValue := objectEntry(entry.Object, "default"); defaultValue == nil {
			return documentError(entryPath+".default", "is required")
		} else if _, ok := scalarValue(*defaultValue); !ok {
			return documentError(entryPath+".default", "must be a scalar")
		}
		values[key] = true
		return nil
	})
}

func (v *documentValidator) validateIncludes(node *jsonObject, path string, layoutV6 bool) error {
	includes := objectEntry(node, "includes")
	if includes == nil {
		return nil
	}
	if !layoutV6 {
		return documentError(path+".includes", "requires TouchOSC layout version 6")
	}
	if includes.Object == nil || includes.Array != nil {
		return documentError(path+".includes", "must be an object")
	}
	entries := objectEntry(includes.Object, "include")
	if entries == nil {
		return documentError(path+".includes.include", "is required")
	}
	names := map[string]bool{}
	return forEachObject(entries, path+".includes.include", func(include *jsonValue, includePath string) error {
		name, nameOK := objectScalar(include.Object, "name")
		source, sourceOK := objectScalar(include.Object, "source")
		if !nameOK || strings.TrimSpace(name) == "" || !sourceOK || strings.TrimSpace(source) == "" {
			return documentError(includePath, "must contain non-empty scalar name and source fields")
		}
		if names[name] {
			return documentError(includePath+".name", "duplicate Shared Script name %q", name)
		}
		names[name] = true
		return nil
	})
}

func (v *documentValidator) validateMessages(node *jsonObject, path string, source *validatedNode) error {
	messages := objectEntry(node, "messages")
	if messages == nil {
		return nil
	}
	if messages.Object == nil || messages.Array != nil {
		return documentError(path+".messages", "must be an object")
	}
	if osc := objectEntry(messages.Object, "osc"); osc != nil {
		if err := forEachObject(osc, path+".messages.osc", func(message *jsonValue, messagePath string) error {
			return validateOSCMessage(message.Object, messagePath, source)
		}); err != nil {
			return err
		}
	}
	if midi := objectEntry(messages.Object, "midi"); midi != nil {
		if err := forEachObject(midi, path+".messages.midi", func(message *jsonValue, messagePath string) error {
			return validateMIDIMessage(message.Object, messagePath, source)
		}); err != nil {
			return err
		}
	}
	if local := objectEntry(messages.Object, "local"); local != nil {
		if err := forEachObject(local, path+".messages.local", func(message *jsonValue, messagePath string) error {
			v.localChecks = append(v.localChecks, localMessageCheck{path: messagePath, message: message.Object, source: source})
			return nil
		}); err != nil {
			return err
		}
	}
	return nil
}

func validateOSCMessage(message *jsonObject, path string, source *validatedNode) error {
	if message == nil {
		return documentError(path, "must be an object")
	}
	if err := validateMessageFlags(message, path); err != nil {
		return err
	}
	pathValue := objectEntry(message, "path")
	if pathValue == nil {
		return documentError(path+".path", "is required")
	}
	if err := validatePartials(pathValue, path+".path", source, true); err != nil {
		return err
	}
	if arguments := objectEntry(message, "arguments"); arguments != nil && !isNull(*arguments) {
		if err := validatePartials(arguments, path+".arguments", source, false); err != nil {
			return err
		}
	}
	return validateTriggers(message, path, source)
}

func validateMIDIMessage(message *jsonObject, path string, source *validatedNode) error {
	if message == nil {
		return documentError(path, "must be an object")
	}
	if err := validateMessageFlags(message, path); err != nil {
		return err
	}
	payload := objectEntry(message, "message")
	if payload == nil || payload.Object == nil || payload.Array != nil {
		return documentError(path+".message", "must be an object")
	}
	for _, key := range []string{"type", "channel", "data1", "data2"} {
		if _, ok := objectScalar(payload.Object, key); !ok {
			return documentError(path+".message."+key, "must be a scalar")
		}
	}
	values := objectEntry(message, "values")
	if values == nil || values.Object == nil || values.Array != nil {
		return documentError(path+".values", "must be an object")
	}
	entries := objectEntry(values.Object, "value")
	if entries == nil {
		return documentError(path+".values.value", "is required")
	}
	if err := forEachObject(entries, path+".values.value", func(value *jsonValue, valuePath string) error {
		typ, ok := objectScalar(value.Object, "type")
		if !ok || (typ != "CONSTANT" && typ != "VALUE" && typ != "INDEX") {
			return documentError(valuePath+".type", "must be CONSTANT, VALUE, or INDEX")
		}
		_, keyOK := objectScalar(value.Object, "key")
		if !keyOK {
			return documentError(valuePath+".key", "must be a scalar")
		}
		for _, scale := range []string{"scaleMin", "scaleMax"} {
			if _, err := scalarFloatPtr(objectEntry(value.Object, scale)); err != nil {
				return documentError(valuePath+"."+scale, "must be a finite number")
			}
		}
		return nil
	}); err != nil {
		return err
	}
	return validateTriggers(message, path, source)
}

func (v *documentValidator) validateLocalMessage(check localMessageCheck) error {
	message := check.message
	for _, key := range []string{"type", "conversion", "value", "scaleMin", "scaleMax", "dstType", "dstVar", "dstID"} {
		if _, ok := objectScalar(message, key); !ok {
			return documentError(check.path+"."+key, "must be a scalar")
		}
	}
	typ, _ := objectScalar(message, "type")
	conversion, _ := objectScalar(message, "conversion")
	if !validPartialType(typ) || !validConversion(conversion) {
		return documentError(check.path, "has unsupported type or conversion")
	}
	for _, scale := range []string{"scaleMin", "scaleMax"} {
		if _, err := scalarFloatPtr(objectEntry(message, scale)); err != nil {
			return documentError(check.path+"."+scale, "must be a finite number")
		}
	}
	destinationID, _ := objectScalar(message, "dstID")
	destination, exists := v.nodesByID[destinationID]
	if !exists {
		return documentError(check.path+".dstID", "does not reference a node in this document")
	}
	destinationType, _ := objectScalar(message, "dstType")
	destinationVariable, _ := objectScalar(message, "dstVar")
	switch destinationType {
	case "VALUE":
		if !destination.values[destinationVariable] {
			return documentError(check.path+".dstVar", "does not reference a value on %s", destination.path)
		}
	case "PROPERTY":
		if !destination.properties[destinationVariable] {
			return documentError(check.path+".dstVar", "does not reference a property on %s", destination.path)
		}
	default:
		return documentError(check.path+".dstType", "must be VALUE or PROPERTY")
	}
	return validateTriggers(message, check.path, check.source)
}

func validateMessageFlags(message *jsonObject, path string) error {
	for _, key := range []string{"enabled", "send", "receive", "feedback", "noDuplicates"} {
		value := objectEntry(message, key)
		if value == nil {
			continue
		}
		text, ok := scalarValue(*value)
		if !ok || (text != "0" && text != "1") {
			return documentError(path+"."+key, "must be 0 or 1")
		}
	}
	if connections := objectEntry(message, "connections"); connections != nil {
		text, ok := scalarValue(*connections)
		if !ok || text == "" || strings.Trim(text, "01") != "" {
			return documentError(path+".connections", "must be a non-empty bit string")
		}
	}
	return nil
}

func validatePartials(container *jsonValue, path string, source *validatedNode, requirePath bool) error {
	if container.Object == nil || container.Array != nil {
		return documentError(path, "must be an object")
	}
	entries := objectEntry(container.Object, "partial")
	if entries == nil {
		return documentError(path+".partial", "is required")
	}
	count := 0
	err := forEachObject(entries, path+".partial", func(partial *jsonValue, partialPath string) error {
		count++
		typ, typeOK := objectScalar(partial.Object, "type")
		conversion, conversionOK := objectScalar(partial.Object, "conversion")
		_, valueOK := objectScalar(partial.Object, "value")
		if !typeOK || !conversionOK || !valueOK || !validPartialType(typ) || !validConversion(conversion) {
			return documentError(partialPath, "must contain a supported type, conversion, and scalar value")
		}
		for _, scale := range []string{"scaleMin", "scaleMax"} {
			if _, err := scalarFloatPtr(objectEntry(partial.Object, scale)); err != nil {
				return documentError(partialPath+"."+scale, "must be a finite number")
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if count == 0 || (requirePath && count == 0) {
		return documentError(path+".partial", "must not be empty")
	}
	return nil
}

func validateTriggers(message *jsonObject, path string, source *validatedNode) error {
	container := objectEntry(message, "triggers")
	if container == nil || isNull(*container) {
		return nil
	}
	if container.Object == nil || container.Array != nil {
		return documentError(path+".triggers", "must be an object")
	}
	entries := objectEntry(container.Object, "trigger")
	if entries == nil {
		return documentError(path+".triggers.trigger", "is required")
	}
	return forEachObject(entries, path+".triggers.trigger", func(trigger *jsonValue, triggerPath string) error {
		variable, varOK := objectScalar(trigger.Object, "var")
		condition, conditionOK := objectScalar(trigger.Object, "condition")
		if !varOK || strings.TrimSpace(variable) == "" {
			return documentError(triggerPath+".var", "must be a non-empty scalar")
		}
		if !conditionOK || condition != "ANY" {
			return documentError(triggerPath+".condition", "must be ANY")
		}
		return nil
	})
}

func validPartialType(value string) bool {
	return value == "CONSTANT" || value == "PROPERTY" || value == "VALUE" || value == "INDEX"
}

func validConversion(value string) bool {
	return value == "STRING" || value == "INTEGER" || value == "FLOAT"
}

func (v *documentValidator) indexNodeIDs(value *jsonValue, path string) error {
	id, ok := objectScalar(value.Object, "+@ID")
	if !ok || !uuidRE.MatchString(id) {
		return documentError(path+".@ID", "must be a UUID")
	}
	if previous, exists := v.nodesByID[id]; exists {
		return documentError(path+".@ID", "duplicates node ID first used at %s", previous.path)
	}
	validated := &validatedNode{path: path, values: map[string]bool{}, properties: map[string]bool{}}
	if properties, err := validateNodeProperties(value.Object, path); err != nil {
		return err
	} else {
		validated.properties = properties.keys
	}
	if err := validateNodeValues(value.Object, path, validated.values); err != nil {
		return err
	}
	v.nodesByID[id] = validated
	children := objectEntry(value.Object, "children")
	if children == nil {
		return nil
	}
	entries := objectEntry(children.Object, "node")
	if entries == nil {
		return nil
	}
	return forEachObject(entries, path+".children.node", func(child *jsonValue, childPath string) error {
		return v.indexNodeIDs(child, childPath)
	})
}

func forEachObject(value *jsonValue, path string, visit func(*jsonValue, string) error) error {
	if value.Object != nil && value.Array == nil {
		return visit(value, path)
	}
	if value.Array == nil {
		return documentError(path, "must be an object or array of objects")
	}
	for index := range *value.Array {
		item := &(*value.Array)[index]
		if item.Object == nil || item.Array != nil {
			return documentError(fmt.Sprintf("%s[%d]", path, index), "must be an object")
		}
		if err := visit(item, fmt.Sprintf("%s[%d]", path, index)); err != nil {
			return err
		}
	}
	return nil
}

func objectScalar(object *jsonObject, key string) (string, bool) {
	value := objectEntry(object, key)
	if value == nil {
		return "", false
	}
	return scalarValue(*value)
}

func scalarValue(value jsonValue) (string, bool) {
	if value.Object != nil || value.Array != nil || value.Scalar == nil {
		return "", false
	}
	return scalarString(value.Scalar), true
}

func scalarFloat(value jsonValue) (float64, error) {
	text, ok := scalarValue(value)
	if !ok {
		return 0, fmt.Errorf("not a scalar")
	}
	parsed, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return 0, fmt.Errorf("not a finite number")
	}
	return parsed, nil
}

func scalarFloatPtr(value *jsonValue) (float64, error) {
	if value == nil {
		return 0, fmt.Errorf("missing value")
	}
	return scalarFloat(*value)
}

func scalarInteger(value jsonValue) (int64, error) {
	text, ok := scalarValue(value)
	if !ok {
		return 0, fmt.Errorf("not a scalar")
	}
	return strconv.ParseInt(text, 10, 64)
}

func isNull(value jsonValue) bool {
	return value.Object == nil && value.Array == nil && value.Scalar == nil
}

func documentError(path, format string, args ...any) error {
	return fmt.Errorf("invalid TouchOSC document at %s: %s", path, fmt.Sprintf(format, args...))
}
