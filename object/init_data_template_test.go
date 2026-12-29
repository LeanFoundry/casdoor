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
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

// The import skips unknown sections and fields without a message, so the template must not show any.
func TestInitDataTemplateMatchesImport(t *testing.T) {
	content, err := os.ReadFile("../init_data.json.template")
	if err != nil {
		t.Fatal(err)
	}

	data := InitData{}
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&data); err != nil {
		t.Fatal(err)
	}

	removed := map[string]bool{"Phone": true, "Country code": true, "Face ID": true, "Cart": true, "Transactions": true, "Balance": true, "Balance credit": true, "Balance currency": true}
	names := []string{}
	for _, organization := range data.Organizations {
		for _, item := range organization.AccountItems {
			names = append(names, item.Name)
		}
	}
	for _, application := range data.Applications {
		for _, item := range application.SigninMethods {
			names = append(names, item.Name)
		}
		for _, item := range application.SignupItems {
			names = append(names, item.Name)
		}
	}
	for _, name := range names {
		if removed[name] {
			t.Errorf("the template lists the removed item %q", name)
		}
	}
}
