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
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/xorm-io/xorm/contexts"
)

func addTestUsers(t *testing.T, names ...string) {
	t.Helper()
	for _, name := range names {
		_, err := ormer.Engine.Insert(&User{Owner: "org", Name: name, Id: "org/" + name})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func newTestPermission(name string, change func(p *Permission)) *Permission {
	p := &Permission{
		Owner: "org", Name: name, Users: []string{"org/alice"}, Resources: []string{"data1"}, Actions: []string{"Write"},
		ResourceType: "Custom", Effect: "Allow", IsEnabled: true, State: "Approved",
	}
	if change != nil {
		change(p)
	}
	return p
}

func assertPermissionEnforce(t *testing.T, step string, p *Permission, user string, want bool) {
	t.Helper()
	stored, err := GetPermission(p.GetId())
	if err != nil {
		t.Fatal(err)
	}
	got, err := Enforce(stored, []interface{}{user, "data1", "Write"})
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("%s: Enforce(%s) = %v, want %v", step, user, got, want)
	}
}

func countRules(t *testing.T, table string, permissionId string) int64 {
	t.Helper()
	count, err := ormer.Engine.Table(table).Where("v5 = ?", permissionId).Count()
	if err != nil {
		t.Fatal(err)
	}
	return count
}

func TestDisabledOrUnapprovedPermissionGrantsNothing(t *testing.T) {
	initTestDb(t)
	p := newTestPermission("p", nil)
	ok, err := AddPermission(p)
	mustDo(t, ok, err)
	assertPermissionEnforce(t, "enabled", p, "org/alice", true)

	p.IsEnabled = false
	ok, err = UpdatePermission(p.GetId(), p)
	mustDo(t, ok, err)
	assertPermissionEnforce(t, "disabled", p, "org/alice", false)
	if n := countRules(t, "permission_rule", p.GetId()); n != 0 {
		t.Errorf("disabled: %d rules are still stored", n)
	}

	p.IsEnabled, p.State = true, "Pending"
	ok, err = UpdatePermission(p.GetId(), p)
	mustDo(t, ok, err)
	assertPermissionEnforce(t, "pending", p, "org/alice", false)

	p.State = "Approved"
	ok, err = UpdatePermission(p.GetId(), p)
	mustDo(t, ok, err)
	assertPermissionEnforce(t, "approved again", p, "org/alice", true)

	// rules that an earlier version left in the table
	_, err = ormer.Engine.Exec("update permission set is_enabled = ? where name = ?", false, "p")
	if err != nil {
		t.Fatal(err)
	}
	assertPermissionEnforce(t, "disabled with stored rules", p, "org/alice", false)
}

func TestExpiredPermissionWorksAgainWhenExtended(t *testing.T) {
	initTestDb(t)
	p := newTestPermission("p", func(p *Permission) { p.ExpireTime = "2000-01-01T00:00:00Z" })
	ok, err := AddPermission(p)
	mustDo(t, ok, err)
	if err = ExpirePermissions(); err != nil {
		t.Fatal(err)
	}
	assertPermissionEnforce(t, "expired", p, "org/alice", false)

	p.ExpireTime, p.IsEnabled = "", true
	ok, err = UpdatePermission(p.GetId(), p)
	mustDo(t, ok, err)
	assertPermissionEnforce(t, "extended", p, "org/alice", true)
}

func TestDeletePermissionByNameRemovesItsRules(t *testing.T) {
	initTestDb(t)
	ok, err := AddPermission(newTestPermission("p", nil))
	mustDo(t, ok, err)
	ok, err = DeletePermission(&Permission{Owner: "org", Name: "p"})
	mustDo(t, ok, err)
	if n := countRules(t, "permission_rule", "org/p"); n != 0 {
		t.Errorf("%d rules of the deleted permission are still stored", n)
	}
}

func TestUpdatePermissionsSavesNothingWhenOneItemIsInvalid(t *testing.T) {
	initTestDb(t)
	p1 := newTestPermission("p1", nil)
	p2 := newTestPermission("p2", nil)
	ok, err := AddPermission(p1)
	mustDo(t, ok, err)
	ok, err = AddPermission(p2)
	mustDo(t, ok, err)

	p1.Users = []string{"org/bob"}
	p2.ResourceType, p2.Model = "Application", "org/missing"
	if _, err = UpdatePermissions([]*Permission{p1, p2}); err == nil {
		t.Fatal("the unknown model was accepted")
	}

	stored, err := GetPermission("org/p1")
	if err != nil {
		t.Fatal(err)
	}
	if stored.Users[0] != "org/alice" {
		t.Errorf("p1 was saved although the request failed: %v", stored.Users)
	}

	p2.ResourceType, p2.Model = "Custom", ""
	ok, err = UpdatePermissions([]*Permission{p1, p2})
	mustDo(t, ok, err)
	assertPermissionEnforce(t, "after update", p1, "org/bob", true)
	assertPermissionEnforce(t, "after update", p1, "org/alice", false)
}

func TestDisabledRoleGrantsNothing(t *testing.T) {
	initTestDb(t)
	addTestUsers(t, "alice", "bob")
	editors := &Role{Owner: "org", Name: "editors", Users: []string{"org/alice"}, IsEnabled: true}
	staff := &Role{Owner: "org", Name: "staff", Users: []string{"org/bob"}, Roles: []string{"org/editors"}, IsEnabled: true}
	ok, err := AddRole(editors)
	mustDo(t, ok, err)
	ok, err = AddRole(staff)
	mustDo(t, ok, err)
	p := newTestPermission("p", func(p *Permission) { p.Users, p.Roles = nil, []string{"org/staff"} })
	ok, err = AddPermission(p)
	mustDo(t, ok, err)
	assertPermissionEnforce(t, "enabled sub role", p, "org/alice", true)
	assertPermissionEnforce(t, "enabled", p, "org/bob", true)

	editors.IsEnabled = false
	ok, err = UpdateRole("org/editors", editors, true, "en")
	mustDo(t, ok, err)
	assertPermissionEnforce(t, "disabled sub role", p, "org/alice", false)
	assertPermissionEnforce(t, "enabled parent", p, "org/bob", true)
	roles, err := getRolesByUser("org/alice")
	if err != nil {
		t.Fatal(err)
	}
	if len(roles) != 0 {
		t.Errorf("alice still has %d roles through a disabled role", len(roles))
	}

	staff.IsEnabled = false
	ok, err = UpdateRole("org/staff", staff, true, "en")
	mustDo(t, ok, err)
	assertPermissionEnforce(t, "disabled", p, "org/bob", false)
}

func TestNestedRolesAreAllResolved(t *testing.T) {
	initTestDb(t)
	addTestUsers(t, "alice")
	// the roles are listed newest first, which used to lose the middle one
	for _, role := range []*Role{
		{Owner: "org", Name: "t", CreatedTime: "1", Users: []string{"org/alice"}, IsEnabled: true},
		{Owner: "org", Name: "b", CreatedTime: "2", Roles: []string{"org/t"}, IsEnabled: true},
		{Owner: "org", Name: "a", CreatedTime: "3", Roles: []string{"org/b"}, IsEnabled: true},
	} {
		ok, err := AddRole(role)
		mustDo(t, ok, err)
	}

	roles, err := getRolesByUser("org/alice")
	if err != nil {
		t.Fatal(err)
	}
	if len(roles) != 3 {
		t.Errorf("got %d roles, want a, b and t", len(roles))
	}
}

func TestDeletedRoleLeavesItsParents(t *testing.T) {
	initTestDb(t)
	temp := &Role{Owner: "org", Name: "temp", IsEnabled: true}
	ok, err := AddRole(temp)
	mustDo(t, ok, err)
	ok, err = AddRole(&Role{Owner: "org", Name: "admins", Roles: []string{"org/temp"}, IsEnabled: true})
	mustDo(t, ok, err)
	ok, err = DeleteRole(temp)
	mustDo(t, ok, err)

	admins, err := GetRole("org/admins")
	if err != nil {
		t.Fatal(err)
	}
	if len(admins.Roles) != 0 {
		t.Errorf("admins still contains %v", admins.Roles)
	}
}

func TestBuiltInModelHonoursDeny(t *testing.T) {
	initTestDb(t)
	allow := newTestPermission("allow", func(p *Permission) { p.Users = []string{"org/alice", "org/bob"} })
	deny := newTestPermission("deny", func(p *Permission) { p.Users, p.Effect = []string{"org/bob"}, "Deny" })
	ok, err := AddPermission(allow)
	mustDo(t, ok, err)
	ok, err = AddPermission(deny)
	mustDo(t, ok, err)

	for user, want := range map[string]bool{"org/alice": true, "org/bob": false} {
		got, err := Enforce(allow, []interface{}{user, "data1", "Write"}, allow.GetId(), deny.GetId())
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("Enforce(%s) = %v, want %v", user, got, want)
		}
	}
}

