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

// Query-string helpers for the sign-in flows (OAuth / SAML), ported
// verbatim from web/src/auth/Util.js minus its antd renderers.

import * as Setting from "@/lib/setting";

function getRefinedValue(value) {
  return value ?? "";
}

function getRawGetParameter(key) {
  const fullUrl = window.location.href;
  const token = fullUrl.split(`${key}=`)[1];
  if (!token) {
    return "";
  }

  let res = token.split("&")[0];
  if (!res) {
    return "";
  }

  res = decodeURIComponent(res);
  return res;
}

// the SAML HTTP-Redirect and HTTP-POST bindings spell "SAMLRequest" differently
export function getParameterIgnoreCase(params: URLSearchParams, key: string): string | null {
  const target = key.toLowerCase();
  let result: string | null = null;
  params.forEach((val, name) => {
    if (result === null && name.toLowerCase() === target) {
      result = val;
    }
  });
  return result;
}

// getRelayState returns the RelayState in the URL, it is used by the SAML IdP-initiated SSO,
// where there is no SAMLRequest and getOAuthGetParameters() returns null
export function getRelayState() {
  const queries = new URLSearchParams(window.location.search);
  const lowercaseQueries = {};
  queries.forEach((val, key) => {lowercaseQueries[key.toLowerCase()] = val;});

  return getRefinedValue(lowercaseQueries["RelayState".toLowerCase()]);
}

export function getOAuthGetParameters(params?: any): any {
  const queries = (params !== undefined) ? params : new URLSearchParams(window.location.search);
  const lowercaseQueries = {};
  queries.forEach((val, key) => {lowercaseQueries[key.toLowerCase()] = val;});

  const clientId = getRefinedValue(queries.get("client_id"));
  const responseType = getRefinedValue(queries.get("response_type"));

  let redirectUri = getRawGetParameter("redirect_uri");
  if (redirectUri === "") {
    redirectUri = getRefinedValue(queries.get("redirect_uri"));
  }

  let scope = getRefinedValue(queries.get("scope"));
  if (redirectUri.includes("#") && scope === "") {
    scope = getRawGetParameter("scope");
  }

  let state = getRefinedValue(queries.get("state"));
  if (redirectUri.includes("#") && state === "") {
    state = getRawGetParameter("state");
  }

  const nonce = getRefinedValue(queries.get("nonce"));
  const challengeMethod = getRefinedValue(queries.get("code_challenge_method"));
  const codeChallenge = getRefinedValue(queries.get("code_challenge"));
  const responseMode = getRefinedValue(queries.get("response_mode"));
  const samlRequest = getRefinedValue(lowercaseQueries["samlRequest".toLowerCase()]);
  const relayState = getRefinedValue(lowercaseQueries["RelayState".toLowerCase()]);
  const noRedirect = getRefinedValue(lowercaseQueries["noRedirect".toLowerCase()]);
  const resource = getRefinedValue(queries.get("resource"));
  const prompt = getRefinedValue(queries.get("prompt"));
  const maxAge = getRefinedValue(queries.get("max_age"));

  if (clientId === "" && samlRequest === "") {
    // login
    return null;
  } else {
    // code
    return {
      clientId: clientId,
      responseType: responseType,
      redirectUri: redirectUri,
      scope: scope,
      state: state,
      nonce: nonce,
      challengeMethod: challengeMethod,
      codeChallenge: codeChallenge,
      responseMode: responseMode,
      samlRequest: samlRequest,
      relayState: relayState,
      noRedirect: noRedirect,
      resource: resource,
      prompt: prompt,
      maxAge: maxAge,
      type: "code",
    };
  }
}

/**
 * Sends an authorization response (or error) back to the client the way the request asks for:
 * response_mode=form_post as a POST form, otherwise in the query string for the code flow and in
 * the fragment for the implicit and hybrid flows, unless response_mode says otherwise. Tokens never
 * go in the query string, whatever response_mode asks.
 */
