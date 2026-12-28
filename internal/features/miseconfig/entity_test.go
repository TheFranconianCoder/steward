package miseconfig

import (
	"path/filepath"
	"testing"
)

func TestValidateRejectsDuplicatesAndInvalidSettings(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := Validate(File{Path: path, Tools: []Tool{{Name: "node", Version: "24"}, {Name: "node", Version: "22"}}}); err == nil {
		t.Fatal("expected duplicate tool rejection")
	}
	if err := Validate(File{Path: path, Env: []KeyValue{{Key: "A"}, {Key: "A"}}}); err == nil {
		t.Fatal("expected duplicate env rejection")
	}
	if err := Validate(File{Path: path, ToolAliases: []KeyValue{{Key: "node"}, {Key: "node"}}}); err == nil {
		t.Fatal("expected duplicate alias rejection")
	}
	if err := Validate(File{Path: path, Settings: []Setting{{Key: "jobs", Value: "many", Kind: "number"}}}); err == nil {
		t.Fatal("expected invalid number setting rejection")
	}
	if err := Validate(File{Path: path, Settings: []Setting{{Key: "complex", Value: "{ a = 1 }", Complex: true}}}); err != nil {
		t.Fatalf("complex setting should not be parsed: %v", err)
	}
	if err := Validate(File{Path: path, Settings: []Setting{
		{Key: "excludes", Value: `["a", "b"]`, Kind: "array"},
		{Key: "sops", Value: `{ age_key_file = "age.txt" }`, Kind: "object"},
	}}); err != nil {
		t.Fatalf("structured setting kinds should be accepted: %v", err)
	}
}
