package export

import "testing"

func TestMigrationsHaveValidBeforeVersions(t *testing.T) {
	for _, m := range migrations {
		if m.Before == "" {
			t.Errorf("migration %q has empty Before; stamp it with the release version", m.Summary)
			continue
		}
		if _, _, _, err := parseVersion(m.Before); err != nil {
			t.Errorf("migration %q has invalid Before %q: %v", m.Summary, m.Before, err)
		}
	}
}
