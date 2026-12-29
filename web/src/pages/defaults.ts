// Default objects for newly created records, ported from the `newXxx()` methods
// of the antd list pages so that a record created from the new UI is identical
// to one created from the old one.

import dayjs from "dayjs";
import * as Conf from "@/Conf";
import * as Setting from "@/lib/setting";
import {SignupTableDefaultCssMap} from "@/lib/signup-css";
import type {Account} from "@/hooks/use-account";

const now = () => dayjs().format();

export const rbacModel = `[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = g(r.sub, p.sub) && r.obj == p.obj && r.act == p.act`;

export function newAdapter(account: Account) {
  const randomName = Setting.getRandomName();
  const owner = Setting.getRequestOrganization(account);
  return {
    owner,
    name: `adapter_${randomName}`,
    createdTime: now(),
    table: "table_name",
    useSameDb: true,
  };
}

export function newApplication(account: Account) {
  const randomName = Setting.getRandomName();
  const organizationName = Setting.getRequestOrganization(account);
  return {
    owner: "admin",
    name: `application_${randomName}`,
    organization: organizationName,
    createdTime: now(),
    displayName: `New Application - ${randomName}`,
    category: "Default",
    type: "All",
    scopes: [],
    logo: "",
    enablePassword: true,
    enableSignUp: true,
    disableSignin: false,
    enableSigninSession: false,
    enableCodeSignin: false,
    enableSamlCompress: false,
    disableSamlAttributes: false,
    providers: [],
    signinMethods: [
      {name: "Password", displayName: "Password", rule: "All"},
    ],
    signupItems: [
      {name: "ID", visible: false, required: true, rule: "Random"},
      {name: "Logo", visible: true, required: false, rule: "None", customCss: SignupTableDefaultCssMap["Logo"]},
      {name: "Username", visible: true, required: true, rule: "None"},
      {name: "Display name", visible: true, required: true, rule: "None"},
      {name: "Password", visible: true, required: true, rule: "None"},
      {name: "Confirm password", visible: true, required: true, rule: "None"},
      {name: "Email", visible: true, required: true, rule: "Normal"},
      {name: "Agreement", visible: true, required: true, rule: "None"},
      {name: "Signup button", visible: true, required: true, rule: "None"},
      {name: "Providers", visible: true, required: true, rule: "None", customCss: SignupTableDefaultCssMap["Providers"]},
    ],
    grantTypes: ["authorization_code", "client_credentials", "token", "id_token", "refresh_token"],
    cert: "cert-built-in",
    redirectUris: ["http://localhost:9000/callback"],
    // the empty tokenFormat and tokenFields will be filled with the organization's
    // "defaultTokenFormat" and "defaultTokenFields" by the backend
    tokenFormat: "",
    tokenFields: [],
    expireInHours: 24 * 7,
    refreshExpireInHours: 24 * 7,
    cookieExpireInHours: 24 * 30,
    formOffset: 2,
  };
}

export function newCert(account: Account, ownerOverride?: string) {
  const randomName = Setting.getRandomName();
  const owner = Setting.isDefaultOrganizationSelected(account) ? ownerOverride ?? "admin" : Setting.getRequestOrganization(account);
  return {
    owner,
    name: `cert_${randomName}`,
    createdTime: now(),
    displayName: `New Cert - ${randomName}`,
    scope: "JWT",
    type: "x509",
    cryptoAlgorithm: "RS256",
    bitSize: 4096,
    expireInYears: 20,
    certificate: "",
    privateKey: "",
  };
}

export function newEnforcer(account: Account) {
  const randomName = Setting.getRandomName();
  const owner = Setting.getRequestOrganization(account);
  return {
    owner,
    name: `enforcer_${randomName}`,
    createdTime: now(),
    displayName: `New Enforcer - ${randomName}`,
  };
}

export function newGroup(account: Account) {
  const randomName = Setting.getRandomName();
  const owner = Setting.getRequestOrganization(account);
  return {
    owner,
    name: `group_${randomName}`,
    createdTime: now(),
    updatedTime: now(),
    displayName: `New Group - ${randomName}`,
    type: "Virtual",
    parentId: owner,
    isTopGroup: true,
    isEnabled: true,
  };
}

