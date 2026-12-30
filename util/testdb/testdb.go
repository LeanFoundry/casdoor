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

// Package testdb gives each test its own empty database.
package testdb

import (
	"database/sql"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/LeanFoundry/door/util"
	_ "github.com/lib/pq"
)

// Use points the configuration to a new database, which is dropped after the test:
//   - doorTestPqlite, the path of the pqlite program: a pqlite server for this test
//   - doorTestPostgres, a DSN without dbname: a new database on that server
//   - neither: SQLite in a temporary directory
func Use(t *testing.T) {
	t.Helper()

	if program := os.Getenv("doorTestPqlite"); program != "" {
		t.Setenv("driverName", "postgres")
		t.Setenv("dbName", "door")
		t.Setenv("dataSourceName", startPqlite(t, program))
	} else if server := os.Getenv("doorTestPostgres"); server != "" {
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
		t.Setenv("dataSourceName", "file:"+filepath.Join(t.TempDir(), "door.db")+"?cache=shared&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	}
}

func startPqlite(t *testing.T, program string) string {
	t.Helper()

	dir := filepath.Join(t.TempDir(), "pqlite")
	if out, err := exec.Command(program, "initdb", "-D", dir).CombinedOutput(); err != nil {
		t.Fatalf("pqlite initdb: %v\n%s", err, out)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()

	server := exec.Command(program, "serve", "-D", dir, "-h", "127.0.0.1", "-p", fmt.Sprint(port))
	if err = server.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = server.Process.Kill()
		_ = server.Wait()
	})

	dataSourceName := fmt.Sprintf("user=postgres host=127.0.0.1 port=%d sslmode=disable dbname=door", port)
	db, err := sql.Open("postgres", dataSourceName)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for i := 0; i < 100; i++ {
		if err = db.Ping(); err == nil {
			return dataSourceName
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("pqlite did not start: %v", err)
	return ""
}
