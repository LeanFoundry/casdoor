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

package routers

import (
	stdcontext "context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/beego/beego/v2/server/web/session"
)

func TestAnonymousSessionsAreBounded(t *testing.T) {
	provider, err := session.GetProvider("file")
	if err != nil {
		t.Fatal(err)
	}
	lazy := &lazySessionProvider{Provider: provider, anonymousLimit: 3}
	ctx := stdcontext.Background()
	if err = lazy.SessionInit(ctx, 3600, t.TempDir()); err != nil {
		t.Fatal(err)
	}

	write := func(sid string, key string, value string) {
		store, err := lazy.SessionRead(ctx, sid)
		if err != nil {
			t.Fatal(err)
		}
		if err = store.Set(ctx, key, value); err != nil {
			t.Fatal(err)
		}
		store.SessionRelease(ctx, httptest.NewRecorder())
	}

	ids := []string{}
	for _, c := range "abcdef" {
		ids = append(ids, strings.Repeat(string(c), 32))
	}
	write(ids[0], "authentication", "challenge")
	// signs in later, on the store that already exists
	write(ids[0], "username", "built-in/admin")
	for _, sid := range ids[1:] {
		write(sid, "authentication", "challenge")
	}

	for i, want := range []bool{true, false, false, true, true, true} {
		if exists, _ := lazy.SessionExist(ctx, ids[i]); exists != want {
			t.Errorf("session %d: exists = %v, want %v", i, exists, want)
		}
	}
}
