// Copyright 2021 The Casdoor Authors. All Rights Reserved.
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
	"fmt"
	"reflect"
	"strings"
	"sync"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/config"
	"github.com/casbin/casbin/v2/log"
	"github.com/casbin/casbin/v2/model"
	"github.com/casdoor/casdoor/conf"
	"github.com/casdoor/casdoor/util"
	xormadapter "github.com/casdoor/xorm-adapter/v3"
)

func getPermissionEnforcer(p *Permission, permissionIDs ...string) (*casbin.Enforcer, error) {
	enforcer, err := getStoredPermissionEnforcer(p, permissionIDs...)
	if err != nil {
		return nil, err
	}

	// we can rebuild group policies in memory
	if HasRoleDefinition(enforcer.GetModel()) {
		targetPermissions, err := getPermissionEnforcerTargets(p, permissionIDs...)
		if err != nil {
			return nil, err
		}

		err = loadRuntimeGroupingPolicies(enforcer, targetPermissions)
		if err != nil {
			return nil, err
		}
	}

	return enforcer, nil
}

// getStoredPermissionEnforcer returns an enforcer with the stored rules only, without the role and group ones
func getStoredPermissionEnforcer(p *Permission, permissionIDs ...string) (*casbin.Enforcer, error) {
	// Init an enforcer instance without specifying a model or adapter.
	// If you specify an adapter, it will load all policies, which is a
	// heavy process that can slow down the application.
	enforcer, err := casbin.NewEnforcer(&log.DefaultLogger{}, false)
	if err != nil {
		return nil, err
	}

	err = p.setEnforcerModel(enforcer)
	if err != nil {
		return nil, err
	}

	err = p.setEnforcerAdapter(enforcer)
	if err != nil {
		return nil, err
	}

	policyFilterV5 := []string{p.GetId()}
	if len(permissionIDs) != 0 {
		policyFilterV5 = permissionIDs
	}

	policyFilter := xormadapter.Filter{
		// Permission enforcers only persist p rules. Legacy g rows are rebuilt from roles at runtime.
		Ptype: []string{"p"},
		V5:    policyFilterV5,
	}

	err = enforcer.LoadFilteredPolicy(policyFilter)
	if err != nil {
		return nil, err
	}

	return enforcer, nil
}

// getUsableAdapter returns the adapter whose table holds the rules of the permission, or nil for the
// default table. The console stores the adapter as "owner/name".
func (p *Permission) getUsableAdapter() (*Adapter, error) {
	owner, name := p.Owner, p.Adapter
	if strings.Contains(name, "/") {
		owner, name = util.GetOwnerAndNameFromIdNoCheck(name)
	}
	if owner != p.Owner {
		return nil, nil
	}

	adapter, err := getAdapter(owner, name)
	if err != nil || adapter == nil || (!adapter.UseSameDb && !adapter.isBuiltIn()) {
		return nil, err
	}

	return adapter, nil
}

func checkPermissionAdapter(permission *Permission) error {
	if permission.Adapter == "" {
		return nil
	}

	adapter, err := permission.getUsableAdapter()
	if err != nil {
		return err
	}
	if adapter == nil {
		return fmt.Errorf("the adapter: %s of permission: %s is not found in its organization or does not use the same DB as Casdoor", permission.Adapter, permission.GetId())
	}

	return nil
}

func (p *Permission) setEnforcerAdapter(enforcer *casbin.Enforcer) error {
	tableName := "permission_rule"
	tableNamePrefix := conf.GetConfigString("tableNamePrefix")
	adapterObj, err := p.getUsableAdapter()
	if err != nil {
		return err
	}

	// an adapter's table is named without the prefix, like the enforcers read it
	if adapterObj != nil && adapterObj.Table != "" {
		tableName = adapterObj.Table
		tableNamePrefix = ""
	}

	adapter, err := getRuleAdapter(ormer.Engine, tableName, tableNamePrefix)
	if err != nil {
		return err
	}

	enforcer.SetAdapter(adapter)
	return nil
}

