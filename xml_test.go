package tpaac

import (
	"strings"
	"testing"
)

func TestObjectJSONToXMLEscapesTextAttributesAndOrdersPI(t *testing.T) {
	got, err := ObjectJSONToXML(`{
	  "+p_xml": {"encoding": "UTF-8", "version": "1.0"},
	  "root": {
	    "+@name": "a&b\"c",
	    "child": ["x<y", {"+@kind": "z", "leaf": "hello"}]
	  }
	}`)
	if err != nil {
		t.Fatalf("ObjectJSONToXML returned error: %v", err)
	}

	want := `<?xml version="1.0" encoding="UTF-8"?><root name="a&amp;b&#34;c"><child>x&lt;y</child><child kind="z"><leaf>hello</leaf></child></root>`
	if got != want {
		t.Fatalf("XML mismatch\nwant: %s\n got: %s", want, got)
	}
}

func TestObjectJSONToXMLUsesTouchOSCValueOrdering(t *testing.T) {
	got, err := ObjectJSONToXML(`{
	  "value": {
	    "a": "1",
	    "b": "0.3",
	    "g": "0.2",
	    "r": "0.1"
	  },
	  "frame": {
	    "h": 40,
	    "w": 30,
	    "x": 10,
	    "y": 20
	  }
	}`)
	if err != nil {
		t.Fatalf("ObjectJSONToXML returned error: %v", err)
	}

	want := `<value><r>0.1</r><g>0.2</g><b>0.3</b><a>1</a></value><frame><x>10</x><y>20</y><w>30</w><h>40</h></frame>`
	if got != want {
		t.Fatalf("XML mismatch\nwant: %s\n got: %s", want, got)
	}
}

func TestObjectJSONToXMLRendersEmptyArraysAsNoNodes(t *testing.T) {
	got, err := ObjectJSONToXML(`{"children": {"node": []}}`)
	if err != nil {
		t.Fatalf("ObjectJSONToXML returned error: %v", err)
	}

	want := `<children></children>`
	if got != want {
		t.Fatalf("XML mismatch\nwant: %s\n got: %s", want, got)
	}
}

func TestObjectJSONToXMLAssignsStableNodeIDsAndPreservesManualIDs(t *testing.T) {
	source := `{
	  "node": {
	    "+@type": "GROUP",
	    "properties": {
	      "property": [
	        {"+@type": "s", "key": "name", "value": "root"}
	      ]
	    }
	  },
	  "manual": {
	    "node": {
	      "+@ID": "manual-id",
	      "+@type": "BUTTON"
	    }
	  }
	}`

	first, err := ObjectJSONToXML(source)
	if err != nil {
		t.Fatalf("ObjectJSONToXML returned error: %v", err)
	}
	second, err := ObjectJSONToXML(source)
	if err != nil {
		t.Fatalf("ObjectJSONToXML returned error: %v", err)
	}
	if first != second {
		t.Fatalf("expected stable XML\nfirst:  %s\nsecond: %s", first, second)
	}
	if !strings.Contains(first, `ID="manual-id"`) {
		t.Fatalf("expected manual ID to be preserved in %s", first)
	}
}

func TestObjectJSONToXMLRejectsNonObjectRoot(t *testing.T) {
	if _, err := ObjectJSONToXML(`[]`); err == nil {
		t.Fatal("expected non-object root to fail")
	}
}
