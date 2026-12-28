package collections

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

type schemaFile struct {
	Collections map[string]struct {
		Fields []struct {
			Key      string          `json:"key"`
			Type     string          `json:"type"`
			Max      int             `json:"max"`
			Required bool            `json:"required"`
			Private  bool            `json:"private"`
			Readonly bool            `json:"readonly"`
			Options  json.RawMessage `json:"options"`
		} `json:"fields"`
	} `json:"collections"`
}

func optionValues(t *testing.T, raw json.RawMessage) []string {
	t.Helper()
	if len(raw) == 0 {
		return nil
	}
	var entries []json.RawMessage
	if err := json.Unmarshal(raw, &entries); err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		var s string
		if json.Unmarshal(e, &s) == nil {
			out = append(out, s)
			continue
		}
		var pair []string
		if err := json.Unmarshal(e, &pair); err != nil || len(pair) == 0 {
			t.Fatalf("option %s", e)
		}
		out = append(out, pair[0])
	}
	return out
}

func kindOf(typ string) (Kind, string) {
	switch {
	case typ == "text":
		return Text, ""
	case typ == "longtext":
		return Long, ""
	case typ == "number":
		return Int, ""
	case typ == "price":
		return Money, ""
	case typ == "bool":
		return Bool, ""
	case typ == "list":
		return List, ""
	case typ == "image":
		return Image, ""
	case strings.HasPrefix(typ, "ref:"):
		return Ref, strings.TrimPrefix(typ, "ref:")
	}
	return -1, ""
}

// TestRegistryMatchesSchema fails when the registry and the design's schema.json drift.
func TestRegistryMatchesSchema(t *testing.T) {
	raw, err := os.ReadFile("../../../frontend/src/data/schema.json")
	if err != nil {
		t.Skipf("schema.json is not beside the backend: %v", err)
	}
	var file schemaFile
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	if len(file.Collections) != len(All) {
		t.Errorf("schema has %d collections, registry %d", len(file.Collections), len(All))
	}
	for _, c := range All {
		sc, ok := file.Collections[c.Name]
		if !ok {
			t.Errorf("%s is not in schema.json", c.Name)
			continue
		}
		if len(sc.Fields) != len(c.Fields) {
			t.Errorf("%s: schema has %d fields, registry %d", c.Name, len(sc.Fields), len(c.Fields))
		}
		for _, sf := range sc.Fields {
			f := c.Field(sf.Key)
			if f == nil {
				t.Errorf("%s.%s is not in the registry", c.Name, sf.Key)
				continue
			}
			kind, to := kindOf(sf.Type)
			isTime := f.Kind == Instant
			switch {
			case isTime && sf.Type != "text":
				t.Errorf("%s.%s: an instant is text in the schema, got %s", c.Name, sf.Key, sf.Type)
			case !isTime && (kind != f.Kind || to != f.Ref):
				t.Errorf("%s.%s: schema type %s, registry kind %d ref %q", c.Name, sf.Key, sf.Type, f.Kind, f.Ref)
			}
			if sf.Max != 0 && f.Max != 0 && sf.Max != f.Max {
				t.Errorf("%s.%s: max %d in the schema, %d in the registry", c.Name, sf.Key, sf.Max, f.Max)
			}
			if sf.Max != 0 && f.Max == 0 && !isTime {
				t.Errorf("%s.%s: the schema's max %d is not in the registry", c.Name, sf.Key, sf.Max)
			}
			if sf.Required != f.Required || sf.Private != f.Private || sf.Readonly != f.ReadOnly {
				t.Errorf("%s.%s: required/private/readonly differ from the registry", c.Name, sf.Key)
			}
			want := optionValues(t, sf.Options)
			if strings.Join(want, ",") != strings.Join(f.Options, ",") {
				t.Errorf("%s.%s: options %v in the schema, %v in the registry", c.Name, sf.Key, want, f.Options)
			}
		}
	}
}
