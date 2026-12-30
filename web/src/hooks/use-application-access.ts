import * as React from "react";
import * as PermissionBackend from "@/backend/PermissionBackend";

/**
 * Who may sign in to an application, read from and written to its permissions.
 *
 * - `everybody`: no permission limits the sign-in
 * - `listed`: one Allow permission, for this application only, names the people and groups
 * - `custom`: several permissions, a Deny, or one that covers more; only the Permissions page can edit these
 */
export interface ApplicationAccess {
  mode: "everybody" | "listed" | "custom";
  users: string[];
  groups: string[];
  /** the permissions that decide now */
  active: any[];
}

const EMPTY: ApplicationAccess = {mode: "everybody", users: [], groups: [], active: []};

function getAccessPermissionName(applicationName: string) {
  return `access-${applicationName}`;
}

/** the same conditions as CheckLoginPermission() of the server */
function decidesSignin(permission: any, applicationName: string) {
  return permission.isEnabled && permission.state === "Approved" && permission.resourceType === "Application" &&
    (permission.resources ?? []).some((resource: string) => resource === "*" || resource === applicationName);
}

function isPlainList(permission: any) {
  return permission.effect === "Allow" && permission.resources.length === 1 && permission.resources[0] !== "*" &&
    !permission.model && !permission.adapter && !permission.expireTime &&
    !permission.roles?.length && !permission.domains?.length &&
    (permission.actions ?? []).includes("Read");
}

export function useApplicationAccess(organization: string, applicationName: string) {
  const [access, setAccess] = React.useState<ApplicationAccess | null>(null);
  const [permission, setPermission] = React.useState<any>(null);
  const [changed, setChanged] = React.useState(false);
  const [version, setVersion] = React.useState(0);

  React.useEffect(() => {
    let cancelled = false;
    setAccess(null);
    setPermission(null);
    setChanged(false);
    if (!organization) {
      return;
    }
    PermissionBackend.getPermissions(organization).then((res: any) => {
      if (cancelled || res.status !== "ok") {
        return;
      }
      const permissions: any[] = res.data ?? [];
      const active = permissions.filter((item) => decidesSignin(item, applicationName));
      if (active.length > 1 || active.some((item) => !isPlainList(item))) {
        setAccess({...EMPTY, mode: "custom", active});
        return;
      }
      // a list that was switched off is kept, so switching it on again brings its people back
      const own = active[0] ?? permissions.find((item) => item.name === getAccessPermissionName(applicationName)) ?? null;
      setPermission(own);
      setAccess({
        mode: active.length === 1 ? "listed" : "everybody",
        users: own?.users ?? [],
        groups: own?.groups ?? [],
        active,
      });
    }).catch(() => undefined);
    return () => {
      cancelled = true;
    };
  }, [organization, applicationName, version]);

  const update = (updates: Partial<ApplicationAccess>) => {
    setChanged(true);
    setAccess((previous) => (previous === null ? previous : {...previous, ...updates}));
  };

  /** Writes the list for the application as it was just saved. Returns the server's answer, or null without a change. */
  const save = async(application: any, account: any) => {
    if (!changed || access === null || access.mode === "custom") {
      return null;
    }
    const listed = access.mode === "listed";
    if (!permission && !listed) {
      return null;
    }
    const record = {
      owner: organization,
      name: getAccessPermissionName(application.name),
      createdTime: new Date().toISOString(),
      displayName: `Access to ${application.displayName || application.name}`,
      roles: [],
      domains: [],
      submitter: account.name,
      approver: account.name,
      approveTime: new Date().toISOString(),
      ...permission,
      resourceType: "Application",
      resources: [application.name],
      actions: permission?.actions ?? ["Read"],
      effect: "Allow",
      state: "Approved",
      users: access.users,
      groups: access.groups,
      isEnabled: listed,
    };
    const res = permission
      ? await PermissionBackend.updatePermission(permission.owner, permission.name, record)
      : await PermissionBackend.addPermission(record);
    if (res.status === "ok") {
      setVersion((previous) => previous + 1);
    }
    return res;
  };

  return {access, update, save};
}