export function sendOAuthResponse(oAuthParams: any, payload: Record<string, string>) {
  if (oAuthParams.state) {
    payload.state = oAuthParams.state;
  }
  payload.iss = Setting.getOAuthIssuer();
  if (oAuthParams.responseMode === "form_post") {
    Setting.createFormAndSubmit(oAuthParams.redirectUri, payload);
    return;
  }
  const hasToken = "access_token" in payload || "id_token" in payload;
  const inFragment = oAuthParams.responseMode === "fragment" || hasToken ||
    (oAuthParams.responseMode !== "query" && (oAuthParams.responseType || "code") !== "code");
  const concatChar = inFragment ? "#" : oAuthParams.redirectUri.includes("?") ? "&" : "?";
  Setting.goToLink(`${oAuthParams.redirectUri}${concatChar}${new URLSearchParams(payload)}`);
}

/**
 * What the implicit and hybrid flows send back from a sign-in: a hybrid flow has the code in data
 * and the access token in data2, an implicit flow has the access token in data, both have the ID
 * token in data3.
 */
export function getTokenResponsePayload(responseType: string, res: any): Record<string, string> {
  const responseTypes = responseType.split(" ");
  const payload: Record<string, string> = {};
  if (responseTypes.includes("code")) {
    payload.code = res.data;
  }
  if (responseTypes.includes("token")) {
    payload.access_token = responseTypes.includes("code") ? res.data2 : res.data;
    payload.token_type = "Bearer";
  }
  if (responseTypes.includes("id_token")) {
    payload.id_token = res.data3;
  }
  return payload;
}

/** The prompt page hands the code over itself, so it gets what sendOAuthResponse needs. */
export function getPromptLink(applicationName: string, oAuthParams: any, code: string): string {
  const query = new URLSearchParams({redirectUri: oAuthParams.redirectUri, code: code, state: oAuthParams.state ?? ""});
  if (oAuthParams.responseMode) {
    query.set("responseMode", oAuthParams.responseMode);
  }
  return `/prompt/${applicationName}?${query}`;
}

// only a path on this site, browsers drop tabs and newlines from URLs; AuthCallbackHandler.js has the same check
export function isSafeReturnPath(path: string): boolean {
  return /^\/(?![/\\])[^\t\r\n]*$/.test(path);
}

export function getStateFromQueryParams(applicationName, providerName, method, isShortState) {
  let query = window.location.search;
  if (method === "link") {
    // the callback returns to the first "from" of the state, which must be the one added below
    const params = new URLSearchParams(query);
    params.delete("from");
    query = `?${params}`;
  }
  query = `${query}&application=${encodeURIComponent(applicationName)}&provider=${encodeURIComponent(providerName)}&method=${method}`;
  if (method === "link") {
    query = `${query}&from=${Setting.getRoutePath()}`;
  }
  query = `${query}&authNonce=${newAuthNonce()}`;

  // Device authorization flow: the userCode lives in the path (/login/oauth/device/:userCode),
  // not in the query string, so carry it through the social login round-trip via the state.
  const deviceMatch = window.location.pathname.match(/\/login\/oauth\/device\/([^/?]+)/);
  if (deviceMatch) {
    query = `${query}&userCode=${encodeURIComponent(deviceMatch[1])}`;
  }

  if (!isShortState) {
    return btoa(query);
  } else {
    const state = providerName;
    sessionStorage.setItem(state, query);
    return state;
  }
}

/** What a sign-in that comes back from an external provider asks /api/login for, from the request it started with. */
export function getCallbackResponseType(innerParams: URLSearchParams): string {
  const method = innerParams.get("method");
  if (method === "signup" || method === "signin") {
    if (innerParams.get("userCode")) {
      return "device";
    }
    const realRedirectUri = innerParams.get("redirect_uri");
    if (realRedirectUri === null) {
      return getParameterIgnoreCase(innerParams, "SAMLRequest") ? "saml" : "login";
    }
    if (Setting.isSelfRedirectUri(realRedirectUri)) {
      return "login";
    }
    return innerParams.get("response_type") ?? "code";
  }
  return method === "link" ? "link" : "unknown";
}

