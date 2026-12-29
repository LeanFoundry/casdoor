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
	"strings"
	"testing"
	"unicode/utf8"
)

func TestAddRecordKeepsInvalidText(t *testing.T) {
	initTestDb(t)

	bad := "a\xffb\x00c"
	record := &Record{Name: "invalid-text", Organization: "built-in", Method: "POST", Action: "login", Object: bad, RequestUri: "/api/login?x=" + bad, User: bad, Language: bad}
	if !AddRecord(record) {
		t.Fatal("the record was not added")
	}

	stored := &Record{Name: "invalid-text"}
	if found, err := ormer.Engine.Get(stored); err != nil || !found {
		t.Fatalf("found = %v, err = %v", found, err)
	}
	for _, value := range []string{stored.Object, stored.RequestUri, stored.User, stored.Language} {
		if !utf8.ValidString(value) || strings.ContainsRune(value, 0) || !strings.Contains(value, "abc") {
			t.Errorf("the text was not cleaned: %q", value)
		}
	}
}