func setAppPermissions(t *testing.T, permissions ...*Permission) {
	t.Helper()
	_, err := ormer.Engine.Exec("delete from permission where owner = ?", "org")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range permissions {
		p.ResourceType, p.Resources = "Application", []string{"app1"}
		ok, err := AddPermission(p)
		mustDo(t, ok, err)
	}
}

func assertLogin(t *testing.T, step string, user string, want bool) {
	t.Helper()
	got, err := CheckLoginPermission(user, &Application{Owner: "admin", Name: "app1", Organization: "org"})
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("%s: CheckLoginPermission(%s) = %v, want %v", step, user, got, want)
	}
}

func TestLoginPermissionLooksAtTheAction(t *testing.T) {
	initTestDb(t)
	addTestUsers(t, "alice", "bob")
	_, err := ormer.Engine.Insert(&User{Owner: "org", Name: "boss", Id: "org/boss", IsAdmin: true})
	if err != nil {
		t.Fatal(err)
	}
	actions := func(name string, effect string, action string, user string) *Permission {
		return newTestPermission(name, func(p *Permission) { p.Effect, p.Actions, p.Users = effect, []string{action}, []string{user} })
	}

	setAppPermissions(t, actions("p", "Allow", "Write", "org/alice"))
	assertLogin(t, "allow Write", "org/bob", false)
	assertLogin(t, "allow Write", "org/alice", false)
	assertLogin(t, "allow Write, org admin", "org/boss", true)
	assertLogin(t, "allow Write, global admin", "built-in/admin", true)

	setAppPermissions(t, actions("p", "Allow", "Read", "org/alice"))
	assertLogin(t, "allow Read", "org/alice", true)
	assertLogin(t, "allow Read", "org/bob", false)

	setAppPermissions(t, actions("p", "Allow", "Read", "org/*"))
	assertLogin(t, "allow Read to all users", "org/bob", true)

	setAppPermissions(t, actions("p", "Allow", "Read", "org/alice"), actions("d", "Deny", "Write", "org/bob"))
	assertLogin(t, "a Deny about another action keeps deny-by-default", "org/bob", false)

	setAppPermissions(t, actions("p", "Deny", "Write", "org/bob"))
	assertLogin(t, "deny Write", "org/bob", true)

	setAppPermissions(t, actions("p", "Deny", "Read", "org/bob"))
	assertLogin(t, "deny Read", "org/bob", false)

	ok, err := AddRole(&Role{Owner: "org", Name: "staff", Users: []string{"org/alice"}, IsEnabled: true})
	mustDo(t, ok, err)
	anyRole := newTestPermission("p", func(p *Permission) { p.Actions, p.Users, p.Roles = []string{"Read"}, nil, []string{"*"} })
	setAppPermissions(t, anyRole)
	assertLogin(t, "any role", "org/alice", true)
	assertLogin(t, "any role", "org/bob", false)
}

