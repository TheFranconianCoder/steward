// Package filesystem contains file-backed gateways for config, manifest and
// update state repositories.
package filesystem

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/TheFranconianCoder/steward/internal/features/miseconfig"
	"github.com/TheFranconianCoder/steward/internal/infrastructure/atomicfile"
)

// MiseConfigRepository stores local mise TOML files under ConfigDir.
type MiseConfigRepository struct {
	ConfigDir string
}

// NewMiseConfigRepository creates a local mise config repository.
func NewMiseConfigRepository(configDir string) MiseConfigRepository {
	return MiseConfigRepository{ConfigDir: configDir}
}

func (r MiseConfigRepository) ListFiles() ([]miseconfig.File, error) {
	return listFiles(r.ConfigDir)
}

func (r MiseConfigRepository) LoadFile(path string) (miseconfig.File, error) {
	return loadFile(r.ConfigDir, path)
}

func (r MiseConfigRepository) SaveFile(file miseconfig.File) (miseconfig.File, error) {
	return saveFile(r.ConfigDir, file)
}

type (
	miseFile     = miseconfig.File
	miseTool     = miseconfig.Tool
	miseKeyValue = miseconfig.KeyValue
	miseSetting  = miseconfig.Setting
)

// listFiles returns config.toml (even when missing) and existing conf.d files.
func listFiles(configDir string) ([]miseFile, error) {
	files := make([]miseFile, 0, 4)
	main := filepath.Join(configDir, "config.toml")
	if file, err := loadOne(configDir, main); err == nil {
		files = append(files, file)
	} else {
		files = append(files, emptyFile(configDir, main))
	}

	confDir := filepath.Join(configDir, "conf.d")
	entries, err := os.ReadDir(confDir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".toml") {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	for _, name := range names {
		path := filepath.Join(confDir, name)
		file, err := loadOne(configDir, path)
		if err != nil {
			base := emptyFile(configDir, path)
			base.Exists = true
			base.Error = err.Error()
			files = append(files, base)

			continue
		}
		files = append(files, file)
	}

	return files, nil
}

// loadFile loads one allowed local config path.
func loadFile(configDir, path string) (miseFile, error) {
	if _, err := relativeName(configDir, path); err != nil {
		return miseFile{}, err
	}

	return loadOne(configDir, path)
}

func loadOne(configDir, path string) (miseFile, error) {
	name, err := relativeName(configDir, path)
	if err != nil {
		return miseFile{}, err
	}
	file := miseFile{
		Path:        path,
		Name:        name,
		Tools:       []miseTool{},
		Env:         []miseKeyValue{},
		Settings:    []miseSetting{},
		ToolAliases: []miseKeyValue{},
	}
	blob, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		file.Exists = false

		return file, nil
	}
	if err != nil {
		return miseFile{}, err
	}
	file.Exists = true
	raw := map[string]any{}
	if _, err := toml.Decode(string(blob), &raw); err != nil {
		return miseFile{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if normalizeRawLegacy(raw) {
		if content, encErr := encodeTOML(raw); encErr == nil {
			if writeErr := atomicfile.Write(path, content, 0o600); writeErr == nil {
				//nolint:errcheck // refreshing mtime is best-effort after legacy normalization
				_ = os.Chtimes(path, time.Now(), time.Now())
			}
		}
	}
	fillFile(&file, raw)

	return file, nil
}

func emptyFile(configDir, path string) miseFile {
	name, err := relativeName(configDir, path)
	if err != nil {
		name = filepath.Base(path)
	}

	return miseFile{
		Path:        path,
		Name:        name,
		Tools:       []miseTool{},
		Env:         []miseKeyValue{},
		Settings:    []miseSetting{},
		ToolAliases: []miseKeyValue{},
	}
}

func fillFile(file *miseFile, raw map[string]any) {
	if tools, ok := asMap(raw["tools"]); ok {
		keys := sortedKeys(tools)
		for _, name := range keys {
			tool := miseTool{Name: name}
			switch value := tools[name].(type) {
			case string:
				tool.Version = value
			case map[string]any:
				tool.Version = scalarString(value["version"])
				tool.AssetPattern = scalarString(value["asset_pattern"])
			default:
				if value != nil {
					tool.Version = fmt.Sprint(value)
				}
			}
			file.Tools = append(file.Tools, tool)
		}
	}
	if env, ok := asMap(raw["env"]); ok {
		for _, key := range sortedKeys(env) {
			value := normalizeLegacyMap(env[key])
			entry := miseKeyValue{Key: key}
			if isScalarValue(value) {
				entry.Value = scalarString(value)
			} else {
				entry.Complex = true
				entry.Value = inlineTOML(value)
			}
			file.Env = append(file.Env, entry)
		}
	}
	if settings, ok := asMap(raw["settings"]); ok {
		for _, key := range sortedKeys(settings) {
			value := normalizeLegacyArray(key, normalizeLegacyMap(settings[key]))
			setting := miseSetting{Key: key, Kind: "string"}
			if !isScalarValue(value) {
				setting.Complex = true
				setting.Kind = complexSettingKind(value)
				setting.Value = inlineTOML(value)
				file.Settings = append(file.Settings, setting)

				continue
			}
			setting.Value = scalarString(value)
			switch value := value.(type) {
			case bool:
				setting.Kind = "bool"
				setting.Value = strconv.FormatBool(value)
			case int64:
				setting.Kind = "number"
				setting.Value = strconv.FormatInt(value, 10)
			case float64:
				setting.Kind = "number"
				setting.Value = strconv.FormatFloat(value, 'f', -1, 64)
			case string:
				setting.Kind = "string"
				setting.Value = value
			}
			file.Settings = append(file.Settings, setting)
		}
	}
	if aliases, ok := asMap(raw["tool_alias"]); ok {
		for _, key := range sortedKeys(aliases) {
			file.ToolAliases = append(file.ToolAliases, miseKeyValue{Key: key, Value: scalarString(aliases[key])})
		}
	}
}

// saveFile writes the structured edits atomically. Unknown sections and extra
// options on existing tool objects are preserved from the file on disk.
func saveFile(configDir string, in miseFile) (miseFile, error) {
	path, err := cleanConfigPath(configDir, in.Path)
	if err != nil {
		return miseFile{}, err
	}
	if err := miseconfig.Validate(in); err != nil {
		return miseFile{}, err
	}

	raw := map[string]any{}
	if blob, err := os.ReadFile(path); err == nil {
		if _, err := toml.Decode(string(blob), &raw); err != nil {
			return miseFile{}, fmt.Errorf("parse existing %s: %w", path, err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return miseFile{}, err
	}

	oldTools, _ := asMap(raw["tools"])
	newTools := map[string]any{}
	for _, tool := range in.Tools {
		name := strings.TrimSpace(tool.Name)
		version := strings.TrimSpace(tool.Version)
		assetPattern := strings.TrimSpace(tool.AssetPattern)

		value := any(version)
		if old, ok := oldTools[name]; ok {
			if oldMap, isMap := asMap(old); isMap {
				merged := make(map[string]any, len(oldMap)+2)
				maps.Copy(merged, oldMap)
				if version == "" {
					delete(merged, "version")
				} else {
					merged["version"] = version
				}
				if assetPattern == "" {
					delete(merged, "asset_pattern")
				} else {
					merged["asset_pattern"] = assetPattern
				}
				if len(merged) == 0 {
					value = version
				} else if len(merged) == 1 && assetPattern == "" {
					if _, onlyVersion := merged["version"]; onlyVersion {
						value = version
					} else {
						value = merged
					}
				} else {
					value = merged
				}
			} else if assetPattern == "" {
				value = version
			} else {
				obj := map[string]any{"asset_pattern": assetPattern}
				if version != "" {
					obj["version"] = version
				}
				value = obj
			}
		} else if assetPattern != "" {
			obj := map[string]any{"asset_pattern": assetPattern}
			if version != "" {
				obj["version"] = version
			}
			value = obj
		}
		newTools[name] = value
	}
	setOrDelete(raw, "tools", newTools)

	oldEnv, _ := asMap(raw["env"])
	env := map[string]any{}
	for _, item := range in.Env {
		key := strings.TrimSpace(item.Key)
		old, hasOld := oldEnv[key]
		if hasOld {
			old = normalizeLegacyMap(old)
		}
		if hasOld && !isScalarValue(old) {
			// Complex mise directives/tables are authoritative in the raw file;
			// always keep them structured even if an old frontend omits "complex".
			env[key] = old

			continue
		}
		if item.Complex {
			continue
		}
		if hasOld && isScalarValue(old) && scalarString(old) == item.Value {
			env[key] = old
		} else {
			env[key] = item.Value
		}
	}
	setOrDelete(raw, "env", env)

	oldSettings, _ := asMap(raw["settings"])
	settings := map[string]any{}
	for _, item := range in.Settings {
		key := strings.TrimSpace(item.Key)
		old, hasOld := oldSettings[key]
		if hasOld {
			old = normalizeLegacyArray(key, normalizeLegacyMap(old))
		}
		if miseconfig.StructuredSettingKind(item.Kind) {
			value, err := parseStructuredSetting(item.Kind, item.Value)
			if err != nil {
				return miseFile{}, fmt.Errorf("setting %q: %w", item.Key, err)
			}
			settings[key] = value

			continue
		}
		if hasOld && !isScalarValue(old) && item.Complex {
			settings[key] = old

			continue
		}
		if item.Complex {
			continue
		}
		value, err := miseconfig.ParseSettingValue(item)
		if err != nil {
			return miseFile{}, fmt.Errorf("setting %q: %w", item.Key, err)
		}
		settings[key] = value
	}
	setOrDelete(raw, "settings", settings)

	aliases := map[string]any{}
	for _, item := range in.ToolAliases {
		aliases[strings.TrimSpace(item.Key)] = item.Value
	}
	setOrDelete(raw, "tool_alias", aliases)

	content, err := encodeTOML(raw)
	if err != nil {
		return miseFile{}, fmt.Errorf("encode %s: %w", path, err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return miseFile{}, err
	}
	if err := atomicfile.Write(path, content, 0o600); err != nil {
		return miseFile{}, err
	}

	return loadOne(configDir, path)
}

func encodeTOML(raw map[string]any) ([]byte, error) {
	encoded := raw
	if settings, ok := asMap(raw["settings"]); ok {
		encoded = maps.Clone(raw)
		encoded["settings"] = expandDottedSettings(settings)
	}
	var buf bytes.Buffer
	encoder := toml.NewEncoder(&buf)
	encoder.Indent = ""
	if err := encoder.Encode(encoded); err != nil {
		return nil, err
	}
	if buf.Len() == 0 {
		return nil, nil
	}
	lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	out := make([]string, 0, len(lines)+4)
	for _, line := range lines {
		if strings.HasPrefix(line, "[") && len(out) > 0 && out[len(out)-1] != "" {
			out = append(out, "")
		}
		out = append(out, line)
	}

	return []byte(strings.Join(out, "\n") + "\n"), nil
}

func cleanConfigPath(configDir, path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		path = filepath.Join(configDir, "config.toml")
	}
	if _, err := relativeName(configDir, path); err != nil {
		return "", err
	}

	return filepath.Clean(path), nil
}

func relativeName(configDir, path string) (string, error) {
	base := filepath.Clean(configDir)
	clean := filepath.Clean(path)
	rel, err := filepath.Rel(base, clean)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%s is outside the local mise config directory", path)
	}
	rel = filepath.ToSlash(rel)
	if rel == "config.toml" {
		return rel, nil
	}
	if strings.HasPrefix(rel, "conf.d/") && strings.HasSuffix(rel, ".toml") {
		rest := strings.TrimPrefix(rel, "conf.d/")
		if rest != "" && !strings.Contains(rest, "/") {
			return rel, nil
		}
	}

	return "", fmt.Errorf("%s is not a local mise config file", path)
}

func setOrDelete(raw map[string]any, key string, value map[string]any) {
	if len(value) == 0 {
		delete(raw, key)

		return
	}
	raw[key] = value
}

func asMap(value any) (map[string]any, bool) {
	out, ok := value.(map[string]any)

	return out, ok
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	return keys
}

func normalizeRawLegacy(raw map[string]any) bool {
	changed := false
	if env, ok := asMap(raw["env"]); ok {
		for key, value := range env {
			normalized := normalizeLegacyMap(value)
			if !reflect.DeepEqual(normalized, value) {
				env[key] = normalized
				changed = true
			}
		}
	}
	if settings, ok := asMap(raw["settings"]); ok {
		for key, value := range settings {
			normalized := normalizeLegacyArray(key, normalizeLegacyMap(value))
			if !reflect.DeepEqual(normalized, value) {
				settings[key] = normalized
				changed = true
			}
		}
		expanded := expandDottedSettings(settings)
		if !reflect.DeepEqual(expanded, settings) {
			raw["settings"] = expanded
			changed = true
		}
	}

	return changed
}

// expandDottedSettings turns flat dotted mise setting names such as
// "github.credential_command" into nested tables. BurntSushi quotes map keys
// containing dots ("github.credential_command"), which mise reads as a literal
// unknown key instead of the nested setting it expects.
func expandDottedSettings(settings map[string]any) map[string]any {
	out := make(map[string]any, len(settings))
	for _, key := range sortedKeys(settings) {
		value := settings[key]
		parts := strings.Split(key, ".")
		if len(parts) == 1 {
			out[key] = mergeSettingValue(out[key], value)

			continue
		}
		current := out
		for _, part := range parts[:len(parts)-1] {
			next, ok := current[part].(map[string]any)
			if !ok {
				next = map[string]any{}
				current[part] = next
			}
			current = next
		}
		last := parts[len(parts)-1]
		current[last] = mergeSettingValue(current[last], value)
	}

	return out
}

func mergeSettingValue(existing, value any) any {
	existingMap, existingIsMap := existing.(map[string]any)
	valueMap, valueIsMap := value.(map[string]any)
	if existingIsMap && valueIsMap {
		merged := make(map[string]any, len(existingMap)+len(valueMap))
		maps.Copy(merged, existingMap)
		maps.Copy(merged, valueMap)

		return merged
	}
	if value == nil {
		return existing
	}

	return value
}

// normalizeLegacyMap repairs values flattened by an earlier Steward version
// that wrote Go's fmt.Sprint(map) form into a TOML string.
func normalizeLegacyMap(value any) any {
	text, ok := value.(string)
	if !ok || !strings.HasPrefix(text, "map[") {
		return value
	}
	parsed, rest, ok := parseLegacyMapAt(text)
	if !ok || rest != "" {
		return value
	}

	return parsed
}

var arraySettings = map[string]bool{
	"ceiling_paths":                        true,
	"disable_backends":                     true,
	"disable_hints":                        true,
	"disable_tools":                        true,
	"enable_backends":                      true,
	"idiomatic_version_file_disable_files": true,
	"idiomatic_version_file_disable_tools": true,
	"idiomatic_version_file_enable_tools":  true,
	"ignored_config_paths":                 true,
	"legacy_version_file_disable_tools":    true,
	"locked_scopes":                        true,
	"minimum_release_age_excludes":         true,
	"override_config_filenames":            true,
	"override_tool_versions_filenames":     true,
	"trusted_config_paths":                 true,
	"versions_host_exclude":                true,
	"windows_executable_extensions":        true,
}

// normalizeLegacyArray repairs string values flattened from string arrays by
// an earlier Steward version for mise settings that are defined as arrays.
func normalizeLegacyArray(key string, value any) any {
	if !arraySettings[key] {
		return value
	}
	text, ok := value.(string)
	if !ok {
		return value
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return []any{}
	}
	parts := strings.Split(text, ", ")
	out := make([]any, 0, len(parts))
	for _, part := range parts {
		out = append(out, part)
	}

	return out
}

func parseLegacyMapAt(s string) (map[string]any, string, bool) {
	if !strings.HasPrefix(s, "map[") {
		return nil, s, false
	}
	s = s[len("map["):]
	out := map[string]any{}
	if strings.HasPrefix(s, "]") {
		return out, s[1:], true
	}
	for {
		colon := strings.IndexByte(s, ':')
		if colon <= 0 {
			return nil, s, false
		}
		key := s[:colon]
		if strings.ContainsAny(key, " []") {
			return nil, s, false
		}
		s = s[colon+1:]
		var value any
		if strings.HasPrefix(s, "map[") {
			sub, rest, ok := parseLegacyMapAt(s)
			if !ok {
				return nil, s, false
			}
			value = sub
			s = rest
		} else {
			end := len(s)
			for i := 0; i < len(s); i++ {
				if s[i] == ']' {
					end = i

					break
				}
				if i > 0 && s[i-1] == ' ' {
					rest := s[i:]
					if nextColon := strings.IndexByte(rest, ':'); nextColon > 0 {
						candidate := rest[:nextColon]
						if !strings.ContainsAny(candidate, " []:") {
							end = i - 1

							break
						}
					}
				}
			}
			raw := s[:end]
			s = s[end:]
			value = parseLegacyScalar(raw)
		}
		out[key] = value
		if strings.HasPrefix(s, "]") {
			return out, s[1:], true
		}
		if strings.HasPrefix(s, " ") {
			s = s[1:]

			continue
		}

		return nil, s, false
	}
}

func parseLegacyScalar(raw string) any {
	switch raw {
	case "true":
		return true
	case "false":
		return false
	}
	if n, err := strconv.ParseInt(raw, 10, 64); err == nil {
		return n
	}
	if f, err := strconv.ParseFloat(raw, 64); err == nil {
		return f
	}

	return raw
}

func isScalarValue(value any) bool {
	switch value.(type) {
	case nil, string, bool, int64, float64:
		return true
	default:
		return false
	}
}

// inlineTOML renders a complex value for display in the structured editor.
// The original decoded value is preserved on save for unsupported complex
// types; editable array and object values are parsed back from this form.
func inlineTOML(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return strconv.Quote(v)
	case bool:
		return strconv.FormatBool(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case []any:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			parts = append(parts, inlineTOML(item))
		}

		return "[" + strings.Join(parts, ", ") + "]"
	case map[string]any:
		keys := sortedKeys(v)
		parts := make([]string, 0, len(keys))
		for _, key := range keys {
			parts = append(parts, key+" = "+inlineTOML(v[key]))
		}

		return "{ " + strings.Join(parts, ", ") + " }"
	default:
		return fmt.Sprint(v)
	}
}

func complexSettingKind(value any) string {
	rv := reflect.ValueOf(value)
	if rv.IsValid() && (rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array) {
		return "array"
	}
	if _, ok := value.(map[string]any); ok {
		return "object"
	}

	return "string"
}

func parseStructuredSetting(kind, value string) (any, error) {
	text := strings.TrimSpace(value)
	if text == "" {
		return nil, fmt.Errorf("value must not be empty")
	}
	raw := map[string]any{}
	if _, err := toml.Decode("value = "+text+"\n", &raw); err != nil {
		return nil, fmt.Errorf("parse %s value: %w", kind, err)
	}
	parsed, ok := raw["value"]
	if !ok || len(raw) != 1 {
		return nil, fmt.Errorf("expected a single TOML %s value", kind)
	}
	switch kind {
	case "array":
		rv := reflect.ValueOf(parsed)
		if !rv.IsValid() || (rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array) {
			return nil, errors.New(`expected a TOML array such as ["a", "b"]`)
		}
	case "object":
		if _, ok := parsed.(map[string]any); !ok {
			return nil, errors.New(`expected a TOML inline table such as { key = "value" }`)
		}
	}

	return parsed, nil
}

func scalarString(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case bool:
		return strconv.FormatBool(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case time.Time:
		return v.Format(time.RFC3339)
	case []any:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			parts = append(parts, scalarString(item))
		}

		return strings.Join(parts, ", ")
	default:
		return fmt.Sprint(v)
	}
}