func (p *Permission) setEnforcerModel(enforcer *casbin.Enforcer) error {
	var permissionModel *Model
	var err error
	if p.Model != "" {
		permissionModel, err = GetModel(p.Model)
		if err != nil {
			return err
		}
	}

	// TODO: return error if permissionModel is nil.
	m := model.Model{}
	if permissionModel != nil {
		m, err = GetBuiltInModel(permissionModel.ModelText)
	} else {
		m, err = GetBuiltInModel("")
	}
	if err != nil {
		return err
	}

	err = enforcer.InitWithModelAndAdapter(m, nil)
	if err != nil {
		return err
	}
	return nil
}

func getPolicies(permission *Permission) [][]string {
	var policies [][]string

	permissionId := permission.GetId()
	domainExist := len(permission.Domains) > 0

	subjects := make([]string, 0, len(permission.Users)+len(permission.Groups)+len(permission.Roles))
	subjects = append(subjects, permission.Users...)
	for _, group := range permission.Groups {
		subjects = append(subjects, getPermissionGroupSubject(permission.Owner, group))
	}
	subjects = append(subjects, permission.Roles...)

	for _, subject := range subjects {
		for _, resource := range permission.Resources {
			for _, action := range permission.Actions {
				if domainExist {
					for _, domain := range permission.Domains {
						policies = append(policies, []string{subject, domain, resource, action, strings.ToLower(permission.Effect), permissionId})
					}
				} else {
					policies = append(policies, []string{subject, resource, action, strings.ToLower(permission.Effect), "", permissionId})
				}
			}
		}
	}

	return policies
}

func getPermissionGroupId(permissionOwner string, groupId string) string {
	if groupId == "*" {
		return util.GetId(permissionOwner, "*")
	}
	return groupId
}

func getPermissionGroupSubject(permissionOwner string, groupId string) string {
	return GetGroupWithPrefix(getPermissionGroupId(permissionOwner, groupId))
}

type permissionRoleResolver struct {
	rolesByOwner map[string][]*Role
	roleByID     map[string]*Role
}

func newPermissionRoleResolver() *permissionRoleResolver {
	return &permissionRoleResolver{
		rolesByOwner: map[string][]*Role{},
		roleByID:     map[string]*Role{},
	}
}

func (r *permissionRoleResolver) getRoles(owner string) ([]*Role, error) {
	if roles, ok := r.rolesByOwner[owner]; ok {
		return roles, nil
	}

	roles, err := getEnabledRoles(owner)
	if err != nil {
		return nil, err
	}

	r.rolesByOwner[owner] = roles
	for _, role := range roles {
		r.roleByID[role.GetId()] = role
	}

	return roles, nil
}

func (r *permissionRoleResolver) getRolesInRole(permissionOwner string, roleId string, visited map[string]struct{}) ([]*Role, error) {
	if roleId == "*" {
		roleId = util.GetId(permissionOwner, "*")
	}

	roleOwner, roleName, err := util.GetOwnerAndNameFromIdWithError(roleId)
	if err != nil {
		return []*Role{}, err
	}
	if roleName == "*" {
		roles, err := r.getRoles(roleOwner)
		if err != nil {
			return []*Role{}, err
		}

		return roles, nil
	}

	_, err = r.getRoles(roleOwner)
	if err != nil {
		return []*Role{}, err
	}

	role := r.roleByID[roleId]

	if role == nil {
		return []*Role{}, nil
	}
	visited[roleId] = struct{}{}

	roles := []*Role{role}
	for _, subRole := range role.Roles {
		if _, ok := visited[subRole]; !ok {
			subRoles, err := r.getRolesInRole(roleOwner, subRole, visited)
			if err != nil {
				return []*Role{}, err
			}

			roles = append(roles, subRoles...)
		}
	}

	return roles, nil
}

type permissionGroupResolver struct {
	groupsByOwner map[string][]*Group
	usersByGroup  map[string][]string
	policyLoaded  bool
}

