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
	"errors"
	"strings"
	"sync"
	"testing"
)

// countTested runs 30 wrong tries at the same time and counts those that were checked
func countTested(t *testing.T, try func() error) int {
	t.Helper()

	var wg sync.WaitGroup
	var mu sync.Mutex
	tested := 0
	for range 30 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := try()
			if err == nil {
				t.Error("a wrong try passed")
				return
			}
			if strings.Contains(err.Error(), "remaining chances") {
				mu.Lock()
				tested++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return tested
}

func TestParallelWrongTriesHitTheLimit(t *testing.T) {
	initTestDb(t)
	admin := func() *User {
		user, err := GetUser("built-in/admin")
		if err != nil || user == nil {
			t.Fatal(err)
		}
		return user
	}
	err := AddToVerificationRecord(nil, &Provider{Name: "p"}, "built-in", "203.0.113.1", "Email", ForgetPurpose, "a@example.com", "123456")
	if err != nil {
		t.Fatal(err)
	}

	users := make(chan *User, 30)
	for range 30 {
		users <- admin()
	}
	if tested := countTested(t, func() error { return CheckPassword(<-users, "wrong", "en") }); tested != DefaultFailedSigninLimit {
		t.Errorf("passwords tested: %d", tested)
	}
	if times := admin().SigninWrongTimes; times != DefaultFailedSigninLimit {
		t.Errorf("wrong times stored: %d", times)
	}

	user := admin()
	if tested := countTested(t, func() error {
		return CheckVerifyCodeWithLimit(user, "a@example.com", "000000", "en", ForgetPurpose)
	}); tested != DefaultFailedSigninLimit {
		t.Errorf("codes tested: %d", tested)
	}
	if tested := countTested(t, func() error {
		return CheckVerifyCodeWithLimitAndIp(nil, "built-in", "203.0.113.2", "a@example.com", "000000", "en", ForgetPurpose)
	}); tested != defaultVerifyCodeIpLimit {
		t.Errorf("codes tested from one address: %d", tested)
	}
	if tested := countTested(t, func() error {
		return VerifyMfaWithLimit(user, func() error { return errors.New("wrong passcode") }, "en")
	}); tested != DefaultFailedSigninLimit {
		t.Errorf("passcodes tested: %d", tested)
	}
}
