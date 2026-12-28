// Package miseconfig contains the local mise TOML config entity and use cases.
package miseconfig

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// KeyValue is an editable ordered key/value pair for env and tool_alias.
type KeyValue struct {
	Key     string
	Value   string
	Complex bool
}

// Setting is one entry of [settings]. Kind is bool, number or string.
type Setting struct {
	Key     string
	Value   string
	Kind    string
	Complex bool
}

// Tool is one entry of [tools]. A non-empty AssetPattern or existing object
// form is written as a table, otherwise as a plain version string.
type Tool struct {
	Name         string
	Version      string
	AssetPattern string
}

// File is the structured view of one local mise config file.
type File struct {
	Path        string
	Name        string
	Exists      bool
	Error       string
	Tools       []Tool
	Env         []KeyValue
	Settings    []Setting
	ToolAliases []KeyValue
}

// Validate checks the editable invariants of a local mise config file.
func Validate(file File) error {
	toolNames := map[string]bool{}
	for _, tool := range file.Tools {
		name := strings.TrimSpace(tool.Name)
		if name == "" {
			return errors.New("tool name must not be empty")
		}
		if toolNames[name] {
			return fmt.Errorf("duplicate tool %q", name)
		}
		toolNames[name] = true
	}
	seen := map[string]bool{}
	for _, item := range file.Env {
		key := strings.TrimSpace(item.Key)
		if key == "" {
			return errors.New("env key must not be empty")
		}
		if seen[key] {
			return fmt.Errorf("duplicate env key %q", key)
		}
		seen[key] = true
	}
	seen = map[string]bool{}
	for _, item := range file.Settings {
		key := strings.TrimSpace(item.Key)
		if key == "" {
			return errors.New("setting key must not be empty")
		}
		if seen[key] {
			return fmt.Errorf("duplicate setting key %q", key)
		}
		seen[key] = true
		if item.Complex || StructuredSettingKind(item.Kind) {
			continue
		}
		if _, err := ParseSettingValue(item); err != nil {
			return fmt.Errorf("setting %q: %w", item.Key, err)
		}
	}
	seen = map[string]bool{}
	for _, item := range file.ToolAliases {
		key := strings.TrimSpace(item.Key)
		if key == "" {
			return errors.New("tool alias key must not be empty")
		}
		if seen[key] {
			return fmt.Errorf("duplicate tool alias key %q", key)
		}
		seen[key] = true
	}

	return nil
}

// StructuredSettingKind reports whether kind holds a TOML array or object.
func StructuredSettingKind(kind string) bool {
	return kind == "array" || kind == "object"
}

// ParseSettingValue converts a scalar setting into its TOML value.
func ParseSettingValue(item Setting) (any, error) {
	value := strings.TrimSpace(item.Value)
	switch item.Kind {
	case "bool":
		return strconv.ParseBool(value)
	case "number":
		if strings.ContainsAny(value, ".eE") {
			return strconv.ParseFloat(value, 64)
		}

		return strconv.ParseInt(value, 10, 64)
	case "string", "":
		return item.Value, nil
	default:
		return nil, fmt.Errorf("unknown kind %q", item.Kind)
	}
}