/**
 * The page a sign-in through an external provider started on, rebuilt from the request its state
 * carries: where a required MFA setup has to go back to.
 */
export function getSigninRequestUrl(innerParams: URLSearchParams): string {
  const query = new URLSearchParams(innerParams);
  const userCode = query.get("userCode");
  const application = query.get("application") ?? "";
  // provider_hint would send the now signed-in user to the provider again
  ["application", "provider", "method", "authNonce", "userCode", "provider_hint"].forEach((key) => query.delete(key));

  const responseType = getCallbackResponseType(innerParams);
  let path = "";
  if (responseType === "device") {
    path = `/login/oauth/device/${encodeURIComponent(userCode ?? "")}`;
  } else if (responseType === "saml") {
    path = `/login/saml/authorize/admin/${encodeURIComponent(application)}`;
  } else if (responseType !== "login" && query.get("client_id")) {
    path = "/login/oauth/authorize";
  }
  const search = query.toString();
  return `${Setting.getOriginUrl()}${path}${path && search ? `?${search}` : ""}`;
}

// where ProviderButtons keeps the request of a SAML sign-in, by its nonce
export const SAML_QUERY_PREFIX = "casdoor_saml_query_";

// Keep in sync with consumeAuthNonce() in public/AuthCallbackHandler.js. localStorage, not
// sessionStorage, so that a sign-in opened in a popup or another tab still finds its nonce.
const AUTH_NONCE_PREFIX = "casdoor_auth_nonce_";
const AUTH_NONCE_TTL_MS = 30 * 60 * 1000;

/** Remembers a one-time nonce for a sign-in or link this browser starts with an external provider. */
export function newAuthNonce(): string {
  const bytes = new Uint8Array(16);
  crypto.getRandomValues(bytes);
  const nonce = Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("");
  try {
    for (let i = localStorage.length - 1; i >= 0; i--) {
      const key = localStorage.key(i);
      if (key?.startsWith(AUTH_NONCE_PREFIX) && !(Date.now() - Number(localStorage.getItem(key)) < AUTH_NONCE_TTL_MS)) {
        localStorage.removeItem(key);
      }
    }
    // a kept SAML request lives as long as its nonce
    for (let i = localStorage.length - 1; i >= 0; i--) {
      const key = localStorage.key(i);
      if (key?.startsWith(SAML_QUERY_PREFIX) && localStorage.getItem(AUTH_NONCE_PREFIX + key.slice(SAML_QUERY_PREFIX.length)) === null) {
        localStorage.removeItem(key);
      }
    }
    localStorage.setItem(AUTH_NONCE_PREFIX + nonce, String(Date.now()));
  } catch {
    // without storage the callback refuses the sign-in, which is the safe outcome
  }
  return nonce;
}

/**
 * Tells whether this browser started the external sign-in or link the callback comes back from,
 * and spends the nonce. The provider's state is not bound to a session, so a callback URL made by
 * someone else would otherwise sign the victim in as the sender, or link the sender's provider
 * account to the victim (login CSRF).
 */
export function consumeAuthNonce(nonce: string | null): boolean {
  if (!nonce || !/^[0-9a-f]{32}$/.test(nonce)) {
    return false;
  }
  try {
    const issued = localStorage.getItem(AUTH_NONCE_PREFIX + nonce);
    localStorage.removeItem(AUTH_NONCE_PREFIX + nonce);
    return issued !== null && Date.now() - Number(issued) < AUTH_NONCE_TTL_MS;
  } catch {
    return false;
  }
}

export function getQueryParamsFromState(state) {
  const query = sessionStorage.getItem(state);
  if (query === null) {
    return atob(state);
  } else {
    return query;
  }
}
