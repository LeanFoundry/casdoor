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

// Framework-agnostic helpers shared by the whole app. This is the shadcn port of
// the legacy web/src/Setting.js: the pure logic is kept identical so that the new
// UI talks to the Casdoor backend exactly like the antd frontend did, while every
// antd-specific renderer has been replaced by a shadcn/Tailwind equivalent.

import React from "react";
import i18next from "i18next";
import dayjs from "dayjs";
import copy from "copy-to-clipboard";
import {toast} from "sonner";
import countriesLib from "i18n-iso-countries";
import enCountries from "i18n-iso-countries/langs/en.json";
import * as Conf from "@/Conf";
import {authConfig} from "@/auth/Auth";
import {BasePath, getRoutePath, withBasePath} from "@/lib/base-path";
import "@/i18n";
import {isSafeReturnPath} from "@/auth/Util";

export {BasePath, getOriginUrl, getRoutePath, withBasePath} from "@/lib/base-path";

export const ServerUrl = BasePath;

export const StaticBaseUrl = Conf.StaticBaseUrl;

export const MAX_PAGE_SIZE = 25;
export const SEARCH_DEBOUNCE_MS = 300;

export function showMessage(type: "success" | "error" | "info" | "warning", text: string) {
  if (type === "success") {
    toast.success(text);
  } else if (type === "error") {
    toast.error(text);
  } else if (type === "warning") {
    toast.warning(text);
  } else {
    toast.info(text);
  }
}

export function isLocalhost() {
  const hostname = window.location.hostname;
  return hostname === "localhost";
}

export function initServerUrl() {
  // The frontend is served by the backend in production, so relative URLs are enough.
  // In development the Vite dev-server proxies /api to the Go backend.
}

export function initWebConfig() {
  Conf.initConfigFromCookie();
}

export function getFullServerUrl() {
  let fullServerUrl = window.location.origin;
  if (fullServerUrl === "http://localhost:7002" || fullServerUrl === "http://localhost:7001") {
    fullServerUrl = "http://localhost:8000";
  }
  return `${fullServerUrl}${BasePath}`;
}

// An OAuth redirect URI on Casdoor's own origin (under its base path) belongs to Casdoor
// itself: that whole path serves the frontend, so no client application can live there.
// Such a request is signed in directly instead of being answered with a code nobody can collect.
export function isSelfRedirectUri(redirectUri) {
  if (!redirectUri) {
    return false;
  }

  try {
    const url = new URL(redirectUri);
    if (url.origin !== new URL(getFullServerUrl()).origin) {
      return false;
    }
    return BasePath === "" || url.pathname === BasePath || url.pathname.startsWith(`${BasePath}/`);
  } catch {
    return false;
  }
}

export function getOAuthIssuer() {
  return document.querySelector("meta[name=\"casdoor-issuer\"]")?.getAttribute("content") || getFullServerUrl();
}

export function getOAuthIssuerParam() {
  return `&iss=${encodeURIComponent(getOAuthIssuer())}`;
}

export function isMobile() {
  if (typeof window === "undefined") {
    return false;
  }
  return window.matchMedia("(max-width: 767px)").matches;
}

export function getFormattedDate(date) {
  if (!date) {
    return null;
  }
  return dayjs(date).format("YYYY-MM-DD HH:mm:ss");
}

export function getFormattedDateShort(date) {
  if (!date) {
    return "";
  }
  return date.slice(0, 10);
}

export function getShortName(s) {
  return s.split("/").slice(-1)[0];
}

export function getNameAtLeast(s) {
  s = getShortName(s);
  if (s.length >= 6) {
    return s;
  }
  return s.padEnd(6, " ");
}

countriesLib.registerLocale(enCountries);

export function initCountries() {
  return countriesLib;
}

export function getCountryImage(country) {
  return (
    <img
      src={`${StaticBaseUrl}/flag-icons/${country.code}.svg`}
      alt={country.name}
      height={20}
      className="mr-2 inline-block h-5"
    />
  );
}

export function getAvatarPlaceholder(name, size = 40) {
  return (
    <div
      className="flex shrink-0 items-center justify-center rounded-full font-bold text-white"
      style={{
        backgroundColor: getAvatarColor(name),
        fontSize: Math.round(size * 0.44),
        height: size,
        width: size,
      }}
    >
      {(name || "?").charAt(0).toUpperCase()}
    </div>
  );
}

export function getProviderLogo(provider) {
  const idp = provider.type.toLowerCase().trim().split(" ")[0];
  const url = getProviderLogoURL(provider);
  return <img width={30} height={30} src={url} alt={idp} className="h-[30px] w-[30px] object-contain" />;
}

export function copyToClipboard(text: string) {
  copy(text);
  showMessage("success", i18next.t("general:Copied to clipboard successfully"));
}

export function getClickable(text, label: React.ReactNode = text) {
  return (
    <button
      type="button"
      className="text-left underline-offset-4 hover:underline"
      onClick={() => copyToClipboard(text)}
    >
      {label}
    </button>
  );
}