export function newInvitation(account: Account) {
  const randomName = Setting.getRandomName();
  const owner = Setting.getRequestOrganization(account);
  const code = Math.random().toString(36).slice(-10);
  return {
    owner,
    name: `invitation_${randomName}`,
    createdTime: now(),
    updatedTime: now(),
    displayName: `New Invitation - ${randomName}`,
    code,
    defaultCode: code,
    quota: 1,
    usedCount: 0,
    application: "All",
    username: "",
    email: "",
    signupGroup: "",
    expireTime: "",
    state: "Active",
  };
}

export function newKey(account: Account) {
  const randomName = Setting.getRandomName();
  const owner = Setting.getRequestOrganization(account);
  return {
    owner,
    name: `key_${randomName}`,
    createdTime: now(),
    updatedTime: now(),
    displayName: `New Key - ${randomName}`,
    type: "Organization",
    organization: owner,
    application: "",
    user: "",
    accessKey: "",
    accessSecret: "",
    expireTime: "",
    state: "Active",
  };
}

export function newModel(account: Account) {
  const randomName = Setting.getRandomName();
  const owner = Setting.getRequestOrganization(account);
  return {
    owner,
    name: `model_${randomName}`,
    createdTime: now(),
    displayName: `New Model - ${randomName}`,
    modelText: rbacModel,
  };
}

export function newPermission(account: Account) {
  const randomName = Setting.getRandomName();
  const owner = Setting.getRequestOrganization(account);
  return {
    owner,
    name: `permission_${randomName}`,
    createdTime: now(),
    displayName: `New Permission - ${randomName}`,
    users: [`${account.owner}/${account.name}`],
    groups: [],
    roles: [],
    domains: [],
    resourceType: "Application",
    resources: [Conf.DefaultApplication],
    actions: ["Read"],
    effect: "Allow",
    isEnabled: true,
    submitter: account.name,
    approver: "",
    approveTime: "",
    state: Setting.isLocalAdminUser(account) ? "Approved" : "Pending",
  };
}

export function newProvider(account: Account, ownerOverride?: string) {
  const randomName = Setting.getRandomName();
  const owner = Setting.isDefaultOrganizationSelected(account) ? ownerOverride ?? "admin" : Setting.getRequestOrganization(account);
  return {
    owner,
    name: `provider_${randomName}`,
    createdTime: now(),
    displayName: `New Provider - ${randomName}`,
    category: "OAuth",
    type: "Google",
    method: "Normal",
    clientId: "",
    clientSecret: "",
    enableSignUp: true,
    host: "",
    port: 0,
    providerUrl: "",
  };
}

export function newRole(account: Account) {
  const randomName = Setting.getRandomName();
  const owner = Setting.getRequestOrganization(account);
  return {
    owner,
    name: `role_${randomName}`,
    createdTime: now(),
    displayName: `New Role - ${randomName}`,
    users: [],
    groups: [],
    roles: [],
    domains: [],
    isEnabled: true,
  };
}

export function newToken(account: Account) {
  const randomName = Setting.getRandomName();
  const organizationName = Setting.getRequestOrganization(account);
  return {
    owner: "admin",
    name: `token_${randomName}`,
    createdTime: now(),
    application: Conf.DefaultApplication,
    organization: organizationName,
    user: "admin",
    accessToken: "",
    expiresIn: 7200,
    scope: "read",
    tokenType: "Bearer",
  };
}

export function newUser(account: Account, organization: Record<string, any>, organizationName: string, groupName?: string) {
  const randomName = Setting.getRandomName();
  const owner =
    Setting.isDefaultOrganizationSelected(account) || groupName ? organizationName : Setting.getRequestOrganization(account);
  return {
    owner,
    name: `user_${randomName}`,
    createdTime: now(),
    type: "normal-user",
    password: "123",
    passwordSalt: "",
    displayName: `New User - ${randomName}`,
    avatar: organization?.defaultAvatar ?? "",
    email: `${randomName}@example.com`,
    address: [],
    addresses: [],
    groups: groupName ? [`${owner}/${groupName}`] : [],
    roles: [],
    permissions: [],
    managedAccounts: [],
    mfaAccounts: [],
    affiliation: "Example Inc.",
    tag: "staff",
    region: "",
    realName: "",
    isVerified: false,
    isAdmin: owner === "built-in",
    isForbidden: false,
    score: organization?.initScore,
    isDeleted: false,
    properties: {},
    signupApplication: organization?.defaultApplication,
    registerType: "Add User",
    registerSource: `${account.owner}/${account.name}`,
  };
}
