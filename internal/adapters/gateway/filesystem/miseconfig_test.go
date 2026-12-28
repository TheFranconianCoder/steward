package filesystem

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/TheFranconianCoder/steward/internal/features/miseconfig"
)

type (
	File     = miseconfig.File
	Tool     = miseconfig.Tool
	KeyValue = miseconfig.KeyValue
	Setting  = miseconfig.Setting
)

func TestLoadAndSavePreservesShapeAndExtras(t *testing.T) {
	dir := t.TempDir()
	mainPath := filepath.Join(dir, "config.toml")
	input := `[tools]
node = "24"
python = { version = "3.12", asset_pattern = "python-*.tar.gz", postinstall = "true" }
jq = { version = "latest", asset_pattern = "jq-linux-amd64" }

[tasks.hello]
run = "echo hi"
`
	if err := os.WriteFile(mainPath, []byte(input), 0o600); err != nil {
		t.Fatal(err)
	}

	files, err := NewMiseConfigRepository(dir).ListFiles()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Name != "config.toml" || !files[0].Exists {
		t.Fatalf("unexpected files: %+v", files)
	}
	file := files[0]
	if len(file.Tools) != 3 {
		t.Fatalf("want 3 tools, got %+v", file.Tools)
	}
	byName := map[string]Tool{}
	for _, tool := range file.Tools {
		byName[tool.Name] = tool
	}
	if byName["node"].Version != "24" || byName["node"].AssetPattern != "" {
		t.Fatalf("node parse wrong: %+v", byName["node"])
	}
	if byName["python"].AssetPattern != "python-*.tar.gz" {
		t.Fatalf("python asset_pattern missing: %+v", byName["python"])
	}

	// Add asset_pattern to node, change jq, remove python options -> keeps extras.
	file.Tools = []Tool{
		{Name: "node", Version: "24", AssetPattern: "node-{{version}}-linux-x64.tar.xz"},
		{Name: "jq", Version: "1.7"},
		{Name: "python", Version: "3.13", AssetPattern: "python-*.tar.gz"},
	}
	file.Env = []KeyValue{{Key: "FOO", Value: "bar"}}
	file.Settings = []Setting{
		{Key: "experimental", Value: "true", Kind: "bool"},
		{Key: "jobs", Value: "4", Kind: "number"},
		{Key: "mode", Value: "strict", Kind: "string"},
	}
	file.ToolAliases = []KeyValue{{Key: "node", Value: "core:node"}}

	saved, err := NewMiseConfigRepository(dir).SaveFile(file)
	if err != nil {
		t.Fatal(err)
	}
	savedTools := map[string]Tool{}
	for _, tool := range saved.Tools {
		savedTools[tool.Name] = tool
	}
	if savedTools["node"].AssetPattern != "node-{{version}}-linux-x64.tar.xz" {
		t.Fatalf("asset pattern not saved: %+v", savedTools["node"])
	}
	if saved.Env[0].Value != "bar" || saved.Settings[1].Kind != "number" {
		t.Fatalf("sections not round-tripped: %+v", saved)
	}

	blob, err := os.ReadFile(mainPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(blob)
	if !strings.Contains(text, "asset_pattern") {
		t.Fatalf("asset_pattern missing in output:\n%s", text)
	}
	if !strings.Contains(text, "postinstall") {
		t.Fatalf("unknown tool option should be preserved:\n%s", text)
	}
	if !strings.Contains(text, "[tasks.hello]") {
		t.Fatalf("unknown top-level section should be preserved:\n%s", text)
	}
	// jq no longer has asset_pattern, so it should be a plain string.
	if !strings.Contains(text, `jq = "1.7"`) {
		t.Fatalf("jq should be encoded as string:\n%s", text)
	}
}

func TestListConfDAndMissingMain(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "conf.d"), 0o700); err != nil {
		t.Fatal(err)
	}
	settings := `[env]
EDITOR = "vim"

[settings]
experimental = true

[tool_alias]
node = "core:node"
`
	if err := os.WriteFile(filepath.Join(dir, "conf.d", "settings.toml"), []byte(settings), 0o600); err != nil {
		t.Fatal(err)
	}
	files, err := NewMiseConfigRepository(dir).ListFiles()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Fatalf("want config.toml and conf.d/settings.toml, got %+v", files)
	}
	if files[0].Name != "config.toml" || files[0].Exists {
		t.Fatalf("first file should be missing config.toml: %+v", files[0])
	}
	if files[1].Name != "conf.d/settings.toml" || files[1].Env[0].Value != "vim" {
		t.Fatalf("settings.toml not parsed: %+v", files[1])
	}
	if files[1].Settings[0].Kind != "bool" || files[1].ToolAliases[0].Value != "core:node" {
		t.Fatalf("settings sections wrong: %+v", files[1])
	}
}