// Sort order coming from the data table, translated to what the Casdoor API expects.
export function toApiSortOrder(order?: "asc" | "desc" | null) {
  if (order === "asc") {
    return "ascend";
  }
  if (order === "desc") {
    return "descend";
  }
  return "";
}

export function getThemeData(organization, application) {
  if (application?.themeData?.isEnabled) {
    return application.themeData;
  } else if (organization?.themeData?.isEnabled) {
    return organization.themeData;
  } else {
    return Conf.ThemeDefault;
  }
}


export function getAlgorithmNames(themeData) {
  const algorithms = [themeData?.themeType !== "dark" ? "default" : "dark"];
  if (themeData?.isCompact === true) {
    algorithms.push("compact");
  }

  return algorithms;
}

/**
 * Casdoor's own wordmark, which `object/init.go` stores as the built-in
 * organization's and application's logo. It is not this deployment's brand, so
 * it is treated as no logo at all.
 */
function isDefaultCasdoorLogo(logo: string | undefined | null) {
  return typeof logo === "string" && /\/img\/casdoor-logo_1185x256(_dark)?\.png$/.test(logo);
}

/**
 * The logo to paint for the current theme: an explicit `logoDark` wins in dark
 * mode, otherwise the logo itself. Empty when there is none, or only Casdoor's
 * default wordmark.
 */
export function getThemedLogo(
  logo: string | undefined | null,
  logoDark: string | undefined | null,
  themes: string[],
) {
  if (themes.includes("dark") && logoDark && !isDefaultCasdoorLogo(logoDark)) {
    return logoDark;
  }
  return logo && !isDefaultCasdoorLogo(logo) ? logo : "";
}


export const OtherProviderInfo = {
  Email: {
    "Default": {
      logo: `${StaticBaseUrl}/img/email_default.png`,
      url: "",
    },
  },
  Storage: {
    "Local File System": {
      logo: `${StaticBaseUrl}/img/social_file.png`,
      url: "",
    },
  },
  SAML: {
    "Aliyun IDaaS": {
      logo: `${StaticBaseUrl}/img/social_aliyun.png`,
      url: "https://aliyun.com/product/idaas",
    },
    "Keycloak": {
      logo: `${StaticBaseUrl}/img/social_keycloak.png`,
      url: "https://www.keycloak.org/",
    },
    "Custom": {
      logo: `${StaticBaseUrl}/img/social_custom.png`,
      url: "https://door.casdoor.com/",
    },
    "Custom Flexible": {
      logo: `${StaticBaseUrl}/img/social_custom.png`,
      url: "https://door.casdoor.com/",
    },
  },
  Captcha: {
    "Default": {
      logo: `${StaticBaseUrl}/img/captcha_default.png`,
      url: "https://pkg.go.dev/github.com/dchest/captcha",
    },
    "Cloudflare Turnstile": {
      logo: `${StaticBaseUrl}/img/social_cloudflare.png`,
      url: "https://www.cloudflare.com/products/turnstile/",
    },
    "ALTCHA": {
      logo: `${StaticBaseUrl}/img/social_altcha.svg`,
      url: "https://altcha.org",
    },
  },
  Audit: {
    "Syslog": {
      logo: `${StaticBaseUrl}/img/social_default.png`,
      url: "https://datatracker.ietf.org/doc/html/rfc5424",
    },
  },
};

