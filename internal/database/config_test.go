package database

import "testing"

func TestDatabaseConfig(t *testing.T) {
	settings := map[string]string{"PGHOST": "localhost", "PGPORT": "5432", "PGDATABASE": "news", "PGUSER": "student", "PGPASSWORD": "p@ss:/word", "PGSSLMODE": "disable"}
	for key, value := range settings {
		t.Setenv(key, value)
	}
	config, err := Config()
	if err != nil {
		t.Fatal(err)
	}
	if config.ConnConfig.Password != settings["PGPASSWORD"] || config.ConnConfig.Database != "news" {
		t.Fatal("connection settings changed")
	}
	for key, value := range settings {
		t.Setenv(key, "")
		if _, err := Config(); err == nil {
			t.Fatalf("missing %s accepted", key)
		}
		t.Setenv(key, value)
	}
}