func TestSaveRejectsOutsidePathsAndDuplicates(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(dir, "..", "escape.toml")
	if _, err := NewMiseConfigRepository(dir).SaveFile(File{Path: outside}); err == nil {
		t.Fatal("expected outside path rejection")
	}
	if _, err := NewMiseConfigRepository(dir).SaveFile(File{Path: filepath.Join(dir, "config.toml"), Tools: []Tool{{Name: "node", Version: "24"}, {Name: "node", Version: "22"}}}); err == nil {
		t.Fatal("expected duplicate tool rejection")
	}
	if _, err := NewMiseConfigRepository(dir).SaveFile(File{Path: filepath.Join(dir, "config.toml"), Settings: []Setting{{Key: "jobs", Value: "many", Kind: "number"}}}); err == nil {
		t.Fatal("expected invalid number setting rejection")
	}
}

func TestComplexEnvAndSettingsValuesArePreserved(t *testing.T) {
	dir := t.TempDir()
	mainPath := filepath.Join(dir, "conf.d", "settings.toml")
	if err := os.MkdirAll(filepath.Dir(mainPath), 0o700); err != nil {
		t.Fatal(err)
	}
	input := `[env]
SBX_NO_TELEMETRY = "1"
_.file = { path = "~/.config/mise/.env.json", redact = true }

[settings]
experimental = true
disable_tools = ["age", "croc"]
`
	if err := os.WriteFile(mainPath, []byte(input), 0o600); err != nil {
		t.Fatal(err)
	}
	files, err := NewMiseConfigRepository(dir).ListFiles()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Fatalf("want config.toml and settings.toml, got %+v", files)
	}
	file := files[1]
	var envComplex, settingsComplex bool
	for _, item := range file.Env {
		switch item.Key {
		case "SBX_NO_TELEMETRY":
			if item.Complex || item.Value != "1" {
				t.Fatalf("scalar env wrong: %+v", item)
			}
		case "_":
			envComplex = item.Complex && strings.Contains(item.Value, "path") && !strings.Contains(item.Value, "map[")
		}
	}
	for _, item := range file.Settings {
		if item.Key == "disable_tools" {
			settingsComplex = item.Complex && strings.Contains(item.Value, "age")
		}
	}
	if !envComplex || !settingsComplex {
		t.Fatalf("complex values not marked/preserved: env=%+v settings=%+v", file.Env, file.Settings)
	}

	// Edit only the scalar entries and save; complex tables/arrays must stay typed.
	for i := range file.Env {
		if file.Env[i].Key == "SBX_NO_TELEMETRY" {
			file.Env[i].Value = "0"
		}
	}
	file.Settings = append(file.Settings, Setting{Key: "jobs", Value: "6", Kind: "number"})
	if _, err := NewMiseConfigRepository(dir).SaveFile(file); err != nil {
		t.Fatal(err)
	}
	blob, err := os.ReadFile(mainPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(blob)
	if strings.Contains(text, "map[") {
		t.Fatalf("Go map formatting leaked into TOML:\n%s", text)
	}
	if strings.Contains(text, `_ = "`) {
		t.Fatalf("complex env directive was flattened to a string:\n%s", text)
	}
	raw := map[string]any{}
	if _, err := toml.Decode(text, &raw); err != nil {
		t.Fatalf("saved file is invalid TOML: %v\n%s", err, text)
	}
	env, _ := raw["env"].(map[string]any)
	directive, ok := env["_"].(map[string]any)
	if !ok {
		t.Fatalf("env._ is not a table: %#v\n%s", env["_"], text)
	}
	fileMap, ok := directive["file"].(map[string]any)
	if !ok || fileMap["path"] != "~/.config/mise/.env.json" || fileMap["redact"] != true {
		t.Fatalf("env._.file was not preserved: %#v", directive)
	}
	settings, _ := raw["settings"].(map[string]any)
	tools, ok := settings["disable_tools"].([]any)
	if !ok || len(tools) != 2 {
		t.Fatalf("disable_tools array was not preserved: %#v", settings["disable_tools"])
	}
	if settings["jobs"] != int64(6) {
		t.Fatalf("new setting missing: %#v", settings)
	}
	if env["SBX_NO_TELEMETRY"] != "0" {
		t.Fatalf("scalar env edit missing: %#v", env)
	}
}

