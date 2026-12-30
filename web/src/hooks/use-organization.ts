import * as React from "react";
import * as OrganizationBackend from "@/backend/OrganizationBackend";
import * as Setting from "@/lib/setting";
import {useAccount} from "@/hooks/use-account";

function resolveFilter(account) {
  return Setting.isDefaultOrganizationSelected(account) ? "" : Setting.getRequestOrganization(account);
}

/**
 * Admins switch the console's organization from the header; the antd frontend
 * broadcast the change through a "storageOrganizationChanged" window event and
 * these hooks keep that contract.
 */
function useOrganization(resolve: (account: any) => string, overrideName?: string): string {
  const {account} = useAccount();
  const compute = React.useCallback(
    () => overrideName ?? (account ? resolve(account) : ""),
    [account, overrideName, resolve],
  );
  const [organizationName, setOrganizationName] = React.useState(compute);

  React.useEffect(() => {
    setOrganizationName(compute());
    const handler = () => setOrganizationName(compute());
    window.addEventListener("storageOrganizationChanged", handler);
    return () => window.removeEventListener("storageOrganizationChanged", handler);
  }, [compute]);

  return organizationName;
}

/** The organization the console is scoped to. "All" means the account's own organization. */
export function useRequestOrganization(overrideName?: string): string {
  return useOrganization(Setting.getRequestOrganization, overrideName);
}

/**
 * The organization a list request should be filtered by. "All" means no filter at
 * all, so this yields an empty string instead of the admin's own organization,
 * which would hide every other organization's rows.
 */
export function useOrganizationFilter(overrideName?: string): string {
  return useOrganization(resolveFilter, overrideName);
}

/** The organization picked in the header, or the account's own one for "All" or when it can't be loaded. */
export function useSelectedOrganization(): any {
  const {account} = useAccount();
  const name = useOrganizationFilter();
  const [selected, setSelected] = React.useState<any>(null);
  const isOwn = !name || name === account?.organization?.name;

  React.useEffect(() => {
    if (isOwn) {
      setSelected(null);
      return;
    }
    let latest = 0;
    const load = () => {
      const request = ++latest;
      OrganizationBackend.getOrganization("admin", name)
        .then((res: any) => (res.status === "ok" ? res.data : null))
        .catch(() => null)
        .then((organization) => {
          if (request === latest) {
            setSelected(organization);
          }
        });
    };
    load();
    window.addEventListener("storageOrganizationsChanged", load);
    return () => {
      latest = -1;
      window.removeEventListener("storageOrganizationsChanged", load);
    };
  }, [isOwn, name]);

  return (isOwn ? null : selected) ?? account?.organization;
}
