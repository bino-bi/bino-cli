package plugin

import (
	"testing"

	"bino.bi/bino/internal/report/config"
)

func TestEnvMapHasNoDataToken(t *testing.T) {
	t.Setenv(config.RefusedVar, "tok-plugin")
	t.Setenv("BINO_TEST_OTHER", "kept")
	m := envMap()
	if _, ok := m[config.RefusedVar]; ok {
		t.Error("plugins get the data gateway token")
	}
	if m["BINO_TEST_OTHER"] != "kept" {
		t.Error("other variables are lost")
	}
}

func TestEnvMapHasNoCustomTokenVar(t *testing.T) {
	const name = "BINO_TEST_GW_TOKEN_PLUGIN"
	config.ProtectVar(name)
	t.Setenv(name, "tok-plugin-custom")
	if _, ok := envMap()[name]; ok {
		t.Error("plugins get the [data] token variable")
	}
}
