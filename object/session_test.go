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
	stdcontext "context"
	"os"
	"path/filepath"
	"testing"

	"github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/session"
)

func TestDeleteBeegoSessionSkipsMadeUpIds(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "a", "b")
	manager, err := session.NewManager("file", session.NewManagerConfig(session.CfgCookieName("casdoor_session_id"), session.CfgGcLifeTime(3600), session.CfgMaxLifeTime(3600), session.CfgProviderConfig(dir)))
	if err != nil {
		t.Fatal(err)
	}
	previous := web.GlobalSessions
	web.GlobalSessions = manager
	t.Cleanup(func() { web.GlobalSessions = previous })

	realId := "0123456789abcdef0123456789abcdef"
	store, err := manager.GetProvider().SessionRead(stdcontext.Background(), realId)
	if err != nil {
		t.Fatal(err)
	}
	store.SessionRelease(stdcontext.Background(), nil)

	// the file store joins <dir>/<id[0]>/<id[1]>/<id>
	madeUpId := "../../victim"
	victim := filepath.Join(dir, madeUpId[:1], madeUpId[1:2], madeUpId)
	if err = os.MkdirAll(filepath.Dir(victim), 0o755); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(victim, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}

	DeleteBeegoSession([]string{madeUpId, "x", "", realId})

	if _, err = os.Stat(victim); err != nil {
		t.Errorf("a made-up session id deleted a file outside the session folder: %v", err)
	}
	if exists, _ := manager.GetProvider().SessionExist(stdcontext.Background(), realId); exists {
		t.Error("the real session was not destroyed")
	}
}
