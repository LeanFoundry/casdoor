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
	"path/filepath"
	"strings"
	"testing"
)

func mustDo(t *testing.T, _ bool, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func addSameDbAdapter(t *testing.T, owner string, name string, table string) *Adapter {
	t.Helper()
	adapter := &Adapter{Owner: owner, Name: name, Table: table, UseSameDb: true}
	ok, err := AddAdapter(adapter)
	mustDo(t, ok, err)
	return adapter
}

func TestPermissionUsesTheSelectedAdapter(t *testing.T) {
	initTestDb(t)
	addSameDbAdapter(t, "org", "my-rules", "my_rules")
	p := newTestPermission("p", func(p *Permission) { p.Adapter = "org/my-rules" })
	ok, err := AddPermissionWithCheck(p)
	mustDo(t, ok, err)
	if n := countRules(t, "my_rules", p.GetId()); n != 1 {
		t.Errorf("my_rules holds %d rules, want 1", n)
	}
	assertPermissionEnforce(t, "selected adapter", p, "org/alice", true)

	addSameDbAdapter(t, "other", "theirs", "their_rules")
	for _, adapter := range []string{"org/missing", "other/theirs"} {
		_, err = AddPermissionWithCheck(newTestPermission("q", func(p *Permission) { p.Adapter = adapter }))
		if err == nil {
			t.Errorf("the adapter %s was accepted", adapter)
		}
	}

	adapter, err := GetAdapter("org/my-rules")
	if err != nil {
		t.Fatal(err)
	}
	adapter.Name = "renamed"
	ok, err = UpdateAdapter("org/my-rules", adapter)
	mustDo(t, ok, err)
	stored, err := GetPermission(p.GetId())
	if err != nil {
		t.Fatal(err)
	}
	if stored.Adapter != "org/renamed" {
		t.Errorf("after the rename the permission names %q", stored.Adapter)
	}

	// the dropped table is created again for the next adapter that names it
	ok, err = DeleteAdapter(adapter)
	mustDo(t, ok, err)
	addSameDbAdapter(t, "org", "renamed", "my_rules")
	ok, err = UpdatePermission(p.GetId(), stored)
	mustDo(t, ok, err)
	if n := countRules(t, "my_rules", p.GetId()); n != 1 {
		t.Errorf("the new table holds %d rules, want 1", n)
	}
}

func TestPermissionWithRulesInTheDefaultTableStillWorks(t *testing.T) {
	initTestDb(t)
	p := newTestPermission("p", nil)
	ok, err := AddPermission(p)
	mustDo(t, ok, err)
	// saved by a version that ignored the selected adapter
	addSameDbAdapter(t, "org", "my-rules", "my_rules")
	_, err = ormer.Engine.Exec("update permission set adapter = ? where name = ?", "org/my-rules", "p")
	if err != nil {
		t.Fatal(err)
	}
	assertPermissionEnforce(t, "rules not yet in the table", p, "org/alice", true)
	assertPermissionEnforce(t, "rules not yet in the table", p, "org/bob", false)
}

func TestPolicyTableSchemaIsSyncedOnce(t *testing.T) {
	initTestDb(t)
	p := newTestPermission("p", nil)
	ok, err := AddPermission(p)
	mustDo(t, ok, err)
	if err = ormer.Engine.DropTables("permission_rule"); err != nil {
		t.Fatal(err)
	}
	if _, err = Enforce(p, []interface{}{"org/alice", "data1", "Write"}); err == nil {
		t.Error("the check created the table again, so it reads the schema each time")
	}
}

func TestNewTableNameCannotBeTakenByAnotherOrganization(t *testing.T) {
	initTestDb(t)
	mine := addSameDbAdapter(t, "org1", "rules", "app_rules")
	if err := CheckSameDbAdapterTable(mine); err != nil {
		t.Error(err)
	}
	theirs := &Adapter{Owner: "org2", Name: "rules", Table: "App_Rules", UseSameDb: true}
	if err := CheckSameDbAdapterTable(theirs); err == nil {
		t.Error("org2 may name the table of org1")
	}
}

func TestAdaptersShareConnectionPools(t *testing.T) {
	initTestDb(t)
	sameDb := &Adapter{Owner: "org", Name: "a", Table: "a_rules", UseSameDb: true}
	if err := sameDb.InitAdapter(); err != nil {
		t.Fatal(err)
	}
	if sameDb.engine != ormer.Engine {
		t.Error("an adapter in the same database opened its own pool")
	}

	path := filepath.Join(t.TempDir(), "external.db")
	first := &Adapter{Owner: "built-in", Name: "b", Table: "b_rules", DatabaseType: "sqlite3", Host: path}
	second := *first
	if err := first.InitAdapter(); err != nil {
		t.Fatal(err)
	}
	if err := second.InitAdapter(); err != nil {
		t.Fatal(err)
	}
	if first.engine != second.engine {
		t.Error("each call opened a new pool to the external database")
	}
}

func TestCockroachDbAdapterUsesThePostgresDriver(t *testing.T) {
	initTestDb(t)
	adapter := &Adapter{Owner: "built-in", Name: "c", Table: "c_rules", DatabaseType: "CockroachDB", Host: "127.0.0.1", Port: 1, User: "u", Database: "d"}
	err := adapter.InitAdapter()
	if err == nil || strings.Contains(err.Error(), "driver") {
		t.Errorf("want a connection error, got %v", err)
	}
}

func TestPoliciesKeepTheirType(t *testing.T) {
	initTestDb(t)
	ok, err := AddModel(&Model{Owner: "org", Name: "m", ModelText: `[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act
p2 = sub, obj

[role_definition]
g = _, _
g2 = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = g(r.sub, p.sub) && g2(r.obj, p.obj) && r.act == p.act`})
	mustDo(t, ok, err)
	addSameDbAdapter(t, "org", "a", "e_rules")
	ok, err = AddEnforcer(&Enforcer{Owner: "org", Name: "e", Model: "org/m", Adapter: "org/a"})
	mustDo(t, ok, err)

	for ptype, policy := range map[string][]string{"p2": {"alice", "data1"}, "g2": {"data1", "group1"}} {
		ok, err = AddPolicy("org/e", ptype, policy)
		mustDo(t, ok, err)
		n, err := ormer.Engine.Table("e_rules").Where("ptype = ?", ptype).Count()
		if err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Errorf("%d rules of type %s are stored, want 1", n, ptype)
		}
		ok, err = RemovePolicy("org/e", ptype, policy)
		mustDo(t, ok, err)
	}
	if _, err = AddPolicy("org/e", "p3", []string{"alice", "data1"}); err == nil {
		t.Error("an unknown policy type was accepted")
	}
}

