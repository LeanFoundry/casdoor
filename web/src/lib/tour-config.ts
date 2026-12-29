import * as Setting from "@/lib/setting";

export interface TourStep {
  title: string;
  description: string;
  /** id of the element to highlight; the first step highlights the page's table */
  id?: string;
  coverUrl?: string;
  nextButtonText?: string;
}

/**
 * The product tour, ported from web/src/TourConfig.js. The step texts, the page
 * order and the "isTourVisible" localStorage key are unchanged, so the tour
 * picks up where it left off across the two frontends.
 */
export const TourObj: Record<string, TourStep[]> = {
  home: [
    {
      title: "Welcome",
      description: "This tour walks you through the pages of the console.",
    },
    {
      title: "Statistic cards",
      description: "These cards count users, new users, organizations, tokens, applications and providers.",
      id: "statistic",
    },
  ],
  sysinfo: [
    {
      title: "CPU Usage",
      description: "You can see the CPU usage in real time.",
      id: "cpu-card",
    },
    {
      title: "Memory Usage",
      description: "You can see the Memory usage in real time.",
      id: "memory-card",
    },
    {
      title: "API Latency",
      description: "You can see the usage statistics of each API latency in real time.",
      id: "latency-card",
    },
    {
      title: "API Throughput",
      description: "You can see the usage statistics of each API throughput in real time.",
      id: "throughput-card",
    },
    {
      title: "About",
      description: "You can see the version of the server in this card.",
      id: "about-card",
    },
  ],
  sessions: [
    {
      title: "Session List",
      description: "You can get Session ID in this list.",
    },
  ],
  tokens: [
    {
      title: "Token List",
      description: "Tokens are users' OAuth tokens. You can get access tokens in this list.",
    },
  ],
  enforcers: [
    {
      title: "Enforcer List",
      description: "In addition to the API interface for requesting enforcement of permission control, there are other interfaces that help external applications obtain permission policy information, which are also listed here.",
    },
  ],
  adapters: [
    {
      title: "Adapter List",
      description: "You can use the UI to connect the adapter and manage the policy rules. In Casbin, the policy storage is implemented as an adapter (aka middleware for Casbin). A Casbin user can use an adapter to load policy rules from a storage, or save policy rules to it.",
    },
  ],
  models: [
    {
      title: "Model List",
      description: "Model defines your permission policy structure, and how requests should match these permission policies and their effects. Then you can user model in Permission.",
    },
  ],
  permissions: [
    {
      title: "Permission List",
      description: "All users associated with a single organization are shared between the organization's applications and therefore have access to the applications. Sometimes you may want to restrict users' access to certain applications, or certain resources in a certain application. In this case, you can use Permission implemented by Casbin.",
    },
    {
      title: "Permission Add",
      description: "In the web UI, you can add a Model for your organization in the Model configuration item, and a Policy for your organization in the Permission configuration item. ",
      id: "add-button",
    },
    {
      title: "Permission Upload",
      description: "With Casbin Online Editor, you can get Model and Policy files suitable for your usage scenarios. You can easily import the Model file through the web UI for use by the built-in Casbin. ",
      id: "upload-button",
    },
  ],
  roles: [
    {
      title: "Role List",
      description: "Each user may have multiple roles. You can see the user's roles on the user's profile.",
    },
  ],
  resources: [
    {
      title: "Resource List",
      description: "You can upload resources here. Before upload resources, you need to configure a storage provider. Please see Storage Provider.",
    },
    {
      title: "Upload Resource",
      description: "Users can upload resources such as files and images to the previously configured storage provider (Local File System).",
      id: "upload-button",
    },
  ],
  providers: [
    {
      title: "Provider List",
      description: "There are 6 kinds of providers: OAuth (Google, Azure AD, OIDC, custom OAuth 2), SAML, Email (SMTP), Storage (Local File System), Captcha (default, Cloudflare Turnstile, ALTCHA) and Audit (Syslog).",
    },
    {
      title: "Provider Add",
      description: "You must add the provider to application, then you can use the provider in your application",
      id: "add-button",
    },
  ],
  organizations: [
    {
      title: "Organization List",
      description: "Organization is the basic unit, which manages users and applications. If a user signed in to an organization, then he can access all applications belonging to the organization without signing in again.",
    },
  ],
  groups: [
    {
      title: "Group List",
      description: "In the groups list pages, you can see all the groups in organizations.",
    },
  ],
  users: [
    {
      title: "User List",
      description: "You can manage the users of your organizations here.",
    },
  ],
  applications: [
    {
      title: "Application List",
      description: "If you want to provide login service for your web apps, you can add them as applications. Users can access all applications in their organizations without login twice.",
    },
  ],
};

export const TourUrlList = ["home", "organizations", "groups", "users", "applications", "providers", "resources", "roles", "permissions", "models", "adapters", "enforcers", "tokens", "sessions", "sysinfo"];

export function getNextUrl(pathName = Setting.getRoutePath()) {
  return TourUrlList[TourUrlList.indexOf(pathName.replace("/", "")) + 1] || "";
}

let orgIsTourVisible = true;

export function setOrgIsTourVisible(visible: boolean) {
  orgIsTourVisible = visible;
  if (orgIsTourVisible === false) {
    setIsTourVisible(false);
  }
}

export function setIsTourVisible(visible: boolean) {
  localStorage.setItem("isTourVisible", String(visible));
  window.dispatchEvent(new Event("storageTourChanged"));
}

export function setTourLogo(tourLogoSrc: string) {
  const logo = Setting.getThemedLogo(tourLogoSrc, null, ["light"]);
  if (logo !== "") {
    TourObj["home"][0]["coverUrl"] = logo;
  }
}

export function getTourVisible() {
  return localStorage.getItem("isTourVisible") !== "false";
}

export function getNextButtonChild(nextPathName: string) {
  return nextPathName !== ""
    ? `Go to "${nextPathName.charAt(0).toUpperCase()}${nextPathName.slice(1)} List"`
    : "Finish";
}

/** The steps for the page currently open, empty when the page has no tour. */
export function getSteps(pathName = Setting.getRoutePath()): TourStep[] {
  return TourObj[pathName.replace("/", "")] ?? [];
}

/** Whether the page currently open has a tour at all. */
export function canTour(pathName = Setting.getRoutePath()) {
  const path = pathName.replace("/", "");
  return path === "" || TourUrlList.indexOf(path) !== -1;
}