func newPermissionGroupResolver() *permissionGroupResolver {
	return &permissionGroupResolver{
		groupsByOwner: map[string][]*Group{},
		usersByGroup:  map[string][]string{},
	}
}

func (r *permissionGroupResolver) getGroups(owner string) ([]*Group, error) {
	if groups, ok := r.groupsByOwner[owner]; ok {
		return groups, nil
	}

	groups, err := GetGroups(owner)
	if err != nil {
		return nil, err
	}

	r.groupsByOwner[owner] = groups
	return groups, nil
}

func (r *permissionGroupResolver) getUsersInGroup(permissionOwner string, groupId string) ([]string, error) {
	groupId = getPermissionGroupId(permissionOwner, groupId)
	if users, ok := r.usersByGroup[groupId]; ok {
		return users, nil
	}

	groupOwner, groupName, err := util.GetOwnerAndNameFromIdWithError(groupId)
	if err != nil {
		return nil, err
	}

	if groupName == "*" {
		groups, err := r.getGroups(groupOwner)
		if err != nil {
			return nil, err
		}

		usersByID := map[string]struct{}{}
		for _, group := range groups {
			groupUsers, err := r.getUsersInGroup(groupOwner, group.GetId())
			if err != nil {
				return nil, err
			}
			for _, user := range groupUsers {
				usersByID[user] = struct{}{}
			}
		}

		users := make([]string, 0, len(usersByID))
		for user := range usersByID {
			users = append(users, user)
		}
		r.usersByGroup[groupId] = users
		return users, nil
	}

	if userEnforcer == nil {
		return []string{}, nil
	}

	// Load the policy once per resolver, GetAllUsersByGroup() would otherwise
	// read the entire policy table again for every group of a "*" permission.
	if !r.policyLoaded {
		err = userEnforcer.LoadPolicy()
		if err != nil {
			return nil, err
		}
		r.policyLoaded = true
	}

	users, err := userEnforcer.getAllUsersByGroup(groupId)
	if err != nil {
		return nil, err
	}

	r.usersByGroup[groupId] = users
	return users, nil
}

func getPermissionEnforcerTargets(permission *Permission, permissionIDs ...string) ([]*Permission, error) {
	if len(permissionIDs) == 0 {
		return []*Permission{permission}, nil
	}

	permissions := make([]*Permission, 0, len(permissionIDs))
	visited := map[string]struct{}{}
	for _, permissionID := range permissionIDs {
		if _, ok := visited[permissionID]; ok {
			continue
		}

		targetPermission, err := GetPermission(permissionID)
		if err != nil {
			return nil, err
		}
		// The old ID of a renamed permission is no longer in the DB, but its old policies still need to be removed.
		if targetPermission == nil {
			visited[permissionID] = struct{}{}
			continue
		}

		permissions = append(permissions, targetPermission)
		visited[permissionID] = struct{}{}
	}

	return permissions, nil
}

func newRuntimeGroupingPolicy(sub string, roleId string, domain string) []string {
	return []string{sub, roleId, domain, "", "", ""}
}

func appendRuntimeGroupingPolicy(groupingPolicies *[][]string, visited map[string]struct{}, rule []string) {
	// we can't use []string as key, so use null character
	key := strings.Join(rule, "\x00")
	if _, ok := visited[key]; ok {
		return
	}

	*groupingPolicies = append(*groupingPolicies, rule)
	visited[key] = struct{}{}
}

