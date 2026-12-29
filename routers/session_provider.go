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
	"net/http"
	"sync"
	"time"

	"github.com/beego/beego/v2/core/logs"
	"github.com/beego/beego/v2/server/web/context"
	"github.com/beego/beego/v2/server/web/session"
	"github.com/casdoor/casdoor/util"
)

const (
	fileSessionGcInterval = time.Hour
	// a file takes a 4 KiB block, and anonymous requests must not fill the session volume
	maxAnonymousSessions = 4096
)

// lazySessionProvider wraps a beego provider ("file") so that a new session is only
// written to the store once it holds data, instead of one entry for every request that comes without a session cookie
type lazySessionProvider struct {
	session.Provider
	gcInterval     time.Duration
	anonymousLimit int

	anonymousLock sync.Mutex
	anonymousIds  []string // sessions written without a user, the oldest first
}

type lazySessionStore struct {
	owner     *lazySessionProvider
	sid       string
	lock      sync.RWMutex
	values    map[interface{}]interface{}
	persisted bool
	ephemeral bool
}

func init() {
	registerLazySessionProvider("file", fileSessionGcInterval)
}

func registerLazySessionProvider(name string, gcInterval time.Duration) {
	provider, err := session.GetProvider(name)
	if err != nil {
		panic(err)
	}
	session.Register(GetLazySessionProvider(name), &lazySessionProvider{Provider: provider, gcInterval: gcInterval, anonymousLimit: maxAnonymousSessions})
}

// GetLazySessionProvider returns the name of the lazy wrapper registered for a beego session provider
func GetLazySessionProvider(name string) string {
	return "casdoor_" + name
}

func (p *lazySessionProvider) SessionInit(ctx stdcontext.Context, maxLifetime int64, savePath string) error {
	err := p.Provider.SessionInit(ctx, maxLifetime, savePath)
	if err != nil {
		return err
	}

	if p.gcInterval > 0 {
		util.SafeGoroutine(func() {
			for range time.Tick(p.gcInterval) {
				p.Provider.SessionGC(stdcontext.Background())
			}
		})
	}
	return nil
}

func (p *lazySessionProvider) SessionRead(ctx stdcontext.Context, sid string) (session.Store, error) {
	exists, err := p.SessionExist(ctx, sid)
	if err != nil {
		return nil, err
	}
	if exists {
		return p.Provider.SessionRead(ctx, sid)
	}

	return p.newLazySessionStore(sid), nil
}

func (p *lazySessionProvider) SessionRegenerate(ctx stdcontext.Context, oldSid, sid string) (session.Store, error) {
	exists, err := p.SessionExist(ctx, oldSid)
	if err != nil {
		return nil, err
	}
	if exists {
		store, err := p.Provider.SessionRegenerate(ctx, oldSid, sid)
		if err == nil && !isUserSession(ctx, store) {
			p.trackAnonymous(ctx, sid)
		}
		return store, err
	}

	return p.newLazySessionStore(sid), nil
}

func (p *lazySessionProvider) newLazySessionStore(sid string) *lazySessionStore {
	return &lazySessionStore{owner: p, sid: sid, values: map[interface{}]interface{}{}}
}

func isUserSession(ctx stdcontext.Context, store session.Store) bool {
	username, _ := store.Get(ctx, "username").(string)
	return username != ""
}

// trackAnonymous remembers a session without a user and destroys the oldest ones over the limit,
// unless a user has signed in to them since
func (p *lazySessionProvider) trackAnonymous(ctx stdcontext.Context, sid string) {
	p.anonymousLock.Lock()
	defer p.anonymousLock.Unlock()

	p.anonymousIds = append(p.anonymousIds, sid)
	for len(p.anonymousIds) > p.anonymousLimit {
		oldest := p.anonymousIds[0]
		p.anonymousIds = p.anonymousIds[1:]

		if exists, err := p.Provider.SessionExist(ctx, oldest); err != nil || !exists {
			continue
		}
		store, err := p.Provider.SessionRead(ctx, oldest)
		if err == nil && isUserSession(ctx, store) {
			continue
		}
		_ = p.Provider.SessionDestroy(ctx, oldest)
	}
}

func (s *lazySessionStore) Set(ctx stdcontext.Context, key, value interface{}) error {
	s.lock.Lock()
	defer s.lock.Unlock()
	s.values[key] = value
	return nil
}

func (s *lazySessionStore) Get(ctx stdcontext.Context, key interface{}) interface{} {
	s.lock.RLock()
	defer s.lock.RUnlock()
	return s.values[key]
}

func (s *lazySessionStore) Delete(ctx stdcontext.Context, key interface{}) error {
	s.lock.Lock()
	defer s.lock.Unlock()
	delete(s.values, key)
	return nil
}

func (s *lazySessionStore) Flush(ctx stdcontext.Context) error {
	s.lock.Lock()
	defer s.lock.Unlock()
	s.values = map[interface{}]interface{}{}
	return nil
}

func (s *lazySessionStore) SessionID(ctx stdcontext.Context) string {
	return s.sid
}

func (s *lazySessionStore) SessionRelease(ctx stdcontext.Context, w http.ResponseWriter) {
	s.lock.Lock()
	defer s.lock.Unlock()
	if s.ephemeral || (!s.persisted && len(s.values) == 0) {
		return
	}

	store, err := s.owner.Provider.SessionRead(ctx, s.sid)
	if err != nil {
		logs.Error("SessionRead failed, error: %s", err)
		return
	}
	_ = store.Flush(ctx)
	for key, value := range s.values {
		_ = store.Set(ctx, key, value)
	}
	store.SessionRelease(ctx, w)
	if !s.persisted && !isUserSession(ctx, store) {
		s.owner.trackAnonymous(ctx, s.sid)
	}
	s.persisted = true
}

func (s *lazySessionStore) SessionReleaseIfPresent(ctx stdcontext.Context, w http.ResponseWriter) {
	s.lock.RLock()
	persisted := s.persisted
	s.lock.RUnlock()
	if persisted {
		s.SessionRelease(ctx, w)
	}
}

// skipSessionPersistence keeps the session of a request that authenticates itself (API calls with an
// Authorization header, client ID/secret or access key) in memory only, as the caller won't send the cookie back
func skipSessionPersistence(ctx *context.Context) {
	if store, ok := ctx.Input.CruSession.(*lazySessionStore); ok {
		store.lock.Lock()
		store.ephemeral = true
		store.lock.Unlock()
	}
}
