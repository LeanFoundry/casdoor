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
	"os"
	"strings"
	"testing"
)

func TestEmailIndexSurvivesRestarts(t *testing.T) {
	if os.Getenv("casdoorTestPostgres") == "" {
		t.Skip("the index exists on Postgres only")
	}
	initTestDb(t)
	oid := func() string {
		rows, err := ormer.Engine.QueryString(`SELECT oid::text FROM pg_class WHERE relname = 'user_email_lower_pkey'`)
		if err != nil || len(rows) != 1 {
			t.Fatalf("index: %v, %v", rows, err)
		}
		return rows[0]["oid"]
	}

	first := oid()
	ormer.createTable()
	if second := oid(); second != first {
		t.Error("the next start built the index again")
	}

	if _, err := ormer.Engine.Exec("SET enable_seqscan = off"); err != nil {
		t.Fatal(err)
	}
	plan, err := ormer.Engine.QueryString(`EXPLAIN SELECT * FROM "user" WHERE lower(email) = 'a@example.com'`)
	if err != nil || !strings.Contains(plan[0]["QUERY PLAN"]+plan[1]["QUERY PLAN"], "user_email_lower_pkey") {
		t.Errorf("the lookup does not use the index: %v, %v", plan, err)
	}
}
