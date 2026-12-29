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

	"github.com/casdoor/casdoor/util"
)

// initTestDb gives the test an empty, initialized database: SQLite in a temporary directory, or a new
// database on the server that casdoorTestPostgres names (a DSN without dbname).
func initTestDb(t *testing.T) {
	t.Helper()

	if server := os.Getenv("casdoorTestPostgres"); server != "" {
		dbName := "test_" + util.GetRandomName() + util.GetRandomName()
		t.Setenv("driverName", "postgres")
		t.Setenv("dbName", dbName)
		t.Setenv("dataSourceName", fmt.Sprintf("%s dbname=%s", server, dbName))
		t.Cleanup(func() {
			db, err := sql.Open("postgres", server+" dbname=postgres")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if _, err = db.Exec(fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE)", dbName)); err != nil {
				t.Error(err)
			}
		})
	} else {
		t.Setenv("driverName", "sqlite")
		t.Setenv("dataSourceName", "file:"+filepath.Join(t.TempDir(), "casdoor.db")+"?cache=shared&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	}

	InitConfig()
	InitDb()
	InitUserManager()
}