func TestApiDenyIsLimitedToItsActions(t *testing.T) {
	initTestDb(t)
	addTestUsers(t, "bob")
	for name, action := range map[string]string{"allow": "GET", "deny": "POST"} {
		effect := map[string]string{"allow": "Allow", "deny": "Deny"}[name]
		ok, err := AddPermission(newTestPermission(name, func(p *Permission) {
			p.ResourceType, p.Resources, p.Actions, p.Effect, p.Users = "API", []string{"get-users"}, []string{action}, effect, []string{"org/bob"}
		}))
		mustDo(t, ok, err)
	}

	for method, want := range map[string]bool{"GET": true, "POST": false} {
		got, err := CheckApiPermission("org/bob", "org", "/api/get-users", method)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("CheckApiPermission(%s) = %v, want %v", method, got, want)
		}
	}

}

func TestPermissionWithoutStateStaysActive(t *testing.T) {
	initTestDb(t)
	allow := newTestPermission("allow", func(p *Permission) { p.State = "" })
	ok, err := AddPermission(allow)
	mustDo(t, ok, err)
	assertPermissionEnforce(t, "allow without state", allow, "org/alice", true)

	deny := newTestPermission("deny", func(p *Permission) { p.State, p.Effect = "", "Deny" })
	ok, err = AddPermission(deny)
	mustDo(t, ok, err)
	got, err := Enforce(allow, []interface{}{"org/alice", "data1", "Write"}, allow.GetId(), deny.GetId())
	if err != nil {
		t.Fatal(err)
	}
	if got {
		t.Error("a Deny without state no longer denies")
	}
}