export const GetTranslatedUserItems = () => {
  return [
    {name: "Organization", label: i18next.t("general:Organization")},
    {name: "ID", label: i18next.t("general:ID")},
    {name: "Name", label: i18next.t("general:Name")},
    {name: "Display name", label: i18next.t("general:Display name")},
    {name: "First name", label: i18next.t("general:First name")},
    {name: "Last name", label: i18next.t("general:Last name")},
    {name: "Avatar", label: i18next.t("general:Avatar")},
    {name: "User type", label: i18next.t("general:User type")},
    {name: "Password", label: i18next.t("general:Password")},
    {name: "Email", label: i18next.t("general:Email")},
    {name: "Country/Region", label: i18next.t("user:Country/Region")},
    {name: "Location", label: i18next.t("user:Location")},
    {name: "Address", label: i18next.t("user:Address")},
    {name: "Addresses", label: i18next.t("user:Addresses")},
    {name: "Affiliation", label: i18next.t("user:Affiliation")},
    {name: "Title", label: i18next.t("general:Title")},
    {name: "ID card type", label: i18next.t("user:ID card type")},
    {name: "ID card", label: i18next.t("user:ID card")},
    {name: "ID card info", label: i18next.t("user:ID card info")},
    {name: "Real name", label: i18next.t("application:Real name")},
    {name: "ID verification", label: i18next.t("user:ID verification")},
    {name: "Homepage", label: i18next.t("user:Homepage")},
    {name: "Bio", label: i18next.t("user:Bio")},
    {name: "Tag", label: i18next.t("general:Tag")},
    {name: "Language", label: i18next.t("user:Language")},
    {name: "Gender", label: i18next.t("user:Gender")},
    {name: "Birthday", label: i18next.t("user:Birthday")},
    {name: "Education", label: i18next.t("user:Education")},
    {name: "UID number", label: i18next.t("general:UID number")},
    {name: "Score", label: i18next.t("user:Score")},
    {name: "Karma", label: i18next.t("user:Karma")},
    {name: "Ranking", label: i18next.t("user:Ranking")},
    {name: "Signup application", label: i18next.t("general:Signup application")},
    {name: "Register type", label: i18next.t("user:Register type")},
    {name: "Register source", label: i18next.t("user:Register source")},
    {name: "API key", label: i18next.t("general:API key")},
    {name: "Groups", label: i18next.t("general:Groups")},
    {name: "Roles", label: i18next.t("general:Roles")},
    {name: "Permissions", label: i18next.t("general:Permissions")},
    {name: "3rd-party logins", label: i18next.t("user:3rd-party logins")},
    {name: "Properties", label: i18next.t("user:Properties")},
    {name: "Is online", label: i18next.t("user:Is online")},
    {name: "Is admin", label: i18next.t("user:Is admin")},
    {name: "Is forbidden", label: i18next.t("user:Is forbidden")},
    {name: "Is deleted", label: i18next.t("user:Is deleted")},
    {name: "Need update password", label: i18next.t("user:Need update password")},
    {name: "IP whitelist", label: i18next.t("general:IP whitelist")},
    {name: "Multi-factor authentication", label: i18next.t("mfa:Multi-factor authentication")},
    {name: "Last change password time", label: i18next.t("user:Last change password time")},
    {name: "Deleted time", label: i18next.t("user:Deleted time")},
    {name: "Last signin time", label: i18next.t("user:Last signin time")},
    {name: "Last signin IP", label: i18next.t("user:Last signin IP")},
    {name: "Managed accounts", label: i18next.t("user:Managed accounts")},
    {name: "MFA accounts", label: i18next.t("user:MFA accounts")},
    {name: "MFA items", label: i18next.t("general:MFA items")},
  ];
};

/** Every ISO 3166-1 country/region with its English name. */
export function getRegionData(): {code: string; name: string}[] {
  return Object.entries(initCountries().getNames("en")).map(([code, name]) => ({code, name: name as string}));
}

export function isProviderVisible(providerItem) {
  if (providerItem.provider === undefined || providerItem.provider === null) {
    return false;
  }

  if (!["OAuth", "SAML"].includes(providerItem.provider.category)) {
    return false;
  }

  return true;
}

export function isResponseDenied(data) {
  if (data.msg === "Unauthorized operation" || data.msg === "未授权的操作") {
    return true;
  }
  return false;
}

export function isProviderVisibleForSignUp(providerItem) {
  if (providerItem.canSignUp === false) {
    return false;
  }

  return isProviderVisible(providerItem);
}

export function isProviderVisibleForSignIn(providerItem) {
  if (providerItem.canSignIn === false) {
    return false;
  }

  return isProviderVisible(providerItem);
}

export function isProviderPrompted(providerItem) {
  return isProviderVisible(providerItem) && providerItem.prompted;
}

export function isSignupItemPrompted(signupItem) {
  return signupItem.visible && signupItem.prompted;
}

// the signup items the prompt page can ask for, and the user field each one fills
export const PromptedSignupItemFields: Record<string, string> = {
  "Display name": "displayName",
  "Email": "email",
  "Country/Region": "region",
};

export function getAllPromptedProviderItems(application) {
  return application.providers?.filter(providerItem => isProviderPrompted(providerItem));
}

export function getAllPromptedSignupItems(application) {
  return application.signupItems?.filter(signupItem => isSignupItemPrompted(signupItem));
}

export function getSignupItem(application, itemName) {
  const signupItems = application.signupItems?.filter(signupItem => signupItem.name === itemName);
  if (signupItems?.length > 0) {
    return signupItems[0];
  }
  return null;
}

export function isValidEmail(email) {
  // https://github.com/yiminghe/async-validator/blob/057b0b047f88fac65457bae691d6cb7c6fe48ce1/src/rule/type.ts#L9
  const emailRegex = /^(([^<>()[\]\\.,;:\s@"]+(\.[^<>()[\]\\.,;:\s@"]+)*)|(".+"))@((\[[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}])|(([a-zA-Z\-0-9]+\.)+[a-zA-Z]{2,}))$/;
  return emailRegex.test(email);
}

export function isValidRealName(name) {
  return /^[一-龥]{2,6}(?:·[一-龥]{1,10})*$/.test(name ?? "");
}

export function isAffiliationPrompted(application) {
  const signupItem = getSignupItem(application, "Affiliation");
  if (signupItem === null) {
    return false;
  }

  return signupItem.prompted;
}

export function hasPromptPage(application) {
  const providerItems = getAllPromptedProviderItems(application);
  if (providerItems?.length > 0) {
    return true;
  }

  const signupItems = getAllPromptedSignupItems(application);
  if (signupItems?.filter(item => PromptedSignupItemFields[item.name] !== undefined).length > 0) {
    return true;
  }

  return isAffiliationPrompted(application);
}

