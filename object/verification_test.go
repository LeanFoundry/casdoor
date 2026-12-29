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

func TestVerificationCodeScope(t *testing.T) {
	initTestDb(t)
	err := AddToVerificationRecord(nil, &Provider{Name: "p"}, "acme", "203.0.113.1", "Email", LoginPurpose, "a@acme.test", "123456")
	if err != nil {
		t.Fatal(err)
	}

	check := func(organization string, purpose string) int {
		result, err := CheckVerificationCode(organization, "a@acme.test", "123456", "en", purpose)
		if err != nil {
			t.Fatal(err)
		}
		return result.Code
	}
	if check("acme", LoginPurpose) != VerificationSuccess || check("built-in", LoginPurpose) != noRecordError || check("acme", ForgetPurpose) != noRecordError {
		t.Error("the code must work for its own organization and purpose only")
	}

	if err = DisableVerificationCode("built-in", "a@acme.test", LoginPurpose); err != nil {
		t.Fatal(err)
	}
	if check("acme", LoginPurpose) != VerificationSuccess {
		t.Error("another organization used up the code")
	}
	if err = DisableVerificationCode("acme", "a@acme.test", LoginPurpose); err != nil {
		t.Fatal(err)
	}
	if check("acme", LoginPurpose) != noRecordError {
		t.Error("a used code still works")
	}

	records, err := GetPaginationVerifications("acme", 0, 10, "Code", "123456", "code", "ascend")
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].Code != "" {
		t.Errorf("the code must not be returned: %v", records)
	}
}
