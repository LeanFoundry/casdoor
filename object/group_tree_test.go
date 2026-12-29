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
	"testing"
	"time"
)

func TestGroupParentLoop(t *testing.T) {
	initTestDb(t)
	addTestOrg(t, "org1")
	addTestGroup(t, "org1", "a")
	if _, err := AddGroup(&Group{Owner: "org1", Name: "b", ParentId: "a"}); err != nil {
		t.Fatal(err)
	}

	for _, parent := range []string{"a", "b"} {
		if _, err := UpdateGroup("org1/a", &Group{Owner: "org1", Name: "a", ParentId: parent}, true, "en"); err == nil {
			t.Errorf("parent %s of group a was accepted", parent)
		}
	}
	if _, err := AddGroup(&Group{Owner: "org1", Name: "self", ParentId: "self"}); err == nil {
		t.Errorf("a group was accepted as its own parent")
	}

	// a loop that is already stored must not run forever
	if _, err := ormer.Engine.ID([]interface{}{"org1", "a"}).Cols("parent_id", "is_top_group").Update(&Group{ParentId: "b"}); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := (&User{Owner: "org1", Groups: []string{"org1/a"}}).GetUserFullGroupPath()
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("GetUserFullGroupPath doesn't return")
	}
}
