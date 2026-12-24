package tpaac

import (
	"bytes"
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type jsonValue struct {
	Object *jsonObject
	Array  *[]jsonValue
	Scalar any
}

type jsonObject struct {
	Entries []jsonEntry
}

type jsonEntry struct {
	Key   string
	Value jsonValue
}

func ObjectJSONToXML(source string) (string, error) {
	decoder := json.NewDecoder(strings.NewReader(source))
	decoder.UseNumber()
	value, err := decodeJSONValue(decoder)
	if err != nil {
		return "", err
	}
	if value.Object == nil {
		return "", fmt.Errorf("XML root must be an object")
	}
	assignStableNodeIDs(&value)
	return renderXMLDocument(&value), nil
}

func compileTouchOSCManifest(source string) (string, error) {
	decoder := json.NewDecoder(strings.NewReader(source))
	decoder.UseNumber()
	value, err := decodeJSONValue(decoder)
	if err != nil {
		return "", err
	}
	if err := validateTouchOSCDocument(&value); err != nil {
		return "", err
	}
	return renderXMLDocument(&value), nil
}

func renderXMLDocument(value *jsonValue) string {
	var output strings.Builder
	for _, entry := range value.Object.Entries {
		if strings.HasPrefix(entry.Key, "+p_") {
			output.WriteString(renderProcessingInstruction(entry.Key[3:], entry.Value))
			continue
		}
		output.WriteString(renderNode(entry.Key, entry.Value))
	}
	return output.String()
}

func decodeJSONValue(decoder *json.Decoder) (jsonValue, error) {
	token, err := decoder.Token()
	if err != nil {
		return jsonValue{}, err
	}

	switch t := token.(type) {
	case json.Delim:
		switch t {
		case '{':
			obj := &jsonObject{}
			for decoder.More() {
				keyToken, err := decoder.Token()
				if err != nil {
					return jsonValue{}, err
				}
				key, ok := keyToken.(string)
				if !ok {
					return jsonValue{}, fmt.Errorf("expected object key")
				}
				child, err := decodeJSONValue(decoder)
				if err != nil {
					return jsonValue{}, err
				}
				obj.Entries = append(obj.Entries, jsonEntry{Key: key, Value: child})
			}
			if _, err := decoder.Token(); err != nil {
				return jsonValue{}, err
			}
			return jsonValue{Object: obj}, nil
		case '[':
			arr := []jsonValue{}
			for decoder.More() {
				child, err := decodeJSONValue(decoder)
				if err != nil {
					return jsonValue{}, err
				}
				arr = append(arr, child)
			}
			if _, err := decoder.Token(); err != nil {
				return jsonValue{}, err
			}
			return jsonValue{Array: &arr}, nil
		default:
			return jsonValue{}, fmt.Errorf("unexpected JSON delimiter %q", t)
		}
	default:
		return jsonValue{Scalar: t}, nil
	}
}

func renderNode(name string, value jsonValue) string {
	if value.Array != nil {
		var output strings.Builder
		for _, item := range *value.Array {
			output.WriteString(renderNode(name, item))
		}
		return output.String()
	}

	if value.Object == nil {
		return fmt.Sprintf("<%s>%s</%s>", name, escapeText(scalarString(value.Scalar)), name)
	}

	attrs := renderAttributes(value.Object)
	var body strings.Builder
	for _, entry := range orderedEntries(name, value.Object) {
		if strings.HasPrefix(entry.Key, "+@") || strings.HasPrefix(entry.Key, "+p_") {
			continue
		}
		body.WriteString(renderNode(entry.Key, entry.Value))
	}

	return fmt.Sprintf("<%s%s>%s</%s>", name, attrs, body.String(), name)
}

func assignStableNodeIDs(value *jsonValue) {
	assignStableNodeIDsForName("", value, "root")
}

func assignStableNodeIDsForName(name string, value *jsonValue, path string) {
	if value.Array != nil {
		for i := range *value.Array {
			assignStableNodeIDsForName(name, &(*value.Array)[i], fmt.Sprintf("%s[%d]", path, i))
		}
		return
	}
	if value.Object == nil {
		return
	}

	if name == "node" && !objectHasKey(value.Object, "+@ID") {
		value.Object.Entries = append([]jsonEntry{{
			Key:   "+@ID",
			Value: jsonValue{Scalar: stableNodeID(value.Object, path)},
		}}, value.Object.Entries...)
	}

	for i := range value.Object.Entries {
		entry := &value.Object.Entries[i]
		assignStableNodeIDsForName(entry.Key, &entry.Value, path+"/"+entry.Key)
	}
}

func stableNodeID(obj *jsonObject, path string) string {
	seed := path + "|" + attributeValue(obj, "+@type") + "|" + touchOSCNodeName(obj)
	sum := sha1.Sum([]byte(seed))
	sum[6] = (sum[6] & 0x0f) | 0x50
	sum[8] = (sum[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", sum[0:4], sum[4:6], sum[6:8], sum[8:10], sum[10:16])
}

func attributeValue(obj *jsonObject, key string) string {
	for _, entry := range obj.Entries {
		if entry.Key == key {
			return scalarString(entry.Value.Scalar)
		}
	}
	return ""
}

func touchOSCNodeName(obj *jsonObject) string {
	properties := objectEntry(obj, "properties")
	if properties == nil || properties.Object == nil {
		return ""
	}
	property := objectEntry(properties.Object, "property")
	if property == nil {
		return ""
	}
	return findNamePropertyValue(*property)
}

func findNamePropertyValue(value jsonValue) string {
	if value.Array != nil {
		for _, item := range *value.Array {
			if got := findNamePropertyValue(item); got != "" {
				return got
			}
		}
		return ""
	}
	if value.Object == nil {
		return ""
	}
	keyValue := objectEntry(value.Object, "key")
	if keyValue == nil || scalarString(keyValue.Scalar) != "name" {
		return ""
	}
	nodeName := objectEntry(value.Object, "value")
	if nodeName == nil {
		return ""
	}
	return scalarString(nodeName.Scalar)
}

func objectEntry(obj *jsonObject, key string) *jsonValue {
	for i := range obj.Entries {
		if obj.Entries[i].Key == key {
			return &obj.Entries[i].Value
		}
	}
	return nil
}

func objectHasKey(obj *jsonObject, key string) bool {
	for _, entry := range obj.Entries {
		if entry.Key == key {
			return true
		}
	}
	return false
}

func renderAttributes(obj *jsonObject) string {
	var attrs []string
	for _, entry := range obj.Entries {
		if strings.HasPrefix(entry.Key, "+@") {
			attrs = append(attrs, fmt.Sprintf(` %s="%s"`, entry.Key[2:], escapeAttribute(scalarString(entry.Value.Scalar))))
		}
	}
	return strings.Join(attrs, "")
}

func orderedEntries(name string, obj *jsonObject) []jsonEntry {
	entries := append([]jsonEntry(nil), obj.Entries...)
	order := preferredOrder(name, obj)
	if len(order) == 0 {
		return entries
	}

	sort.SliceStable(entries, func(i, j int) bool {
		ai, aok := order[entries[i].Key]
		bi, bok := order[entries[j].Key]
		if !aok && !bok {
			return false
		}
		if !aok {
			return false
		}
		if !bok {
			return true
		}
		return ai < bi
	})
	return entries
}

func preferredOrder(name string, obj *jsonObject) map[string]int {
	if hasKeys(obj, "r", "g", "b", "a") {
		return orderMap("r", "g", "b", "a")
	}
	if hasKeys(obj, "x", "y", "w", "h") {
		return orderMap("x", "y", "w", "h")
	}

	switch name {
	case "node":
		return orderMap("+@ID", "+@type", "includes", "properties", "values", "children", "messages")
	case "lexml":
		return orderMap("+@version", "node")
	case "includes":
		return orderMap("include")
	case "include":
		return orderMap("name", "source")
	case "properties":
		return orderMap("property")
	case "values":
		return orderMap("value")
	case "property":
		return orderMap("+@type", "key", "value")
	case "value":
		return orderMap("key", "locked", "lockedDefaultCurrent", "default", "defaultPull")
	case "partial":
		return orderMap("type", "conversion", "value", "scaleMin", "scaleMax")
	case "osc":
		return orderMap("enabled", "send", "receive", "feedback", "noDuplicates", "connections", "path", "arguments", "triggers")
	default:
		return nil
	}
}

func hasKeys(obj *jsonObject, keys ...string) bool {
	seen := map[string]bool{}
	for _, entry := range obj.Entries {
		seen[entry.Key] = true
	}
	for _, key := range keys {
		if !seen[key] {
			return false
		}
	}
	return true
}

func orderMap(keys ...string) map[string]int {
	order := make(map[string]int, len(keys))
	for i, key := range keys {
		order[key] = i
	}
	return order
}

func renderProcessingInstruction(name string, value jsonValue) string {
	if value.Object == nil {
		return fmt.Sprintf("<?%s?>", name)
	}

	entries := append([]jsonEntry(nil), value.Object.Entries...)
	if name == "xml" {
		sort.SliceStable(entries, func(i, j int) bool {
			order := map[string]int{"version": 0, "encoding": 1}
			ai, aok := order[entries[i].Key]
			bi, bok := order[entries[j].Key]
			if !aok && !bok {
				return false
			}
			if !aok {
				return false
			}
			if !bok {
				return true
			}
			return ai < bi
		})
	}

	var attrs strings.Builder
	for _, entry := range entries {
		attrs.WriteString(fmt.Sprintf(` %s="%s"`, entry.Key, escapeAttribute(scalarString(entry.Value.Scalar))))
	}
	return fmt.Sprintf("<?%s%s?>", name, attrs.String())
}

func escapeText(value string) string {
	var output bytes.Buffer
	for _, r := range value {
		switch r {
		case '&':
			output.WriteString("&amp;")
		case '<':
			output.WriteString("&lt;")
		case '>':
			output.WriteString("&gt;")
		case '"':
			output.WriteString("&#34;")
		default:
			output.WriteRune(r)
		}
	}
	return output.String()
}

func escapeAttribute(value string) string {
	return escapeText(value)
}

func scalarString(value any) string {
	if value == nil {
		return ""
	}
	switch v := value.(type) {
	case string:
		return v
	case json.Number:
		return v.String()
	case bool:
		if v {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprint(v)
	}
}