func TestLoginPermissionLeavesImpliedActionsToTheModel(t *testing.T) {
	initTestDb(t)
	addTestUsers(t, "alice", "bob")
	ok, err := AddModel(&Model{Owner: "org", Name: "m", ModelText: `[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = g(r.sub, p.sub) && r.obj == p.obj && (r.act == p.act || p.act == "Admin")`})
	mustDo(t, ok, err)

	setAppPermissions(t, newTestPermission("p", func(p *Permission) { p.Actions, p.Model = []string{"Admin"}, "org/m" }))
	assertLogin(t, "Admin implies Read", "org/alice", true)
	assertLogin(t, "Admin implies Read", "org/bob", false)

	ok, err = AddPermission(newTestPermission("api", func(p *Permission) {
		p.ResourceType, p.Resources, p.Actions, p.Model = "API", []string{"get-users"}, []string{"Admin"}, "org/m"
	}))
	mustDo(t, ok, err)
	got, err := CheckApiPermission("org/alice", "org", "/api/get-users", "GET")
	if err != nil {
		t.Fatal(err)
	}
	if !got {
		t.Error("Admin doesn't imply GET")
	}
}

func TestUpdatePermissionsKeepsTheLastOfTwoCopies(t *testing.T) {
	initTestDb(t)
	p := newTestPermission("p", func(p *Permission) { p.Users = []string{"org/alice", "org/bob"} })
	ok, err := AddPermission(p)
	mustDo(t, ok, err)

	first, last := *p, *p
	last.Users = []string{"org/alice"}
	ok, err = UpdatePermissions([]*Permission{&first, &last})
	mustDo(t, ok, err)
	assertPermissionEnforce(t, "removed by the last copy", p, "org/bob", false)
}

