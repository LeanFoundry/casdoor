// Copyright 2026 The Casdoor Authors. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package object

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestResolveLegacySqliteFile(t *testing.T) {
	for _, tt := range []struct {
		name  string
		files []string
		want  string
	}{
		{"new install", nil, "door.db"},
		{"existing install", []string{"casdoor.db"}, "casdoor.db"},
		{"both", []string{"casdoor.db", "door.db"}, "door.db"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, file := range tt.files {
				if err := os.WriteFile(filepath.Join(dir, file), nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			dsn, _, err := resolveLegacyDatabase("sqlite", "file:"+dir+"/door.db?cache=shared", "door")
			if err != nil {
				t.Fatal(err)
			}
			if want := "file:" + dir + "/" + tt.want + "?cache=shared"; dsn != want {
				t.Errorf("got %s, want %s", dsn, want)
			}
		})
	}
}

func TestExistingSqliteFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "casdoor.db")
	t.Setenv("existingSqliteFile", file)
	pqlite := "user=postgres host=/data/pqlite dbname=door"

	driverName, dsn := useExistingSqliteFile("postgres", pqlite)
	if driverName != "postgres" || dsn != pqlite {
		t.Errorf("no file: got %s, %s", driverName, dsn)
	}
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	driverName, dsn = useExistingSqliteFile("postgres", pqlite)
	if driverName != "sqlite" || dsn != "file:"+file+"?cache=shared&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)" {
		t.Errorf("file: got %s, %s", driverName, dsn)
	}
}

func TestResolveLegacyPostgresDatabase(t *testing.T) {
	server := os.Getenv("doorTestPostgres")
	if server == "" {
		t.Skip("doorTestPostgres is not set")
	}
	db, err := sql.Open("postgres", server+" dbname=postgres")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// the test needs a server that has neither database, it creates and drops both
	resolve := func(want string) {
		t.Helper()
		dsn, dbName, err := resolveLegacyDatabase("postgres", server+" dbname=door", "door")
		if err != nil {
			t.Fatal(err)
		}
		if dbName != want || dsn != fmt.Sprintf("%s dbname=%s", server, want) {
			t.Errorf("got %s, want %s", dbName, want)
		}
	}
	create := func(name string) {
		t.Helper()
		if _, err := db.Exec("CREATE DATABASE " + name); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _, _ = db.Exec("DROP DATABASE " + name + " WITH (FORCE)") })
	}

	resolve("door")
	create("casdoor")
	resolve("casdoor")
	create("door")
	resolve("door")
}

func TestLegacyVerificationCodeGrantType(t *testing.T) {
	initTestDb(t)

	legacy := "urn:casdoor:params:oauth:grant-type:verification-code"
	application := &Application{Owner: "admin", Name: "app-legacy", Organization: "built-in", ClientId: "legacy", GrantTypes: []string{"authorization_code", legacy}}
	if _, err := ormer.Engine.Insert(application); err != nil {
		t.Fatal(err)
	}

	stored, err := getApplication("admin", "app-legacy")
	if err != nil {
		t.Fatal(err)
	}
	if !IsGrantTypeValid(VerificationCodeGrantType, stored.GrantTypes) {
		t.Errorf("the stored grant types %v should allow %s", stored.GrantTypes, VerificationCodeGrantType)
	}

	for _, grantType := range []string{legacy, VerificationCodeGrantType} {
		res, err := GetOAuthToken(grantType, "legacy", "", "123456", "", "", "", "nobody@example.com", "", "localhost", "", "en", "", "", "", "127.0.0.1", "")
		if err != nil {
			t.Fatal(err)
		}
		if tokenError, ok := res.(*TokenError); ok && tokenError.Error == UnsupportedGrantType {
			t.Errorf("%s: %s", grantType, tokenError.ErrorDescription)
		}
	}
}

func TestMetricsKeepLegacyNames(t *testing.T) {
	LoginCounter.WithLabelValues("org", "app", "ok").Inc()
	families, err := MetricsGatherer.Gather()
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]float64{}
	for _, family := range families {
		if name := family.GetName(); name == "door_login_total" || name == "casdoor_login_total" {
			found[name] = family.GetMetric()[0].GetCounter().GetValue()
		}
	}
	if found["door_login_total"] == 0 || found["door_login_total"] != found["casdoor_login_total"] {
		t.Errorf("got %v, want the same count under both names", found)
	}
}