func getRuntimeGroupingPolicies(permissions []*Permission) ([][]string, error) {
	var groupingPolicies [][]string
	visitedPolicies := map[string]struct{}{}
	roleResolver := newPermissionRoleResolver()
	groupResolver := newPermissionGroupResolver()

	for _, permission := range permissions {
		domainExist := len(permission.Domains) > 0
		for _, groupId := range permission.Groups {
			groupSubject := getPermissionGroupSubject(permission.Owner, groupId)
			users, err := groupResolver.getUsersInGroup(permission.Owner, groupId)
			if err != nil {
				return nil, err
			}

			for _, user := range users {
				if domainExist {
					for _, domain := range permission.Domains {
						appendRuntimeGroupingPolicy(&groupingPolicies, visitedPolicies, newRuntimeGroupingPolicy(user, groupSubject, domain))
					}
				} else {
					appendRuntimeGroupingPolicy(&groupingPolicies, visitedPolicies, newRuntimeGroupingPolicy(user, groupSubject, ""))
				}
			}
		}

		for _, roleId := range permission.Roles {
			visited := map[string]struct{}{}
			rolesInRole, err := roleResolver.getRolesInRole(permission.Owner, roleId, visited)
			if err != nil {
				return nil, err
			}

			for _, role := range rolesInRole {
				currentRoleID := role.GetId()
				for _, subUser := range role.Users {
					if domainExist {
						for _, domain := range permission.Domains {
							appendRuntimeGroupingPolicy(&groupingPolicies, visitedPolicies, newRuntimeGroupingPolicy(subUser, currentRoleID, domain))
						}
					} else {
						appendRuntimeGroupingPolicy(&groupingPolicies, visitedPolicies, newRuntimeGroupingPolicy(subUser, currentRoleID, ""))
					}
				}

				for _, subGroup := range role.Groups {
					groupSubject := getPermissionGroupSubject(role.Owner, subGroup)
					if domainExist {
						for _, domain := range permission.Domains {
							appendRuntimeGroupingPolicy(&groupingPolicies, visitedPolicies, newRuntimeGroupingPolicy(groupSubject, currentRoleID, domain))
						}
					} else {
						appendRuntimeGroupingPolicy(&groupingPolicies, visitedPolicies, newRuntimeGroupingPolicy(groupSubject, currentRoleID, ""))
					}

					users, err := groupResolver.getUsersInGroup(role.Owner, subGroup)
					if err != nil {
						return nil, err
					}
					for _, user := range users {
						if domainExist {
							for _, domain := range permission.Domains {
								appendRuntimeGroupingPolicy(&groupingPolicies, visitedPolicies, newRuntimeGroupingPolicy(user, groupSubject, domain))
							}
						} else {
							appendRuntimeGroupingPolicy(&groupingPolicies, visitedPolicies, newRuntimeGroupingPolicy(user, groupSubject, ""))
						}
					}
				}

				for _, subRole := range role.Roles {
					if domainExist {
						for _, domain := range permission.Domains {
							appendRuntimeGroupingPolicy(&groupingPolicies, visitedPolicies, newRuntimeGroupingPolicy(subRole, currentRoleID, domain))
						}
					} else {
						appendRuntimeGroupingPolicy(&groupingPolicies, visitedPolicies, newRuntimeGroupingPolicy(subRole, currentRoleID, ""))
					}
				}
			}
		}
	}

	return groupingPolicies, nil
}

func loadRuntimeGroupingPolicies(enforcer *casbin.Enforcer, targetPermissions []*Permission) error {
	groupingPolicies, err := getRuntimeGroupingPolicies(targetPermissions)
	if err != nil {
		return err
	}

	if len(groupingPolicies) == 0 {
		return nil
	}

	enforcer.EnableAutoSave(false)
	defer enforcer.EnableAutoSave(true)
	_, err = enforcer.AddGroupingPolicies(groupingPolicies)
	if err != nil {
		return err
	}

	return nil
}

func getPolicyKey(policy []string) string {
	return fmt.Sprintf("%q", policy)
}