function isAffiliationAnswered(user, application) {
  if (!isAffiliationPrompted(application)) {
    return true;
  }

  if (user === null) {
    return false;
  }
  return user.affiliation !== "";
}

function isProviderItemAnswered(user, application, providerItem) {
  if (user === null) {
    return false;
  }

  const provider = providerItem.provider;
  const linkedValue = user[provider.type.toLowerCase()];
  return linkedValue !== undefined && linkedValue !== "";
}

function isSignupItemAnswered(user, signupItem) {
  if (user === null) {
    return false;
  }

  const field = PromptedSignupItemFields[signupItem.name];
  if (field === undefined) {
    return true;
  }

  const value = user[field];
  if (signupItem.name === "Display name" && signupItem.rule === "Real name") {
    // a third-party nickname fills the display name but is not a real name
    return isValidRealName(value);
  }
  return value !== undefined && value !== null && value !== "";
}

export function isPromptAnswered(user, application) {
  if (!isAffiliationAnswered(user, application)) {
    return false;
  }

  const providerItems = getAllPromptedProviderItems(application);
  for (let i = 0; i < providerItems.length; i++) {
    if (!isProviderItemAnswered(user, application, providerItems[i])) {
      return false;
    }
  }

  const signupItems = getAllPromptedSignupItems(application);
  for (let i = 0; i < signupItems.length; i++) {
    if (!isSignupItemAnswered(user, signupItems[i])) {
      return false;
    }
  }
  return true;
}

export const MfaRuleRequired = "Required";
export const MfaRulePrompted = "Prompted";
export const MfaRuleOptional = "Optional";

export const RequiredUpdatePassword = "RequiredUpdatePassword";

export function goToUpdatePassword(applicationName?: string) {
  // remember where the login was started from, to go back after the password is updated
  const signinUrl = localStorage.getItem("signinUrl");
  if (signinUrl) {
    sessionStorage.setItem("signinUrl", signinUrl);
  }
  goToLink(applicationName ? `/update-password/${encodeURIComponent(applicationName)}` : "/update-password");
}

export function isRequiredEnableMfa(user, organization) {
  if (!user || !organization || (!organization.mfaItems && !user.mfaItems)) {
    return false;
  }
  return getMfaItemsByRules(user, organization, [MfaRuleRequired]).length > 0;
}

/** The MFA types the user may set up: the user's own MFA items, else the organization's. An empty list allows all types. */
export function getAllowedMfaTypes(user, organization): string[] {
  let mfaItems = organization?.mfaItems ?? [];
  if (user?.mfaItems && user.mfaItems.length !== 0) {
    mfaItems = user.mfaItems;
  }
  return (mfaItems ?? []).map((mfaItem) => mfaItem.name);
}

export function getMfaItemsByRules(user, organization, mfaRules = []) {
  if (!user || !organization || (!organization.mfaItems && !user.mfaItems)) {
    return [];
  }

  let mfaItems = organization.mfaItems;
  if (user.mfaItems && user.mfaItems.length !== 0) {
    mfaItems = user.mfaItems;
  }

  if (mfaItems === null) {
    return [];
  }

  return mfaItems.filter((mfaItem) => mfaRules.includes(mfaItem.rule))
    .filter((mfaItem) => user.multiFactorAuths.some((mfa) => mfa.mfaType === mfaItem.name && !mfa.enabled));
}

export function parseObject(s) {
  try {
    return eval("(" + s + ")");
  } catch (e) {
    return null;
  }
}

export function parseJson(s) {
  if (s === "") {
    return null;
  } else {
    return JSON.parse(s);
  }
}

export function myParseInt(i) {
  const res = parseInt(i);
  return isNaN(res) ? 0 : res;
}

export function isScriptUrl(link) {
  try {
    const protocol = new URL(link, window.location.href).protocol;
    return protocol === "javascript:" || protocol === "data:" || protocol === "vbscript:";
  } catch (e) {
    return false;
  }
}

let leavingPage = false;

// a custom scheme hands the link to a native app and a fragment of this page stays on it
function unloadsPage(link) {
  try {
    const url = new URL(link, window.location.href);
    if (url.protocol !== "http:" && url.protocol !== "https:") {
      return false;
    }
    return !(url.hash !== "" && url.href.split("#")[0] === window.location.href.split("#")[0]);
  } catch {
    return false;
  }
}

/** Whether goToLink() or createFormAndSubmit() has sent the browser to another page that is still loading. */
export function isLeavingPage() {
  return leavingPage;
}

/** Calls onRestored when the browser shows this page again from its back-forward cache. */
export function onPageRestored(onRestored) {
  const onPageShow = (event) => {
    if (event.persisted) {
      leavingPage = false;
      onRestored();
    }
  };
  window.addEventListener("pageshow", onPageShow);
  return () => window.removeEventListener("pageshow", onPageShow);
}

