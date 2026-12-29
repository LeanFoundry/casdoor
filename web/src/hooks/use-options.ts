import * as React from "react";
import i18next from "i18next";
import type {SearchableOption} from "@/components/common/SearchableSelect";
import * as AdapterBackend from "@/backend/AdapterBackend";
import * as ApplicationBackend from "@/backend/ApplicationBackend";
import * as CertBackend from "@/backend/CertBackend";
import * as GroupBackend from "@/backend/GroupBackend";
import * as ModelBackend from "@/backend/ModelBackend";
import * as OrganizationBackend from "@/backend/OrganizationBackend";
import * as ProviderBackend from "@/backend/ProviderBackend";
import * as RoleBackend from "@/backend/RoleBackend";
import * as UserBackend from "@/backend/UserBackend";
import * as Setting from "@/lib/setting";

// The option lists feed comboboxes that filter client-side, so one large page is
// requested instead of paginating like the antd PaginateSelect did.
const PAGE_SIZE = 1000;

function useList<T = any>(loader: () => Promise<any> | null, deps: React.DependencyList): T[] {
  const [items, setItems] = React.useState<T[]>([]);
  const loaderRef = React.useRef(loader);
  loaderRef.current = loader;

  React.useEffect(() => {
    let cancelled = false;
    const promise = loaderRef.current();
    if (!promise) {
      setItems([]);
      return;
    }
    promise
      .then((res: any) => {
        if (!cancelled && res?.status === "ok") {
          setItems(res.data ?? []);
        }
      })
      .catch(() => undefined);
    return () => {
      cancelled = true;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, deps);

  return items;
}

/** value: "owner/name", label: "displayName (owner/name)" — same as Setting.getDisplayNameOption. */
function toIdOptions(items: any[]): SearchableOption[] {
  return items.map((item) => {
    const id = `${item.owner}/${item.name}`;
    return {
      value: id,
      label: item.displayName ? `${item.displayName} (${id})` : id,
      keywords: `${item.name} ${item.displayName ?? ""}`,
    };
  });
}

/** value: "name" — for the fields that store a bare name inside one organization. */
function toNameOptions(items: any[]): SearchableOption[] {
  return items.map((item) => ({
    value: item.name,
    label: item.displayName ? `${item.displayName} (${item.name})` : item.name,
    keywords: `${item.name} ${item.displayName ?? ""}`,
  }));
}

export function useOrganizationOptions(): SearchableOption[] {
  const items = useList(() => OrganizationBackend.getOrganizations("admin", "", 1, PAGE_SIZE), []);
  return React.useMemo(() => toNameOptions(items), [items]);
}

export function useUserOptions(organizationName: string): SearchableOption[] {
  const items = useList(() => (organizationName ? UserBackend.getUsers(organizationName, 1, PAGE_SIZE) : null), [organizationName]);
  return React.useMemo(() => toIdOptions(items), [items]);
}

export function useUserNameOptions(organizationName: string): SearchableOption[] {
  const items = useList(() => (organizationName ? UserBackend.getUsers(organizationName, 1, PAGE_SIZE) : null), [organizationName]);
  return React.useMemo(() => toNameOptions(items), [items]);
}

/**
 * The groups themselves, not just their options: the user page has to
 * look at each group's `type`, because only one Physical group may be picked.
 */
export function useGroupList(organizationName: string): any[] {
  return useList(
    () => (organizationName ? GroupBackend.getGroups(organizationName, false, 1, PAGE_SIZE) : null),
    [organizationName],
  );
}

export function useGroupOptions(organizationName: string): SearchableOption[] {
  const items = useGroupList(organizationName);
  return React.useMemo(() => toIdOptions(items), [items]);
}

/**
 * Keeps at most one Physical group in a selection, the rule the antd user
 * page enforces. Returns null when the selection is fine as it is.
 */
export function dropExtraPhysicalGroups(values: string[], groups: any[]): string[] | null {
  const isPhysical = (value: string) =>
    groups.find((group: any) => `${group.owner}/${group.name}` === value)?.type === "Physical";
  const physical = values.filter(isPhysical);
  if (physical.length <= 1) {
    return null;
  }
  return values.filter((value) => !isPhysical(value) || value === physical[0]);
}

export function useRoleOptions(organizationName: string, exclude?: string): SearchableOption[] {
  const items = useList(() => (organizationName ? RoleBackend.getRoles(organizationName, 1, PAGE_SIZE) : null), [organizationName]);
  return React.useMemo(() => toIdOptions(items).filter((option) => option.value !== exclude), [items, exclude]);
}

export function useModelOptions(organizationName: string): SearchableOption[] {
  const items = useList(() => (organizationName ? ModelBackend.getModels(organizationName, 1, PAGE_SIZE) : null), [organizationName]);
  return React.useMemo(() => toNameOptions(items), [items]);
}

export function useAdapterOptions(organizationName: string): SearchableOption[] {
  const items = useList(
    () => (organizationName ? AdapterBackend.getAdapters(organizationName, 1, PAGE_SIZE) : null),
    [organizationName],
  );
  return React.useMemo(() => toNameOptions(items), [items]);
}

export function useApplicationOptions(organizationName: string): SearchableOption[] {
  const items = useList(
    () => (organizationName ? ApplicationBackend.getApplicationsByOrganization("admin", organizationName, 1, PAGE_SIZE) : null),
    [organizationName],
  );
  return React.useMemo(() => toNameOptions(items), [items]);
}

export function useProviderOptions(organizationName: string, category?: string): SearchableOption[] {
  const items = useList(
    () => (organizationName ? ProviderBackend.getProviders(organizationName, 1, PAGE_SIZE) : null),
    [organizationName],
  );
  return React.useMemo(
    () => toNameOptions(category ? items.filter((item: any) => item.category === category) : items),
    [items, category],
  );
}

/**
 * The provider objects themselves, not just their names — the application's
 * provider table decides which columns apply from each one's category and type.
 * null until the list of this organization has arrived, so that a caller does not
 * take a slow or failed request for an organization without providers.
 */
export function useProviderList(organizationName: string): any[] | null {
  const [result, setResult] = React.useState<{organizationName: string; items: any[]} | null>(null);

  React.useEffect(() => {
    let cancelled = false;
    if (!organizationName) {
      return;
    }
    ProviderBackend.getProviders(organizationName)
      .then((res: any) => {
        if (cancelled) {
          return;
        }
        if (res.status === "ok") {
          setResult({organizationName, items: res.data ?? []});
        } else {
          Setting.showMessage("error", res.msg);
        }
      })
      .catch((error: any) => {
        if (!cancelled) {
          Setting.showMessage("error", `${i18next.t("general:Failed to connect to server")}: ${error}`);
        }
      });
    return () => {
      cancelled = true;
    };
  }, [organizationName]);

  return result?.organizationName === organizationName ? result.items : null;
}

export function useCertOptions(organizationName: string, scope?: string): SearchableOption[] {
  const items = useList(() => (organizationName ? CertBackend.getCerts(organizationName, 1, PAGE_SIZE) : null), [organizationName]);
  return React.useMemo(
    () => toNameOptions(scope ? items.filter((item: any) => item.scope === scope) : items),
    [items, scope],
  );
}
