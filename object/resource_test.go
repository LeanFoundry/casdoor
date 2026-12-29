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

func TestResourceCountMatchesList(t *testing.T) {
	initTestDb(t)

	for _, resource := range []*Resource{
		{Owner: "built-in", Name: "/a", User: "admin"},
		{Owner: "built-in", Name: "/b", User: "bob"},
		{Owner: "other", Name: "/c", User: "carol"},
	} {
		if _, err := AddResource(resource); err != nil {
			t.Fatal(err)
		}
	}

	for _, owner := range []string{"built-in", "", "other"} {
		list, err := GetPaginationResources(owner, "carol", 0, 10, "", "", "", "")
		if err != nil {
			t.Fatal(err)
		}
		count, err := GetResourceCount(owner, "carol", "", "")
		if err != nil {
			t.Fatal(err)
		}
		if int(count) != len(list) {
			t.Errorf("owner %q: count = %d, listed = %d", owner, count, len(list))
		}
	}
}