func TestSearchOnReservedAndNumberColumns(t *testing.T) {
	initTestDb(t)
	_, err := ormer.Engine.Insert(&Token{Owner: "admin", Name: "t1", User: "alice", ExpiresIn: 7200})
	if err != nil {
		t.Fatal(err)
	}
	for field, value := range map[string]string{"user": "alic", "expiresIn": "720"} {
		tokens := []*Token{}
		if err = GetSession("admin", -1, -1, field, value, "", "").Find(&tokens); err != nil {
			t.Errorf("%s: %v", field, err)
		} else if len(tokens) != 1 {
			t.Errorf("searching %s found %d tokens, want 1", field, len(tokens))
		}
	}
}

func TestAllObjectsOfRulesNotYetInTheSelectedTable(t *testing.T) {
	initTestDb(t)
	addTestUsers(t, "alice")
	ok, err := AddPermission(newTestPermission("p", nil))
	mustDo(t, ok, err)
	addSameDbAdapter(t, "org", "my-rules", "my_rules")
	// as stored by a version that ignored the selected adapter
	if _, err = ormer.Engine.Exec("update permission set adapter = ? where name = ?", "org/my-rules", "p"); err != nil {
		t.Fatal(err)
	}

	objects, err := GetAllObjects("org/alice")
	if err != nil {
		t.Fatal(err)
	}
	actions, err := GetAllActions("org/alice")
	if err != nil {
		t.Fatal(err)
	}
	if len(objects) != 1 || len(actions) != 1 {
		t.Errorf("got objects %v and actions %v, want data1 and Write", objects, actions)
	}
}