export function goToLink(link) {
  if (isScriptUrl(link)) {
    return;
  }
  const href = withBasePath(link);
  leavingPage = unloadsPage(href);
  window.location.href = href;
}


export function isAdminUser(account) {
  if (account === undefined || account === null) {
    return false;
  }
  return account.owner === "built-in";
}

export function isLocalAdminUser(account) {
  if (account === undefined || account === null) {
    return false;
  }
  return account.isAdmin === true || isAdminUser(account);
}

export function deepCopy(obj) {
  return Object.assign({}, obj);
}

export function addRow(array, row, position = "end") {
  return position === "end" ? [...array, row] : [row, ...array];
}

export function deleteRow(array, i) {
  // return array = array.slice(0, i).concat(array.slice(i + 1));
  return [...array.slice(0, i), ...array.slice(i + 1)];
}

export function swapRow(array, i, j) {
  return [...array.slice(0, i), array[j], ...array.slice(i + 1, j), array[i], ...array.slice(j + 1)];
}

export function trim(str, ch) {
  if (str === undefined) {
    return undefined;
  }

  let start = 0;
  let end = str.length;

  while (start < end && str[start] === ch) {++start;}

  while (end > start && str[end - 1] === ch) {--end;}

  return (start > 0 || end < str.length) ? str.substring(start, end) : str;
}

// A custom CSS value may or may not already be wrapped in <style> tags, the editor accepts both.
export function getStyleInnerCss(css) {
  if (!css) {
    return css;
  }
  return css.replace(/<\/?style[^>]*>/gi, "");
}

export function getShortText(s, maxLength = 35) {
  if (s.length > maxLength) {
    return `${s.slice(0, maxLength)}...`;
  } else {
    return s;
  }
}

export function getFriendlyUserName(account) {
  if (account.firstName !== "" && account.lastName !== "") {
    return `${account.firstName}, ${account.lastName}`;
  } else if (account.displayName !== "") {
    return account.displayName;
  } else if (account.name !== "") {
    return account.name;
  } else {
    return account.id;
  }
}

export function getFriendlyFileSize(size) {
  if (size < 1024) {
    return size + " B";
  }

  const i = Math.floor(Math.log(size) / Math.log(1024));
  let num: any = (size / Math.pow(1024, i));
  const round = Math.round(num);
  num = round < 10 ? num.toFixed(2) : round < 100 ? num.toFixed(1) : round;
  return `${num} ${"KMGTPEZY"[i - 1]}B`;
}

function getHashInt(s) {
  let hash = 0;
  if (s.length !== 0) {
    for (let i = 0; i < s.length; i++) {
      const char = s.charCodeAt(i);
      hash = ((hash << 5) - hash) + char;
      hash = hash & hash;
    }
  }

  if (hash < 0) {
    hash = -hash;
  }
  return hash;
}

export function getAvatarColor(s) {
  const colorList = ["#f56a00", "#7265e6", "#ffbf00", "#00a2ae"];
  const hash = getHashInt(s);
  return colorList[hash % 4];
}

export function getEffectiveAvatarUrl(user) {
  return user.avatar || user.permanentAvatar || "";
}


export function getLanguage() {
  return "en";
}

export function getAcceptLanguage() {
  return "en";
}


export function isCustomOAuthType(type) {
  return type === "Custom" || type === "OIDC";
}

export function getProviderLogoURL(provider) {
  if (isCustomOAuthType(provider.type) && provider.customLogo) {
    return provider.customLogo;
  }
  if (provider.category === "OAuth") {
    const type = isCustomOAuthType(provider.type) ? "Custom" : provider.type;
    return `${StaticBaseUrl}/img/social_${type.toLowerCase()}.png`;
  } else {
    const info = OtherProviderInfo[provider.category]?.[provider.type];
    // avoid crash when provider is not found
    if (info) {
      return info.logo;
    }
    return "";
  }
}

export function getProviderTypeOptions(category) {
  if (category === "OAuth") {
    return [
      {id: "Google", name: "Google"},
      {id: "AzureAD", name: "Azure AD"},
      {id: "OIDC", name: "OIDC"},
      {id: "Custom", name: "Custom"},
    ];
  } else if (category === "Email") {
    return [{id: "Default", name: "Default"}];
  } else if (category === "Storage") {
    return [{id: "Local File System", name: "Local File System"}];
  } else if (category === "SAML") {
    return [
      {id: "Aliyun IDaaS", name: "Aliyun IDaaS"},
      {id: "Keycloak", name: "Keycloak"},
      {id: "Custom", name: "Custom"},
      {id: "Custom Flexible", name: "Custom Flexible"},
    ];
  } else if (category === "Captcha") {
    return [
      {id: "Default", name: "Default"},
      {id: "Cloudflare Turnstile", name: "Cloudflare Turnstile"},
      {id: "ALTCHA", name: "ALTCHA"},
    ];
  } else if (category === "Audit") {
    return [{id: "Syslog", name: "Syslog"}];
  } else {
    return [];
  }
}

