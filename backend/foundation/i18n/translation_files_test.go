package i18n

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"gopkg.in/yaml.v3"
)

// Every translation file must be valid YAML: the loader only logs a warning for a file it
// cannot parse, and then every key of that file shows as its raw name in the UI.
func TestTranslationFilesAreValidYAML(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "translations", "*", "*.yaml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no translation files found (%v)", err)
	}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var v map[string]interface{}
		if err := yaml.Unmarshal(raw, &v); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
}

// Every message, error and common text must exist in all three languages: a text missing in
// one language shows as its raw key (for example ERR_FIELD_OUT_OF_RANGE) to users of that
// language. The en-US file is the reference; the other languages must have the same keys,
// and no keys en-US lacks.
func TestTranslationFilesHaveTheSameKeys(t *testing.T) {
	const reference = "en-US"
	languages := []string{"da-DK", "nb-NO"}
	files := []string{"messages.yaml", "errors.yaml", "common.yaml"}
	dir := filepath.Join("..", "..", "..", "translations")

	for _, file := range files {
		want := translationKeys(t, filepath.Join(dir, reference, file))
		if len(want) == 0 {
			t.Errorf("%s/%s: no keys found", reference, file)
			continue
		}
		for _, lang := range languages {
			got := translationKeys(t, filepath.Join(dir, lang, file))
			for _, key := range sortedKeys(want) {
				if !got[key] {
					t.Errorf("%s/%s: missing key %s", lang, file, key)
				}
			}
			for _, key := range sortedKeys(got) {
				if !want[key] {
					t.Errorf("%s/%s: extra key %s (not in %s)", lang, file, key, reference)
				}
			}
		}
	}
}

// translationKeys reads a translation file and returns every key path in it, nested keys
// joined with "." as the translation service does.
func translationKeys(t *testing.T, path string) map[string]bool {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var content map[string]interface{}
	if err := yaml.Unmarshal(raw, &content); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	keys := map[string]bool{}
	collectKeys("", content, keys)
	return keys
}

func collectKeys(prefix string, m map[string]interface{}, keys map[string]bool) {
	for key, value := range m {
		fullKey := key
		if prefix != "" {
			fullKey = prefix + "." + key
		}
		if nested, ok := value.(map[string]interface{}); ok {
			collectKeys(fullKey, nested, keys)
			continue
		}
		keys[fullKey] = true
	}
}

func sortedKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
