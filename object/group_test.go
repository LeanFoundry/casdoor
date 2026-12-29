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

import "testing"

func TestGroupParentDecidesTopGroup(t *testing.T) {
	initTestDb(t)

	add := func(name string, parentId string, isTopGroup bool) *Group {
		t.Helper()
		group := &Group{Owner: "built-in", Name: name, ParentId: parentId, IsTopGroup: isTopGroup}
		if _, err := AddGroup(group); err != nil {
			t.Fatal(err)
		}
		return group
	}
	update := func(name string, group Group) error {
		_, err := UpdateGroup("built-in/"+name, &group, true, "en")
		return err
	}
	isTopGroup := func(name string) bool {
		t.Helper()
		group, err := GetGroup("built-in/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return group.IsTopGroup
	}

	parent := add("parent", "built-in", false)
	child := add("child", "parent", true)
	if !isTopGroup("parent") || isTopGroup("child") {
		t.Errorf("AddGroup kept the flags it was sent: parent %v, child %v", isTopGroup("parent"), isTopGroup("child"))
	}

	cycle := *parent
	cycle.ParentId = "child"
	if err := update("parent", cycle); err == nil {
		t.Error("UpdateGroup accepted a parent cycle")
	}
	renamed := *parent
	renamed.Name, renamed.ParentId = "renamed", "parent"
	if err := update("parent", renamed); err == nil {
		t.Error("UpdateGroup accepted a renamed group as its own parent")
	}
	if _, err := AddGroup(&Group{Owner: "built-in", Name: "self", ParentId: "self"}); err == nil {
		t.Error("AddGroup accepted a group as its own parent")
	}

	moved := *child
	moved.ParentId = "built-in"
	if err := update("child", moved); err != nil {
		t.Fatal(err)
	}
	if !isTopGroup("child") {
		t.Error("the group moved to the top is not a top group")
	}
}
