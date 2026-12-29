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
	"hash/fnv"
	"sync"
)

// triesLocks make "read the counter, check, count" one step, so that parallel guesses can't all
// pass the lockout on the same count. The counts of one user or address share a stripe; with
// several replicas each one can let one try too many through.
var triesLocks [256]sync.Mutex

func lockTries(key string) (unlock func()) {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(key))
	lock := &triesLocks[hash.Sum32()%uint32(len(triesLocks))]
	lock.Lock()
	return lock.Unlock
}

// reloadSigninErrorInfo refreshes the counter of a user that was read before lockTries()
func reloadSigninErrorInfo(user *User) error {
	stored, err := getUser(user.Owner, user.Name)
	if err != nil || stored == nil {
		return err
	}

	user.SigninWrongTimes = stored.SigninWrongTimes
	user.LastSigninWrongTime = stored.LastSigninWrongTime
	return nil
}
