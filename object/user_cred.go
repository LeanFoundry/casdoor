// Copyright 2021 The Casdoor Authors. All Rights Reserved.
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
	"fmt"

	"github.com/LeanFoundry/door/cred"
	"github.com/LeanFoundry/door/util"
)

// UpdateUserPassword hashes the password of user, on an error the user is left unchanged
func (user *User) UpdateUserPassword(organization *Organization) error {
	// Don't hash empty passwords (e.g., for OAuth users)
	if user.Password == "" {
		return nil
	}

	// an organization without a password type stores the passwords as they are
	if organization.PasswordType == "" {
		user.PasswordType = "plain"
		user.PasswordSalt = ""
		return nil
	}

	credManager := cred.GetCredManager(organization.PasswordType)
	if credManager != nil {
		// Use organization salt if available, otherwise generate a random salt for the user
		salt := organization.PasswordSalt
		if salt == "" {
			salt = util.GeneratePasswordSalt()
		}
		hashedPassword := credManager.GetHashedPassword(user.Password, salt)
		if hashedPassword == "" {
			return fmt.Errorf("the password can't be hashed with %s, it may be too long", organization.PasswordType)
		}
		user.Password = hashedPassword
		user.PasswordType = organization.PasswordType
		user.PasswordSalt = salt
	}
	return nil
}
