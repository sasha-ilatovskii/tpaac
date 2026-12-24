package tpaac

import (
	"strings"
	"testing"
)

func TestSummarizeTouchOSCXMLCompactsTreeMessagesScriptsAndPatterns(t *testing.T) {
	source := `<?xml version="1.0" encoding="UTF-8"?>
<lexml version="6">
<node ID="root-id" type="GROUP">
<includes><include><name>common</name><source>function bang() end</source></include></includes>
<properties>
<property type="r"><key>frame</key><value><x>0</x><y>0</y><w>320</w><h>240</h></value></property>
<property type="s"><key>name</key><value>root</value></property>
</properties>
<children>
<node ID="button-1" type="BUTTON">
<properties>
<property type="r"><key>frame</key><value><x>10</x><y>20</y><w>40</w><h>40</h></value></property>
<property type="s"><key>name</key><value>pad1</value></property>
<property type="i"><key>buttonType</key><value>1</value></property>
</properties>
<values><value><key>x</key><default>0</default></value></values>
<messages>
<midi>
<send>1</send><receive>1</receive><connections>1111111111</connections>
<triggers><trigger><var>x</var><condition>ANY</condition></trigger></triggers>
<message><type>NOTE_ON</type><channel>0</channel><data1>60</data1><data2>0</data2></message>
<values>
<value><type>CONSTANT</type><scaleMin>0</scaleMin><scaleMax>15</scaleMax></value>
<value><type>VALUE</type><key>x</key><scaleMin>0</scaleMin><scaleMax>127</scaleMax></value>
</values>
</midi>
<osc>
<send>1</send><receive>1</receive><connections>1111111111</connections>
<triggers><trigger><var>x</var><condition>ANY</condition></trigger></triggers>
<path><partial><type>CONSTANT</type><conversion>STRING</conversion><value>/pad/1</value></partial></path>
<arguments><partial><type>VALUE</type><conversion>FLOAT</conversion><value>x</value><scaleMin>0</scaleMin><scaleMax>1</scaleMax></partial></arguments>
</osc>
<local>
<enabled>1</enabled>
<triggers><trigger><var>x</var><condition>ANY</condition></trigger></triggers>
<type>VALUE</type><conversion>INTEGER</conversion><value>x</value><scaleMin>0</scaleMin><scaleMax>127</scaleMax><dstType>VALUE</dstType><dstVar>text</dstVar><dstID>label-1</dstID>
</local>
</messages>
</node>
<node ID="button-2" type="BUTTON">
<properties>
<property type="r"><key>frame</key><value><x>60</x><y>20</y><w>40</w><h>40</h></value></property>
<property type="s"><key>name</key><value>pad2</value></property>
<property type="i"><key>buttonType</key><value>1</value></property>
</properties>
<messages>
<midi>
<send>1</send><receive>1</receive><connections>1111111111</connections>
<triggers><trigger><var>x</var><condition>ANY</condition></trigger></triggers>
<message><type>NOTE_ON</type><channel>0</channel><data1>61</data1><data2>0</data2></message>
<values>
<value><type>CONSTANT</type><scaleMin>0</scaleMin><scaleMax>15</scaleMax></value>
<value><type>VALUE</type><key>x</key><scaleMin>0</scaleMin><scaleMax>127</scaleMax></value>
</values>
</midi>
</messages>
</node>
<node ID="button-3" type="BUTTON">
<properties>
<property type="r"><key>frame</key><value><x>110</x><y>20</y><w>40</w><h>40</h></value></property>
<property type="s"><key>name</key><value>pad3</value></property>
<property type="i"><key>buttonType</key><value>1</value></property>
<property type="s"><key>script</key><value>
function onValueChanged(key)
  print(key)
end
</value></property>
</properties>
<messages>
<midi>
<send>1</send><receive>1</receive><connections>1111111111</connections>
<triggers><trigger><var>x</var><condition>ANY</condition></trigger></triggers>
<message><type>NOTE_ON</type><channel>0</channel><data1>62</data1><data2>0</data2></message>
<values>
<value><type>CONSTANT</type><scaleMin>0</scaleMin><scaleMax>15</scaleMax></value>
<value><type>VALUE</type><key>x</key><scaleMin>0</scaleMin><scaleMax>127</scaleMax></value>
</values>
</midi>
</messages>
</node>
<node ID="label-1" type="LABEL">
<properties>
<property type="r"><key>frame</key><value><x>10</x><y>80</y><w>40</w><h>20</h></value></property>
<property type="s"><key>name</key><value>label1</value></property>
</properties>
<values><value><key>text</key><default>0</default></value></values>
</node>
</children>
</node>
</lexml>`

	summary, err := SummarizeTouchOSCXML(strings.NewReader(source), SummaryOptions{MaxNodes: 20})
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		"- Nodes: 5",
		"BUTTON=3",
		"LABEL=1",
		"- Messages: osc=1, midi=3, local=1",
		"- Scripts: 1",
		"- Shared scripts: 1",
		"- BUTTON pad1 frame=10,20,40,40 [osc=1 midi=1 local=1]",
		"BUTTON pad1..pad3: 3 horizontal controls",
		"## Message Details",
		"MIDI NOTE_ON ch=0 data1=60..62 data2=0 send recv conn=1111111111 tr=x:any vals=[const 0..15, value x 0..127] x3",
		"OSC path=/pad/1 args=[{value x float 0..1}] send recv conn=1111111111 tr=x:any",
		"LOCAL VALUE integer value=x scale=0..127 dst=VALUE.text -> root/label1#label-1 tr=x:any",
		"BUTTON pad3: 45 chars, hint `function onValueChanged(key)`",
		"```lua\nfunction onValueChanged(key)",
		"  print(key)\nend\n```",
		"## Shared Scripts",
		"- common: 19 chars, hint `function bang() end`",
	} {
		if !strings.Contains(summary, want) {
			t.Fatalf("summary missing %q\n%s", want, summary)
		}
	}
}

func TestSummarizeTouchOSCXMLHonorsMaxNodes(t *testing.T) {
	source := `<lexml><node type="GROUP"><properties><property><key>name</key><value>root</value></property></properties><children><node type="BUTTON"><properties><property><key>name</key><value>a</value></property></properties></node></children></node></lexml>`
	summary, err := SummarizeTouchOSCXML(strings.NewReader(source), SummaryOptions{MaxNodes: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(summary, "truncated at 1 nodes") {
		t.Fatalf("expected truncation marker\n%s", summary)
	}
	if strings.Contains(summary, "BUTTON a") {
		t.Fatalf("expected child to be omitted\n%s", summary)
	}
}