func TestRepeatedSavesKeepOneRulePerValue(t *testing.T) {
	for _, resource := range []string{" data1", "a,b", `x"y`} {
		initTestDb(t)
		p := newTestPermission("p", func(p *Permission) { p.Resources = []string{resource} })
		ok, err := AddPermission(p)
		mustDo(t, ok, err)
		for i := 0; i < 2; i++ {
			ok, err = UpdatePermission(p.GetId(), p)
			mustDo(t, ok, err)
		}
		if n := countRules(t, "permission_rule", p.GetId()); n != 1 {
			t.Errorf("resource %q: %d rules are stored, want 1", resource, n)
		}

		p.IsEnabled = false
		ok, err = UpdatePermission(p.GetId(), p)
		mustDo(t, ok, err)
		if n := countRules(t, "permission_rule", p.GetId()); n != 0 {
			t.Errorf("resource %q: %d rules are left after disabling", resource, n)
		}
	}
}

type permissionReads struct{ count int }

func (r *permissionReads) BeforeProcess(c *contexts.ContextHook) (context.Context, error) {
	sql := strings.NewReplacer("`", "", `"`, "").Replace(c.SQL)
	if strings.HasPrefix(sql, "SELECT") && strings.Contains(sql+" ", "FROM permission ") {
		r.count++
	}
	return c.Ctx, nil
}

func (r *permissionReads) AfterProcess(c *contexts.ContextHook) error { return nil }

func TestDecisionLoadsEachPermissionOnce(t *testing.T) {
	initTestDb(t)
	p1, p2 := newTestPermission("p1", nil), newTestPermission("p2", nil)
	ok, err := AddPermission(p1)
	mustDo(t, ok, err)
	ok, err = AddPermission(p2)
	mustDo(t, ok, err)

	reads := &permissionReads{}
	ormer.Engine.AddHook(reads)
	if _, err = Enforce(p1, []interface{}{"org/alice", "data1", "Write"}, p1.GetId(), p2.GetId()); err != nil {
		t.Fatal(err)
	}
	if reads.count != 2 {
		t.Errorf("2 permissions were read %d times", reads.count)
	}
}

func TestParallelSavesLeaveTheRulesOfTheStoredPermission(t *testing.T) {
	initTestDb(t)
	p := newTestPermission("p", nil)
	ok, err := AddPermission(p)
	mustDo(t, ok, err)

	users := []string{"org/bob", "org/carol", "org/dave"}
	for round := 0; round < 15; round++ {
		var wg sync.WaitGroup
		for _, user := range users {
			wg.Add(1)
			go func() {
				defer wg.Done()
				permission := *p
				permission.Users = []string{user}
				if _, err := UpdatePermission("org/p", &permission); err != nil {
					t.Error(err)
				}
			}()
		}
		wg.Wait()

		stored, err := GetPermission("org/p")
		if err != nil {
			t.Fatal(err)
		}
		for _, user := range users {
			assertPermissionEnforce(t, "parallel saves", p, user, user == stored.Users[0])
		}
		if count := countRules(t, "permission_rule", "org/p"); count != 1 {
			t.Errorf("round %d: %d rules are stored, want 1", round, count)
		}
	}
}

func TestRenameOrganizationKeepsTheAdapterOfItsPermissions(t *testing.T) {
	initTestDb(t)
	addTestOrganization(t, "org")
	addSameDbAdapter(t, "org", "a", "org_rules")
	ok, err := AddPermissionWithCheck(newTestPermission("p", func(p *Permission) { p.Adapter = "org/a" }))
	mustDo(t, ok, err)

	organization, err := getOrganization("admin", "org")
	if err != nil {
		t.Fatal(err)
	}
	organization.Name = "org2"
	ok, err = UpdateOrganization("admin/org", organization, true, "en")
	mustDo(t, ok, err)

	renamed := newTestPermission("p", func(p *Permission) { p.Owner = "org2" })
	assertPermissionEnforce(t, "renamed organization", renamed, "org2/alice", true)
	assertPermissionEnforce(t, "renamed organization", renamed, "org/alice", false)
	if oldCount, count := countRules(t, "org_rules", "org/p"), countRules(t, "org_rules", "org2/p"); oldCount != 0 || count != 1 {
		t.Errorf("rules of the old name: %d, of the new one: %d, want 0 and 1", oldCount, count)
	}
}