// getPoliciesDiff returns the policies that only exist in oldPolicies and the ones that only exist
// in newPolicies.
func getPoliciesDiff(oldPolicies [][]string, newPolicies [][]string) ([][]string, [][]string) {
	oldPolicySet := make(map[string]struct{}, len(oldPolicies))
	for _, policy := range oldPolicies {
		oldPolicySet[getPolicyKey(policy)] = struct{}{}
	}

	newPolicySet := make(map[string]struct{}, len(newPolicies))
	for _, policy := range newPolicies {
		newPolicySet[getPolicyKey(policy)] = struct{}{}
	}

	removedPolicies := [][]string{}
	visitedPolicies := map[string]struct{}{}
	for _, policy := range oldPolicies {
		key := getPolicyKey(policy)
		if _, ok := newPolicySet[key]; ok {
			continue
		}
		if _, ok := visitedPolicies[key]; ok {
			continue
		}
		visitedPolicies[key] = struct{}{}
		removedPolicies = append(removedPolicies, policy)
	}

	addedPolicies := [][]string{}
	visitedPolicies = map[string]struct{}{}
	for _, policy := range newPolicies {
		key := getPolicyKey(policy)
		if _, ok := oldPolicySet[key]; ok {
			continue
		}
		if _, ok := visitedPolicies[key]; ok {
			continue
		}
		visitedPolicies[key] = struct{}{}
		addedPolicies = append(addedPolicies, policy)
	}

	return removedPolicies, addedPolicies
}

// updatePermissionsPolicies brings the stored Casbin rules of the new permissions in line with their
// definitions, and removes the rules that the old permissions left under another ID or in another table.
func updatePermissionsPolicies(oldPermissions []*Permission, newPermissions []*Permission) error {
	if len(oldPermissions) != len(newPermissions) {
		return fmt.Errorf("updatePermissionsPolicies: the old permission count: %d doesn't match the new permission count: %d", len(oldPermissions), len(newPermissions))
	}

	for i, newPermission := range newPermissions {
		oldPermission := oldPermissions[i]
		if oldPermission.GetId() != newPermission.GetId() || oldPermission.GetModelAndAdapter() != newPermission.GetModelAndAdapter() {
			err := removePolicies(oldPermission)
			if err != nil {
				return err
			}
		}
	}

	return syncPermissionsPolicies(newPermissions)
}

// rewritePermissionPolicies writes the rules of the permissions that a rename changed. oldPermissions
// were read before the rename, getNewId gives the ID that each of them has now.
func rewritePermissionPolicies(oldPermissions []*Permission, getNewId func(permission *Permission) string) error {
	changedPermissions := []*Permission{}
	for _, oldPermission := range oldPermissions {
		permission, err := GetPermission(getNewId(oldPermission))
		if err != nil {
			return err
		}
		if permission == nil || reflect.DeepEqual(getPolicies(oldPermission), getPolicies(permission)) {
			continue
		}

		if oldPermission.GetId() != permission.GetId() {
			// through the new row: the model and adapter of the old one may be renamed too
			err = removePoliciesById(permission, oldPermission.GetId())
			if err != nil {
				return err
			}
		}
		changedPermissions = append(changedPermissions, permission)
	}
	return syncPermissionsPolicies(changedPermissions)
}

// policiesMutex lets one request at a time write the rules, two at once would leave a mix of both
var policiesMutex sync.Mutex

