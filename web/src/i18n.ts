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

import i18n from "i18next";
import {initReactI18next} from "react-i18next";
import * as Conf from "./Conf";
import en from "./locales/en/data.json";

Conf.initConfigFromCookie();

i18n
  .use(initReactI18next)
  .init({
    lng: "en",
    resources: {en},
    ns: Object.keys(en),
    keySeparator: false,
    // Must be set explicitly: with only `keySeparator: false`, i18next treats a key
    // containing spaces as natural language and stops splitting off the "general:"
    // namespace, so every multi-word key would resolve to itself.
    nsSeparator: ":",
    interpolation: {
      escapeValue: true,
    },
    react: {
      useSuspense: false,
    },
  });

export default i18n;
