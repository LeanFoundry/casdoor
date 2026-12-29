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
	"io"
	"os"
	"strings"
	"testing"
)

func TestInitDataMergeSkipsRefusedObjects(t *testing.T) {
	initTestDb(t)
	newOnly, merge := initDataNewOnly, initDataMerge
	initDataNewOnly, initDataMerge = false, true
	t.Cleanup(func() { initDataNewOnly, initDataMerge = newOnly, merge })

	if _, err := AddApplication(&Application{Name: "portal", Organization: "built-in", ClientId: "portal-client"}, "en"); err != nil {
		t.Fatal(err)
	}
	for _, group := range []*Group{{Owner: "built-in", Name: "a", ParentId: "built-in"}, {Owner: "built-in", Name: "b", ParentId: "a"}} {
		if _, err := AddGroup(group); err != nil {
			t.Fatal(err)
		}
	}
	builtIn, err := GetApplication("admin/app-built-in")
	if err != nil {
		t.Fatal(err)
	}

	err = applyInitData(`{
		"applications": [{"owner": "admin", "name": "portal", "organization": "built-in", "clientId": "` + builtIn.ClientId + `"}],
		"groups": [{"owner": "built-in", "name": "a", "parentId": "b"}]
	}`)
	if err != nil {
		t.Fatal(err)
	}

	portal, err := GetApplication("admin/portal")
	if err != nil {
		t.Fatal(err)
	}
	group, err := getGroup("built-in", "a")
	if err != nil {
		t.Fatal(err)
	}
	if portal.ClientId != "portal-client" || group.ParentId != "built-in" {
		t.Errorf("refused objects were saved: client ID %q, parent %q", portal.ClientId, group.ParentId)
	}
}

func TestInitDataWarnsOfBadExpireTime(t *testing.T) {
	initTestDb(t)

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = writer
	defer func() { os.Stdout = stdout }()

	err = applyInitData(`{"permissions": [{"owner": "built-in", "name": "reports", "expireTime": "2027-01-31"}]}`)
	os.Stdout = stdout
	writer.Close()
	if err != nil {
		t.Fatal(err)
	}

	output, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(output), "built-in/reports") {
		t.Errorf("no warning names the permission: %q", output)
	}
}