export function getCryptoAlgorithmOptions(cryptoAlgorithm) {
  if (cryptoAlgorithm.startsWith("ES")) {
    return [];
  } else {
    return (
      [
        {id: 1024, name: "1024"},
        {id: 2048, name: "2048"},
        {id: 4096, name: "4096"},
      ]
    );
  }
}

export function isSigninMethodHidden(signinMethod) {
  // the "Hide password" rule used to be named "Hide-Password", the applications
  // configured before the rename still store the legacy value
  return signinMethod?.rule === "Hide password" || signinMethod?.rule === "Hide-Password";
}

function isSigninMethodEnabled(application, signinMethod) {
  if (application && application.signinMethods) {
    return application.signinMethods.filter(item => item.name === signinMethod && !isSigninMethodHidden(item)).length > 0;
  } else {
    return false;
  }
}

export const CaptchaRule = {
  Always: "Always",
  Never: "Never",
  Dynamic: "Dynamic",
  InternetOnly: "Internet-Only",
};

export function getCaptchaProviderItems(application) {
  const providers = application?.providers;
  if (!providers) {
    return [];
  }

  return providers.filter(providerItem => providerItem?.provider?.category === "Captcha");
}

export function getCaptchaRule(application) {
  const captchaProviderItems = getCaptchaProviderItems(application);
  if (captchaProviderItems.some(providerItem => providerItem.rule === CaptchaRule.Always)) {
    return CaptchaRule.Always;
  } else if (captchaProviderItems.some(providerItem => providerItem.rule === CaptchaRule.Dynamic)) {
    return CaptchaRule.Dynamic;
  } else if (captchaProviderItems.some(providerItem => providerItem.rule === CaptchaRule.InternetOnly)) {
    return CaptchaRule.InternetOnly;
  }

  return CaptchaRule.Never;
}

export function getSigninItem(application, name) {
  return application?.signinItems?.find(signinItem => signinItem.name === name);
}

// An item the application does not list at all keeps its default place on the page.
export function isSigninItemVisible(application, name) {
  return getSigninItem(application, name)?.visible !== false;
}

// "Text 1".."Text 5" and the items added by the admin carry raw HTML instead of a widget.
export function isCustomFormItem(item) {
  return item?.isCustom === true || `${item?.name ?? ""}`.startsWith("Text ");
}

// An unset Providers rule means "small" next to a credential form and "big" without one.
export function getProvidersRule(application, item) {
  if (item?.rule && item.rule !== "None") {
    return item.rule;
  }
  const showForm = isPasswordEnabled(application) || isMagicLinkEnabled(application);
  return showForm ? "small" : "big";
}

// The login page offers a credential form, the sign-in providers or a QR panel; without any of them it has nothing to sign in with.
export function hasAnySigninMethod(application) {
  if (isPasswordEnabled(application) || isMagicLinkEnabled(application)) {
    return true;
  }
  const providersShown = (application?.signinItems ?? []).some(item => item.name === "Providers" && item.visible);
  if (providersShown && (application?.providers ?? []).some(item => isProviderVisibleForSignIn(item))) {
    return true;
  }
  return (application?.signinMethods ?? []).some(item => item.name === "Device login" && item.rule === "Login page");
}

export function getAutoSigninDefaultValue(application) {
  return getSigninItem(application, "Forgot password?")?.rule !== "Auto sign in - False";
}

export function isInlineCaptchaEnabled(application) {
  return application?.signinItems?.some(signinItem => signinItem.name === "Captcha" && signinItem.rule === "inline") || false;
}

export function isCaptchaEnabled(application) {
  return getCaptchaRule(application) !== CaptchaRule.Never;
}

export function isPasswordEnabled(application) {
  return isSigninMethodEnabled(application, "Password");
}


export function isMagicLinkEnabled(application) {
  return isSigninMethodEnabled(application, "Magic link");
}


export function getOption(label, value) {
  return {
    label,
    value,
  };
}

// getDisplayNameOption returns an option whose value is "owner/name" and whose label is
// "displayName (owner/name)", so that the item can be recognized by both its display name and its ID.
export function getDisplayNameOption(item) {
  const id = `${item.owner}/${item.name}`;
  return getOption(item.displayName ? `${item.displayName} (${id})` : id, id);
}

export function getArrayItem(array, key, value) {
  const res = array.filter(item => item[key] === value)[0];
  return res;
}

export function getNewRowNameForTable(table, rowName) {
  const emptyCount = table.filter(row => row.name.includes(rowName)).length;
  let res = rowName;
  for (let i = 0; i < emptyCount; i++) {
    res = res + " ";
  }
  return res;
}


export function getTagColor(_s?: string) {
  return "processing";
}


export function getApplicationName(application) {
  let name = `${application?.owner}/${application?.name}`;

  if (application?.isShared && application?.organization) {
    name += `-org-${application.organization}`;
  }

  return name;
}

export function getApplicationDisplayName(application) {
  if (application.isShared) {
    return `${application.name}(Shared)`;
  }
  return application.name;
}