func TestComplexValuesSurviveJSONRoundTripAndMissingFlag(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.d", "settings.toml")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	input := `[env]
_.file = { path = "~/.config/mise/.env.json", redact = true }
`
	if err := os.WriteFile(path, []byte(input), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := NewMiseConfigRepository(dir).LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	blob, err := json.Marshal(file)
	if err != nil {
		t.Fatal(err)
	}
	var fromJS File
	if err := json.Unmarshal(blob, &fromJS); err != nil {
		t.Fatal(err)
	}
	if len(fromJS.Env) != 1 || !fromJS.Env[0].Complex {
		t.Fatalf("complex flag lost in JSON: %+v", fromJS.Env)
	}
	// Simulate an old/stale frontend that drops the complex flag and sends a
	// flattened value: the backend must still preserve the raw table.
	fromJS.Env[0].Complex = false
	fromJS.Env[0].Value = "map[file:map[path:~/.config/mise/.env.json redact:true]]"
	if _, err := NewMiseConfigRepository(dir).SaveFile(fromJS); err != nil {
		t.Fatal(err)
	}
	raw := map[string]any{}
	content, _ := os.ReadFile(path)
	if _, err := toml.Decode(string(content), &raw); err != nil {
		t.Fatal(err)
	}
	env, _ := raw["env"].(map[string]any)
	if _, ok := env["_"].(map[string]any); !ok {
		t.Fatalf("complex env was flattened on save:\n%s", content)
	}
}

func TestLegacyFlattenedMapIsHealedOnSave(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.d", "settings.toml")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	input := `[env]
SBX_NO_TELEMETRY = "1"
_ = "map[file:map[path:~/.config/mise/.env.json redact:true]]"
`
	if err := os.WriteFile(path, []byte(input), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := NewMiseConfigRepository(dir).LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range file.Env {
		if item.Key == "_" && (!item.Complex || !strings.Contains(item.Value, "path =")) {
			t.Fatalf("legacy map was not presented as complex: %+v", item)
		}
	}
	if _, err := NewMiseConfigRepository(dir).SaveFile(file); err != nil {
		t.Fatal(err)
	}
	raw := map[string]any{}
	content, _ := os.ReadFile(path)
	if _, err := toml.Decode(string(content), &raw); err != nil {
		t.Fatalf("healed file is invalid TOML: %v\n%s", err, content)
	}
	env, _ := raw["env"].(map[string]any)
	if _, ok := env["_"].(map[string]any); !ok {
		t.Fatalf("legacy map was not healed to table:\n%s", content)
	}
}

func TestLegacyFlattenedArrayIsHealed(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.d", "settings.toml")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	input := `[settings]
minimum_release_age_excludes = "tachograph, thought-keeper, portier, roughcast, crowsnest, steward"
pin = true
`
	if err := os.WriteFile(path, []byte(input), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := NewMiseConfigRepository(dir).LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range file.Settings {
		if item.Key == "minimum_release_age_excludes" && (!item.Complex || !strings.Contains(item.Value, "tachograph")) {
			t.Fatalf("legacy array was not shown as complex: %+v", item)
		}
	}
	if _, err := NewMiseConfigRepository(dir).SaveFile(file); err != nil {
		t.Fatal(err)
	}
	raw := map[string]any{}
	content, _ := os.ReadFile(path)
	if _, err := toml.Decode(string(content), &raw); err != nil {
		t.Fatalf("healed file invalid: %v\n%s", err, content)
	}
	settings, _ := raw["settings"].(map[string]any)
	arr, ok := settings["minimum_release_age_excludes"].([]any)
	if !ok || len(arr) != 6 {
		t.Fatalf("array was not healed: %#v\n%s", settings["minimum_release_age_excludes"], content)
	}
	if settings["pin"] != true {
		t.Fatalf("bool setting lost: %#v", settings["pin"])
	}
}

func TestLegacyFlattenedArrayHealsOnList(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.d", "settings.toml")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	input := `[settings]
minimum_release_age_excludes = "tachograph, steward"
pin = true
`
	if err := os.WriteFile(path, []byte(input), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewMiseConfigRepository(dir).ListFiles(); err != nil {
		t.Fatal(err)
	}
	raw := map[string]any{}
	content, _ := os.ReadFile(path)
	if _, err := toml.Decode(string(content), &raw); err != nil {
		t.Fatalf("healed file invalid: %v\n%s", err, content)
	}
	settings, _ := raw["settings"].(map[string]any)
	arr, ok := settings["minimum_release_age_excludes"].([]any)
	if !ok || len(arr) != 2 || settings["pin"] != true {
		t.Fatalf("legacy array was not healed on list:\n%s", content)
	}
	want := `[settings]
minimum_release_age_excludes = ["tachograph", "steward"]
pin = true
`
	if string(content) != want {
		t.Fatalf("healed file formatting:\nwant:\n%s\ngot:\n%s", want, content)
	}
}

func TestSaveCreatesAndEditsStructuredSettings(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	repo := NewMiseConfigRepository(dir)
	file := File{
		Path: path,
		Settings: []Setting{
			{Key: "env_cache", Value: "true", Kind: "bool"},
			{Key: "minimum_release_age_excludes", Value: `["tachograph", "steward"]`, Kind: "array"},
			{Key: "sops", Value: `{ age_key_file = "~/.config/mise/age.txt", rops = false }`, Kind: "object"},
		},
	}
	saved, err := repo.SaveFile(file)
	if err != nil {
		t.Fatal(err)
	}
	raw := map[string]any{}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := toml.Decode(string(content), &raw); err != nil {
		t.Fatalf("saved file invalid: %v\n%s", err, content)
	}
	settings, _ := raw["settings"].(map[string]any)
	excludes, ok := settings["minimum_release_age_excludes"].([]any)
	if !ok || len(excludes) != 2 || excludes[0] != "tachograph" || excludes[1] != "steward" {
		t.Fatalf("array setting not written as array: %#v\n%s", settings["minimum_release_age_excludes"], content)
	}
	sops, ok := settings["sops"].(map[string]any)
	if !ok || sops["age_key_file"] != "~/.config/mise/age.txt" || sops["rops"] != false {
		t.Fatalf("object setting not written as table: %#v\n%s", settings["sops"], content)
	}
	kinds := map[string]Setting{}
	for _, item := range saved.Settings {
		kinds[item.Key] = item
	}
	if kinds["minimum_release_age_excludes"].Kind != "array" || kinds["sops"].Kind != "object" {
		t.Fatalf("structured kinds not presented: %+v", saved.Settings)
	}

	// Edit existing structured values through the same boundary.
	for i := range saved.Settings {
		switch saved.Settings[i].Key {
		case "minimum_release_age_excludes":
			saved.Settings[i].Value = `["tachograph", "steward", "thought-keeper"]`
		case "sops":
			saved.Settings[i].Value = `{ age_key_file = "~/.config/mise/age2.txt", rops = true }`
		}
	}
	if _, err := repo.SaveFile(saved); err != nil {
		t.Fatal(err)
	}
	raw = map[string]any{}
	content, _ = os.ReadFile(path)
	if _, err := toml.Decode(string(content), &raw); err != nil {
		t.Fatalf("edited file invalid: %v\n%s", err, content)
	}
	settings, _ = raw["settings"].(map[string]any)
	excludes, ok = settings["minimum_release_age_excludes"].([]any)
	if !ok || len(excludes) != 3 || excludes[2] != "thought-keeper" {
		t.Fatalf("edited array not written: %#v\n%s", settings["minimum_release_age_excludes"], content)
	}
	sops, ok = settings["sops"].(map[string]any)
	if !ok || sops["age_key_file"] != "~/.config/mise/age2.txt" || sops["rops"] != true {
		t.Fatalf("edited object not written: %#v\n%s", settings["sops"], content)
	}
}

func TestStructuredSettingsRejectWrongValueType(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	repo := NewMiseConfigRepository(dir)
	cases := []Setting{
		{Key: "arr", Value: `"not an array"`, Kind: "array"},
		{Key: "obj", Value: `[1, 2]`, Kind: "object"},
		{Key: "bad", Value: `["unterminated"`, Kind: "array"},
	}
	for _, item := range cases {
		_, err := repo.SaveFile(File{Path: path, Settings: []Setting{item}})
		if err == nil {
			t.Fatalf("expected rejection for %+v", item)
		}
	}
}

func TestSavedTOMLIsUnindentedWithBlankLinesBeforeTables(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	input := `[env]
GOMEMLIMIT = "1GiB"

[settings]
pin = true
[settings.sops]
age_key_file = "~/.config/mise/age.txt"
rops = false

[tool_alias]
auth-deck = "go:github.com/TheFranconianCoder/auth-deck/cmd/auth-deck"
`
	if err := os.WriteFile(path, []byte(input), 0o600); err != nil {
		t.Fatal(err)
	}
	repo := NewMiseConfigRepository(dir)
	file, err := repo.LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	file.Env = append(file.Env, KeyValue{Key: "SBX_NO_TELEMETRY", Value: "1"})
	if _, err := repo.SaveFile(file); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := `[env]
GOMEMLIMIT = "1GiB"
SBX_NO_TELEMETRY = "1"

[settings]
pin = true

[settings.sops]
age_key_file = "~/.config/mise/age.txt"
rops = false

[tool_alias]
auth-deck = "go:github.com/TheFranconianCoder/auth-deck/cmd/auth-deck"
`
	if string(content) != want {
		t.Fatalf("saved TOML formatting:\nwant:\n%s\ngot:\n%s", want, content)
	}
}

func TestDottedSettingKeysExpandToMiseTables(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	input := "[settings]\n\"github.credential_command\" = 'gh auth token --hostname \"$MISE_CREDENTIAL_HOST\"'\n"
	if err := os.WriteFile(path, []byte(input), 0o600); err != nil {
		t.Fatal(err)
	}
	files, err := NewMiseConfigRepository(dir).ListFiles()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Fatalf("files = %+v", files)
	}
	blob, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(blob)
	if strings.Contains(text, `"github.credential_command"`) {
		t.Fatalf("quoted dotted setting was not normalized:\n%s", text)
	}
	raw := map[string]any{}
	if _, err := toml.Decode(text, &raw); err != nil {
		t.Fatalf("normalized file is invalid TOML: %v\n%s", err, text)
	}
	settings, _ := raw["settings"].(map[string]any)
	github, ok := settings["github"].(map[string]any)
	if !ok || github["credential_command"] != `gh auth token --hostname "$MISE_CREDENTIAL_HOST"` {
		t.Fatalf("nested github setting missing: %#v\n%s", settings, text)
	}
	found := false
	for _, item := range files[0].Settings {
		if item.Key == "github" && item.Complex && strings.Contains(item.Value, "credential_command") {
			found = true
		}
	}
	if !found {
		t.Fatalf("normalized setting not presented as editable object: %+v", files[0].Settings)
	}
}

func TestSaveExpandsDottedSettingKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	repo := NewMiseConfigRepository(dir)
	want := `gh auth token --hostname "$MISE_CREDENTIAL_HOST"`
	file := File{
		Path: path,
		Settings: []Setting{{
			Key:   "github.credential_command",
			Value: want,
			Kind:  "string",
		}},
	}
	if _, err := repo.SaveFile(file); err != nil {
		t.Fatal(err)
	}
	blob, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(blob)
	if strings.Contains(text, `"github.credential_command"`) {
		t.Fatalf("dotted setting was quoted:\n%s", text)
	}
	raw := map[string]any{}
	if _, err := toml.Decode(text, &raw); err != nil {
		t.Fatalf("saved file is invalid TOML: %v\n%s", err, text)
	}
	settings, _ := raw["settings"].(map[string]any)
	github, ok := settings["github"].(map[string]any)
	if !ok || github["credential_command"] != want {
		t.Fatalf("nested github setting missing: %#v\n%s", settings, text)
	}
}
