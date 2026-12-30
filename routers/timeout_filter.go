// Copyright 2024 The Casdoor Authors. All Rights Reserved.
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
	"fmt"
	"sync"
	"time"

	"github.com/LeanFoundry/door/conf"
	"github.com/beego/beego/v2/server/web/context"
)

var (
	inactiveTimeoutMinutes int64
	requestTimeMap         sync.Map
)

func init() {
	var err error
	inactiveTimeoutMinutes, err = conf.GetConfigInt64("inactiveTimeoutMinutes")
	if err != nil {
		inactiveTimeoutMinutes = 0
	}

	go func() {
		for range time.Tick(time.Hour) {
			requestTimeMap.Range(func(key, value interface{}) bool {
				if time.Since(value.(time.Time)) > 7*24*time.Hour {
					requestTimeMap.Delete(key)
				}
				return true
			})
		}
	}()
}

func timeoutLogout(ctx *context.Context, sessionId string, minutes int64) {
	requestTimeMap.Delete(sessionId)
	ctx.Input.CruSession.Set(stdcontext.Background(), "username", "")
	ctx.Input.CruSession.Set(stdcontext.Background(), "accessToken", "")
	ctx.Input.CruSession.Delete(stdcontext.Background(), "SessionData")
	ctx.Input.CruSession.Delete(stdcontext.Background(), "authTime")
	responseError(ctx, fmt.Sprintf(T(ctx, "auth:Timeout for inactivity of %d minutes"), minutes))
}

// isSessionInactive is for the automatic sign-in, which runs before TimeoutFilter. A session without any remembered
// request was last used when it signed in
func isSessionInactive(ctx *context.Context) bool {
	if inactiveTimeoutMinutes <= 0 {
		return false
	}

	authTime, _ := ctx.Input.Session("authTime").(int64)
	lastActiveTime := time.Unix(authTime, 0)
	if preRequestTime, has := requestTimeMap.Load(ctx.Input.CruSession.SessionID(stdcontext.Background())); has {
		lastActiveTime = preRequestTime.(time.Time)
	}
	return time.Since(lastActiveTime) > time.Minute*time.Duration(inactiveTimeoutMinutes)
}

func TimeoutFilter(ctx *context.Context) {
	minutes := inactiveTimeoutMinutes
	// a request that brings its own credential gets a new session ID each time, there is nothing to remember
	if credentialUser, _ := ctx.Input.GetData(requestCredentialUserKey).(string); minutes <= 0 || credentialUser != "" {
		return
	}

	owner, name := getSubject(ctx)
	if owner == "anonymous" || name == "anonymous" {
		return
	}

	sessionId := ctx.Input.CruSession.SessionID(stdcontext.Background())
	currentTime := time.Now()
	preRequestTime, has := requestTimeMap.Load(sessionId)
	requestTimeMap.Store(sessionId, currentTime)
	if !has {
		// nothing is remembered after /api/login or a restart, the session was last surely used when it signed in
		authTime, ok := ctx.Input.Session("authTime").(int64)
		if !ok {
			return
		}
		preRequestTime = time.Unix(authTime, 0)
	}
	if preRequestTime.(time.Time).Add(time.Minute * time.Duration(minutes)).Before(currentTime) {
		timeoutLogout(ctx, sessionId, minutes)
	}
}