export function getRandomName() {
  return Math.random().toString(36).slice(-6);
}

/**
 * Remembers where to land after sign-in. Only same-site paths are kept, so a
 * crafted ?from= link cannot bounce the user to another site.
 */
export function setFromLink(from) {
  if (typeof from === "string" && isSafeReturnPath(from) && !from.startsWith("/login")) {
    sessionStorage.setItem("from", from);
  } else {
    sessionStorage.removeItem("from");
  }
}

export function getFromLink() {
  const from = sessionStorage.getItem("from");
  if (from === null) {
    return "/";
  }
  return from;
}

export function scrollToDiv(divId) {
  if (divId) {
    const ele = document.getElementById(divId);
    if (ele) {
      ele.scrollIntoView({behavior: "smooth"});
    }
  }
}

export function inIframe() {
  try {
    return window !== window.parent;
  } catch (e) {
    return true;
  }
}

export function getOrganization() {
  const organization = localStorage.getItem("organization");
  return organization !== null ? organization : "All";
}

export function setOrganization(organization) {
  localStorage.setItem("organization", organization);
  window.dispatchEvent(new Event("storageOrganizationChanged"));
}

export function getRequestOrganization(account) {
  if (isAdminUser(account)) {
    return getOrganization() === "All" ? account.owner : getOrganization();
  }
  return account.owner;
}

export function isDefaultOrganizationSelected(account) {
  if (isAdminUser(account)) {
    return getOrganization() === "All";
  }
  return false;
}

const BuiltInObjects = [
  "api-enforcer-built-in",
  "user-enforcer-built-in",
  "api-model-built-in",
  "user-model-built-in",
  "api-adapter-built-in",
  "user-adapter-built-in",
];

export function builtInObject(obj) {
  if (obj === undefined || obj === null) {
    return false;
  }
  return obj.owner === "built-in" && BuiltInObjects.includes(obj.name);
}


export function getUserCommonFields() {
  return ["Owner", "Name", "CreatedTime", "UpdatedTime", "DeletedTime", "Id", "ExternalId", "Type", "Password", "PasswordSalt", "PasswordType", "DisplayName", "FirstName", "LastName", "Avatar", "AvatarType", "PermanentAvatar",
    "Email", "EmailVerified", "Location", "Address", "Affiliation", "Title", "IdCardType", "IdCard", "RealName", "IsVerified", "Homepage", "Bio", "Tag", "Region",
    "Language", "Gender", "Birthday", "Education", "UidNumber", "Score", "Karma", "Ranking", "IsDefaultAvatar", "IsOnline", "IsAdmin", "IsForbidden", "IsDeleted",
    "SignupApplication", "RegisterType", "RegisterSource", "CreatedIp", "LastSigninTime", "LastSigninIp",
    "PreferredMfaType", "TotpSecret", "RecoveryCodes", "MfaEmailEnabled",
    "Invitation", "InvitationCode", "Properties", "Groups"];
}

export function getEmptyFooterContent() {
  return `<style>
    #footer {
        display: none;
    }
<style>
  `;
}

export function getDefaultHtmlEmailContent() {
  return `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Verification Code Email</title>
<style>
    body { font-family: Arial, sans-serif; }
    .email-container { width: 600px; margin: 0 auto; }
    .code { font-size: 24px; margin: 20px 0; text-align: center; }
</style>
</head>
<body>
<div class="email-container">
    <p><strong>%{user.friendlyName}</strong>, here is your verification code</p>
    <p>Use this code for your transaction. It's valid for 10 minutes</p>
    <div class="code">
        %s
    </div>
    <reset-link>
      <div class="link">
         Or click this <a href="%link">link</a> to reset
      </div>
    </reset-link>
    <p>Thanks</p>
</div>
</body>
</html>`;
}

export function getDefaultInvitationHtmlEmailContent() {
  return `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Invitation Code Email</title>
<style>
    body { font-family: Arial, sans-serif; }
    .email-container { width: 600px; margin: 0 auto; }
    .code { font-size: 24px; margin: 20px 0; text-align: center; }
</style>
</head>
<body>
<div class="email-container">
    <p>You have been invited</p>
    <div class="code">
        %code
    </div>
    <reset-link>
      <div class="link">
         Or click this <a href="%link">link</a> to signup
      </div>
    </reset-link>
    <p>Thanks</p>
</div>
</body>
</html>`;
}

export function isDarkTheme(themeAlgorithm) {
  return themeAlgorithm && themeAlgorithm.includes("dark");
}


