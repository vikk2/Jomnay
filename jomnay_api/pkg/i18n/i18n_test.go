package i18n

import (
	"gopkg.in/yaml.v3"
	"testing"
)

func TestAllLanguagesHaveSameKeys(t *testing.T) {
	en := loadKeys(t, "en.yaml")

	for _, name := range []string{"km.yaml", "zh.yaml"} {
		other := loadKeys(t, name)

		for key := range en {
			if _, ok := other[key]; !ok {
				t.Errorf("%s is missing key %q", name, key)
			}
		}

		for key := range other {
			if _, ok := en[key]; !ok {
				t.Errorf("%s has extra key %q (not in en.yaml)", name, key)
			}
		}
	}
}

func loadKeys(t *testing.T, name string) map[string]string {
	t.Helper()

	data, err := files.ReadFile("localize/" + name)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}

	var messages map[string]string
	if err := yaml.Unmarshal(data, &messages); err != nil {
		t.Fatalf("parse %s: %v", name, err)
	}

	return messages
}
