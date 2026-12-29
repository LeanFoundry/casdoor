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

import "testing"

func TestRenameGlobalProviderKeepsAccountLinks(t *testing.T) {
	initTestDb(t)
	provider := &Provider{Owner: "admin", Name: "p_flex", Type: "Custom Flexible", Category: "OAuth"}
	_, err := AddProvider(provider)
	mustSucceed(t, err)
	_, err = ormer.Engine.Insert(&ThirdPartyLink{Owner: "built-in", UserName: "admin", ProviderName: "p_flex", ProviderId: "1"})
	mustSucceed(t, err)

	provider.Name = "p_new"
	_, err = UpdateProvider("admin/p_flex", provider)
	mustSucceed(t, err)

	assertCount(t, &ThirdPartyLink{Owner: "built-in", ProviderName: "p_new"}, 1)
}

func TestRefusedProviderRenameChangesNothing(t *testing.T) {
	initTestDb(t)
	for _, name := range []string{"p_a", "p_b"} {
		_, err := AddProvider(&Provider{Owner: "admin", Name: name, Type: "Custom Flexible", Category: "OAuth"})
		mustSucceed(t, err)
	}
	_, err := ormer.Engine.Insert(&ThirdPartyLink{Owner: "built-in", UserName: "admin", ProviderName: "p_a", ProviderId: "1"})
	mustSucceed(t, err)

	provider, err := GetProvider("admin/p_a")
	mustSucceed(t, err)
	provider.Name = "p_b"
	if _, err = UpdateProvider("admin/p_a", provider); err == nil {
		t.Error("renaming to a taken name succeeded")
	}

	assertCount(t, &ThirdPartyLink{ProviderName: "p_a"}, 1)
}
