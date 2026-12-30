import i18next from "i18next";
import {
  Activity,
  AppWindow,
  LayoutDashboard,
  LayoutGrid,
  Settings,
  ShieldCheck,
  Users,
  Wrench,
  type LucideIcon,
} from "lucide-react";
import * as Conf from "@/Conf";
import * as Setting from "@/lib/setting";
import type {Account} from "@/hooks/use-account";

export interface NavItem {
  key: string;
  label: string;
  icon?: LucideIcon;
  /** rendered as an external link instead of a router link */
  href?: string;
}

export interface NavGroup {
  key: string;
  label: string;
  icon: LucideIcon;
  /** where the group header itself navigates to */
  to: string;
  items: NavItem[];
  /** the items stand at the top level, without a header */
  headless?: boolean;
  /** shut until the reader opens it */
  closed?: boolean;
}

/**
 * Every entry of the console menu, grouped by task. The item keys are routes and
 * the stored `navItems` values, so they must not change; the group keys are free.
 */
export function getAllNavGroups(): NavGroup[] {
  return [
    {
      key: "/home",
      label: i18next.t("general:Home"),
      icon: LayoutDashboard,
      to: "/",
      headless: true,
      items: [
        {key: "/", label: i18next.t("general:Dashboard"), icon: LayoutDashboard},
        {key: "/apps", label: i18next.t("general:My apps"), icon: LayoutGrid},
      ],
    },
    {
      key: "/people",
      label: i18next.t("general:People"),
      icon: Users,
      to: "/users",
      items: [
        {key: "/users", label: i18next.t("general:Users")},
        {key: "/groups", label: i18next.t("general:Groups")},
        {key: "/invitations", label: i18next.t("general:Invitations")},
        {key: "/organizations", label: i18next.t("general:Organizations")},
      ],
    },
    {
      key: "/connect",
      label: i18next.t("general:Apps"),
      icon: AppWindow,
      to: "/applications",
      items: [
        {key: "/applications", label: i18next.t("general:Applications")},
        {key: "/providers", label: i18next.t("application:Providers")},
      ],
    },
    {
      key: "/access",
      label: i18next.t("general:Access"),
      icon: ShieldCheck,
      to: "/permissions",
      items: [
        {key: "/permissions", label: i18next.t("general:Permissions")},
        {key: "/roles", label: i18next.t("general:Roles")},
      ],
    },
    {
      key: "/activity",
      label: i18next.t("general:Activity"),
      icon: Activity,
      to: "/records",
      items: [
        {key: "/records", label: i18next.t("general:Records")},
        {key: "/sessions", label: i18next.t("general:Sessions")},
        {key: "/tokens", label: i18next.t("general:Tokens")},
        {key: "/verifications", label: i18next.t("general:Verifications")},
      ],
    },
    {
      key: "/configure",
      label: i18next.t("general:Settings"),
      icon: Settings,
      to: "/certs",
      items: [
        {key: "/settings", label: i18next.t("general:General")},
        {key: "/certs", label: i18next.t("general:Certs")},
        {key: "/keys", label: i18next.t("general:Keys")},
        {key: "/resources", label: i18next.t("general:Resources")},
        {key: "/sysinfo", label: i18next.t("general:System Info")},
      ],
    },
    {
      key: "/advanced",
      label: i18next.t("general:Advanced"),
      icon: Wrench,
      to: "/models",
      closed: true,
      items: [
        {key: "/models", label: i18next.t("general:Models")},
        {key: "/adapters", label: i18next.t("general:Adapters")},
        {key: "/enforcers", label: i18next.t("general:Enforcers")},
      ],
    },
  ];
}

/** The menu of this account: what its role allows and its organization shows. */
export function getNavGroups(account: Account | null | undefined): NavGroup[] {
  if (!account) {
    return [];
  }

  const hidden = new Set<string>();
  if (!Setting.isAdminUser(account)) {
    ["/settings", "/sysinfo"].forEach((key) => hidden.add(key));
  }
  if (!Setting.isLocalAdminUser(account)) {
    ["/models", "/adapters", "/enforcers"].forEach((key) => hidden.add(key));
  }

  const groups = getAllNavGroups()
    .map((group) => ({...group, items: group.items.filter((item) => !hidden.has(item.key))}))
    .filter((group) => group.items.length > 0);
  return applyNavItems(groups, account);
}

/**
 * The organization can hide navbar entries: `navItems` for admins,
 * `userNavItems` for everyone else, who see only My apps until it is set.
 * Not an array, or containing "all", means "show everything".
 */
function getNavItemFilter(account: Account): string[] | null {
  const organization = account.organization;
  const navItems = Setting.isLocalAdminUser(account) ? organization?.navItems : organization?.userNavItems ?? ["/apps"];
  if (!Array.isArray(navItems) || navItems.includes("all")) {
    return null;
  }
  return navItems;
}

function applyNavItems(groups: NavGroup[], account: Account): NavGroup[] {
  const navItems = getNavItemFilter(account);
  if (navItems === null) {
    return groups;
  }

  return groups
    .map((group) => ({...group, items: group.items.filter((item) => navItems.includes(item.key))}))
    .filter((group) => group.items.length > 0)
    .map((group) => {
      // the group header links somewhere that may have just been filtered out;
      // re-point it at a remaining entry, skipping the external-link ones
      if (group.items.some((item) => item.key === group.to && !item.href)) {
        return group;
      }
      const target = group.items.find((item) => !item.href);
      return target ? {...group, to: target.key} : group;
    });
}

/**
 * With only a handful of entries left after filtering, the antd frontend drops
 * the group headers and shows one flat list. Mirrored here so a trimmed-down
 * organization gets the same shape of menu.
 */
export function shouldFlattenNav(groups: NavGroup[], account: Account | null | undefined): boolean {
  if (!account || getNavItemFilter(account) === null) {
    return false;
  }
  return groups.reduce((count, group) => count + group.items.length, 0) <= Conf.MaxItemsForFlatMenu;
}

/**
 * The header widgets an organization can hide through `widgetItems`; same
 * "absent or contains all" rule as the navbar entries.
 */
export function isWidgetVisible(account: Account | null | undefined, key: string): boolean {
  const widgetItems = account?.organization?.widgetItems;
  if (!Array.isArray(widgetItems) || widgetItems.includes("all")) {
    return true;
  }
  return widgetItems.includes(key);
}