// syncPermissionsPolicies compares the definitions in the database with the stored rules, not with the
// previous definitions, so that rules lost or left over by an earlier expiry, error or parallel save
// are repaired. The rules of a group are rewritten only when they differ. A permission that is disabled
// or pending has no rules.
func syncPermissionsPolicies(permissions []*Permission) error {
	policiesMutex.Lock()
	defer policiesMutex.Unlock()

	groups := map[string][]*Permission{}
	order := []string{}
	visited := map[string]bool{}
	for _, item := range permissions {
		if visited[item.GetId()] {
			continue
		}
		visited[item.GetId()] = true

		permission, err := GetPermission(item.GetId())
		if err != nil {
			return err
		}
		if permission == nil {
			continue
		}

		key := util.GetId(permission.Owner, permission.GetModelAndAdapter())
		if _, ok := groups[key]; !ok {
			order = append(order, key)
		}
		groups[key] = append(groups[key], permission)
	}

	for _, key := range order {
		group := groups[key]

		permissionIds := make([]string, 0, len(group))
		policies := [][]string{}
		for _, permission := range group {
			permissionIds = append(permissionIds, permission.GetId())
			if permission.isActive() {
				policies = append(policies, getPolicies(permission)...)
			}
		}

		enforcer, err := getStoredPermissionEnforcer(group[0], permissionIds...)
		if err != nil {
			return err
		}

		// whatever loads or not, a permission without rules must leave none behind
		for _, permission := range group {
			if !permission.isActive() {
				_, err = enforcer.RemoveFilteredPolicy(builtInMaxFields-1, permission.GetId())
				if err != nil {
					return err
				}
			}
		}

		removedPolicies, addedPolicies := getPoliciesDiff(enforcer.GetPolicy(), policies)
		if len(removedPolicies) == 0 && len(addedPolicies) == 0 {
			continue
		}

		// by ID, not rule by rule: some values (spaces, commas, quotes) don't load as they were stored
		for _, permissionId := range permissionIds {
			_, err = enforcer.RemoveFilteredPolicy(builtInMaxFields-1, permissionId)
			if err != nil {
				return err
			}
		}

		_, policies = getPoliciesDiff(nil, policies)
		if len(policies) != 0 {
			_, err = enforcer.AddPolicies(policies)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func addPolicies(permission *Permission) error {
	return syncPermissionsPolicies([]*Permission{permission})
}

// removePolicies removes every stored rule of the permission, whatever it was generated from
func removePolicies(permission *Permission) error {
	return removePoliciesById(permission, permission.GetId())
}

// removePoliciesById removes the rules stored under permissionId from the table that the permission uses
func removePoliciesById(permission *Permission, permissionId string) error {
	policiesMutex.Lock()
	defer policiesMutex.Unlock()

	enforcer, err := getStoredPermissionEnforcer(permission)
	if err != nil {
		return err
	}

	_, err = enforcer.RemoveFilteredPolicy(builtInMaxFields-1, permissionId)
	return err
}

// getDecisionEnforcer returns the enforcer that answers requests for the permissions, leaving out the
// disabled and unapproved ones, or nil when none is left. A permission without rules in its table (e.g.
// saved before its selected adapter was used) is evaluated from its definition.
func getDecisionEnforcer(permission *Permission, permissionIds ...string) (*casbin.Enforcer, error) {
	targets, err := getPermissionEnforcerTargets(permission, permissionIds...)
	if err != nil {
		return nil, err
	}

	activePermissions := []*Permission{}
	activeIds := []string{}
	for _, target := range targets {
		if target.isActive() {
			activePermissions = append(activePermissions, target)
			activeIds = append(activeIds, target.GetId())
		}
	}
	if len(activePermissions) == 0 {
		return nil, nil
	}

	enforcer, err := getStoredPermissionEnforcer(activePermissions[0], activeIds...)
	if err != nil {
		return nil, err
	}

	if HasRoleDefinition(enforcer.GetModel()) {
		err = loadRuntimeGroupingPolicies(enforcer, activePermissions)
		if err != nil {
			return nil, err
		}
	}

	enforcer.EnableAutoSave(false)
	for _, target := range activePermissions {
		if len(enforcer.GetFilteredPolicy(builtInMaxFields-1, target.GetId())) == 0 {
			// reloaded: the caller's copy may have had its users removed for display
			stored, err := GetPermission(target.GetId())
			if err != nil {
				return nil, err
			}
			if stored == nil {
				continue
			}

			_, err = enforcer.AddPolicies(getPolicies(stored))
			if err != nil {
				return nil, err
			}
		}
	}

	return enforcer, nil
}

func Enforce(permission *Permission, request []interface{}, permissionIds ...string) (bool, error) {
	enforcer, err := getDecisionEnforcer(permission, permissionIds...)
	if err != nil || enforcer == nil {
		return false, err
	}

	// Convert each element: JSON-object strings and maps become anonymous structs
	// so Casbin can evaluate ABAC rules with dot-notation (e.g. r.sub.DivisionGuid).
	interfaceRequest := util.InterfaceToEnforceArray(request)

	return enforcer.Enforce(interfaceRequest...)
}

func BatchEnforce(permission *Permission, requests [][]interface{}, permissionIds ...string) ([]bool, error) {
	enforcer, err := getDecisionEnforcer(permission, permissionIds...)
	if err != nil {
		return nil, err
	}
	if enforcer == nil {
		return make([]bool, len(requests)), nil
	}

	// Convert each element in every row for ABAC support.
	interfaceRequests := util.InterfaceToEnforceArray2d(requests)

	return enforcer.BatchEnforce(interfaceRequests)
}

func getEnforcers(userId string) ([]*casbin.Enforcer, error) {
	permissions, _, err := getPermissionsAndRolesByUser(userId)
	if err != nil {
		return nil, err
	}

	allRoles, err := GetAllRoles(userId)
	if err != nil {
		return nil, err
	}

	for _, role := range allRoles {
		var permissionsByRole []*Permission
		permissionsByRole, err = GetPermissionsByRole(role)
		if err != nil {
			return nil, err
		}

		permissions = append(permissions, permissionsByRole...)
	}

	return getPermissionEnforcers(permissions)
}

func getPermissionEnforcers(permissions []*Permission) ([]*casbin.Enforcer, error) {
	var enforcers []*casbin.Enforcer
	for _, permission := range permissions {
		enforcer, err := getDecisionEnforcer(permission)
		if err != nil {
			return nil, err
		}

		if enforcer != nil {
			enforcers = append(enforcers, enforcer)
		}
	}
	return enforcers, nil
}

func GetAllObjects(userId string) ([]string, error) {
	enforcers, err := getEnforcers(userId)
	if err != nil {
		return nil, err
	}

	res := []string{}
	for _, enforcer := range enforcers {
		items := enforcer.GetAllObjects()
		res = append(res, items...)
	}
	return res, nil
}

func GetAllActions(userId string) ([]string, error) {
	enforcers, err := getEnforcers(userId)
	if err != nil {
		return nil, err
	}

	res := []string{}
	for _, enforcer := range enforcers {
		items := enforcer.GetAllActions()
		res = append(res, items...)
	}
	return res, nil
}

func GetAllRoles(userId string) ([]string, error) {
	roles, err := getRolesByUser(userId)
	if err != nil {
		return nil, err
	}

	res := []string{}
	for _, role := range roles {
		res = append(res, role.Name)
	}
	return res, nil
}

func GetBuiltInModel(modelText string) (model.Model, error) {
	if modelText == "" {
		modelText = `[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act, eft, "", permissionId

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow)) && !some(where (p.eft == deny))

[matchers]
m = g(r.sub, p.sub) && r.obj == p.obj && r.act == p.act`
		return model.NewModelFromString(modelText)
	} else {
		cfg, err := config.NewConfigFromText(modelText)
		if err != nil {
			return nil, err
		}

		// load [policy_definition]
		policyDefinition := strings.Split(cfg.String("policy_definition::p"), ",")

		fieldsNum := len(policyDefinition)
		if fieldsNum > builtInMaxFields {
			return nil, fmt.Errorf("the maximum policy_definition field number cannot exceed %d, got %d", builtInMaxFields, fieldsNum)
		}

		// filled empty field with "" and V5 with "permissionId"
		if fieldsNum == builtInMaxFields {
			sixthField := strings.TrimSpace(policyDefinition[builtInMaxFields-1])
			if sixthField != "permissionId" {
				return nil, fmt.Errorf("when adding policies with permissions, the sixth field of policy_definition must be permissionId, got %s", policyDefinition[builtInMaxFields-1])
			}
		} else {
			needFill := builtInMaxFields - fieldsNum
			for i := 0; i < needFill-1; i++ {
				policyDefinition = append(policyDefinition, "")
			}
			policyDefinition = append(policyDefinition, "permissionId")
		}

		m, err := model.NewModelFromString(modelText)
		if err != nil {
			return nil, err
		}

		m.AddDef("p", "p", strings.Join(policyDefinition, ","))

		return m, err
	}
}
