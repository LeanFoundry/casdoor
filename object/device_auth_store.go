// Copyright 2025 The Casdoor Authors. All Rights Reserved.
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
	"sync"
)

// deviceAuthStore mirrors the sync.Map methods used by the device authorization flow.
type deviceAuthStore interface {
	Load(key any) (any, bool)
	Store(key, value any)
	Delete(key any)
	LoadAndDelete(key any) (any, bool)
	Range(f func(key, value any) bool)
}

type memoryDeviceAuthStore struct {
	m sync.Map
}

func (s *memoryDeviceAuthStore) Load(key any) (any, bool)          { return s.m.Load(key) }
func (s *memoryDeviceAuthStore) Store(key, value any)              { s.m.Store(key, value) }
func (s *memoryDeviceAuthStore) Delete(key any)                    { s.m.Delete(key) }
func (s *memoryDeviceAuthStore) LoadAndDelete(key any) (any, bool) { return s.m.LoadAndDelete(key) }
func (s *memoryDeviceAuthStore) Range(f func(key, value any) bool) { s.m.Range(f) }