export function getApiPaths() {
  const objects = ["organization", "group", "user", "application", "provider", "resource", "cert", "role", "permission", "model", "adapter", "enforcer", "session", "token", "invitation"];
  const res = [];

  // Auth and user session APIs
  res.push("signup", "login", "logout", "sso-logout", "unlink");
  res.push("new-user"); // Custom event for new user creation

  // CRUD operations for objects
  objects.forEach(obj => {
    ["add", "update", "delete"].forEach(action => {
      res.push(`${action}-${obj}`);
    });
    if (obj === "user") {
      res.push("remove-user-from-group");
      res.push("check-user-password", "set-password", "reset-email-or-phone", "merge-user");
      res.push("forbid-user", "unforbid-user"); // Custom events for the user being forbidden or unforbidden by any path
    }
    if (obj === "resource") {
      res.push("upload-resource");
    }
    if (obj === "invitation") {
      res.push("send-invitation");
    }
    if (obj === "enforcer") {
      res.push("enforce", "batch-enforce");
    }
    if (obj === "session") {
      res.push("is-session-duplicated");
    }
  });

  // Special cases that don't follow the standard pattern
  res.push("add-policy", "update-policy", "remove-policy");
  res.push("delete-mfa", "set-preferred-mfa");

  // MFA setup APIs
  res.push("mfa/setup/initiate", "mfa/setup/verify", "mfa/setup/enable");

  // OAuth APIs
  res.push("login/oauth/access_token", "login/oauth/refresh_token", "login/oauth/introspect");

  // Verification and communication APIs
  res.push("send-verification-code", "verify-code", "verify-captcha");
  res.push("send-email");

  // SAML APIs
  res.push("acs", "saml/metadata");

  // Monitoring and health APIs
  res.push("health", "metrics");

  // Other APIs
  res.push("callback", "device-auth");
  res.push("user", "userinfo");

  return res;
}

export function getVersionInfo(text, siteName) {
  if (text === "") {
    return null;
  }

  try {
    const versionInfo = JSON.parse(text);
    const link = versionInfo?.version !== "" ? `${getRepoUrl(siteName)}/releases/tag/${versionInfo?.version}` : "";
    let versionText = versionInfo?.version !== "" ? versionInfo?.version : "Unknown version";
    if (versionInfo?.commitOffset > 0) {
      versionText += ` (ahead+${versionInfo?.commitOffset})`;
    }

    return {text: versionText, link: link};
  } catch (e) {
    return {text: "", link: ""};
  }
}

function getOriginalName(name) {
  const tokens = name.split("_");
  if (tokens.length > 0) {
    return tokens[0];
  } else {
    return name;
  }
}

export function getRepoUrl(name) {
  name = getOriginalName(name);
  if (name === "casdoor") {
    return "https://github.com/casdoor/casdoor";
  } else {
    return `https://github.com/casbin/${name}`;
  }
}

export function createFormAndSubmit(url, params) {
  if (isScriptUrl(url)) {
    return;
  }
  const form = document.createElement("form");
  form.method = "post";
  form.action = url;

  for (const k in params) {
    if (!params[k]) {
      continue;
    }
    const input = document.createElement("input");
    input.type = "hidden";
    input.name = k;
    input.value = params[k];
    form.appendChild(input);
  }

  document.body.appendChild(form);
  leavingPage = unloadsPage(url);
  form.submit();
  setTimeout(() => {form.remove();}, 500);
}

/** The "Forgot password?" target, which an application may override with its own `forgetUrl`. */
export function getForgetLink(application) {
  if (!application) {
    return null;
  } else if (authConfig.appName === application.name) {
    return "/forget";
  } else if (!application.forgetUrl) {
    return `/forget/${application.name}`;
  }
  return application.forgetUrl;
}

/** The backend never signs anyone up into the built-in organization, whose members are global admins. */
export function isSignupAllowed(application) {
  return !!application?.enableSignUp && application.organization !== "built-in";
}

/** The OAuth params have to survive the hop, or the signup cannot hand back a code. */
export function getSignupLink(application) {
  if (!application) {
    return null;
  }

  let url;
  if (application.signupUrl) {
    // the application's own signup page, also when signing in through OAuth
    url = application.signupUrl;
  } else if (getRoutePath().includes("/login/oauth/authorize")) {
    url = getRoutePath().replace("/login/oauth/authorize", "/signup/oauth/authorize");
  } else if (authConfig.appName === application.name) {
    url = "/signup";
  } else {
    url = application.isShared
      ? `/signup/${application.name}-org-${application.organization}`
      : `/signup/${application.name}`;
  }
  return url + window.location.search;
}

/** The sign-in URL carries the OAuth params, so remember it before leaving for the signup or forget page. */
export function storeSigninUrl() {
  sessionStorage.setItem("signinUrl", getRoutePath() + window.location.search);
}

export function getStoredSigninUrl() {
  const signinUrl = sessionStorage.getItem("signinUrl");
  return signinUrl?.startsWith("/") ? signinUrl : "";
}

export function getLoginLink(application) {
  let url;
  if (application === null) {
    url = null;
  } else if (getRoutePath().includes("/signup/oauth/authorize")) {
    url = getRoutePath().replace("/signup/oauth/authorize", "/login/oauth/authorize");
  } else if (authConfig.appName === application.name) {
    url = "/login";
  } else if (application.signinUrl === "") {
    url = trim(application.homepageUrl, "/") + "/login";
  } else {
    url = application.signinUrl;
  }
  return url + window.location.search;
}
