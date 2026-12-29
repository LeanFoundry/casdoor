// Copyright 2023 The Casdoor Authors. All Rights Reserved.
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

//go:build !skipCi

package object

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDumpToFile(t *testing.T) {
	initTestDb(t)

	err := DumpToFile(filepath.Join(t.TempDir(), "init_data_dump.json"))
	if err != nil {
		panic(err)
	}
}

func TestDumpKeepsAccountLinksAndKeys(t *testing.T) {
	initTestDb(t)
	_, err := ormer.Engine.Insert(&ThirdPartyLink{Owner: "built-in", UserName: "admin", ProviderName: "p_flex", ProviderId: "external-1"},
		&Key{Owner: "built-in", Name: "key", AccessKey: "access-1", AccessSecret: "secret-1"})
	mustSucceed(t, err)

	path := filepath.Join(t.TempDir(), "init_data_dump.json")
	mustSucceed(t, DumpToFile(path))
	info, err := os.Stat(path)
	mustSucceed(t, err)
	if info.Mode().Perm() != 0o600 {
		t.Errorf("the dump holds secrets, its mode is %v", info.Mode().Perm())
	}
	data, err := os.ReadFile(path)
	mustSucceed(t, err)
	if !strings.Contains(string(data), "external-1") || !strings.Contains(string(data), "secret-1") {
		t.Fatal("the dump has no account link or no key")
	}

	for _, merge := range []bool{false, true} {
		initTestDb(t)
		applyTestInitData(t, merge, string(data))
		applyTestInitData(t, merge, string(data))
		assertCount(t, &ThirdPartyLink{Owner: "built-in", ProviderId: "external-1"}, 1)
		assertCount(t, &Key{Owner: "built-in", AccessKey: "access-1", AccessSecret: "secret-1"}, 1)
	}
}
