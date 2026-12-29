import * as React from "react";
import i18next from "i18next";
import * as AuthBackend from "@/backend/AuthBackend";
import * as Setting from "@/lib/setting";
import * as TourConfig from "@/lib/tour-config";

export interface Account {
  owner: string;
  name: string;
  organization?: Record<string, any>;
  [key: string]: any;
}

interface AccountContextValue {
  /** undefined = still loading, null = not signed in */
  account: Account | null | undefined;
  accessToken: string | null;
  loading: boolean;
  setAccount: (account: Account | null) => void;
  reload: () => Promise<void>;
}

const AccountContext = React.createContext<AccountContextValue>({
  account: undefined,
  accessToken: null,
  loading: true,
  setAccount: () => undefined,
  reload: async() => undefined,
});

export function AccountProvider({children}: {children: React.ReactNode}) {
  const [account, setAccountState] = React.useState<Account | null | undefined>(undefined);
  const [accessToken, setAccessToken] = React.useState<string | null>(null);
  const [loading, setLoading] = React.useState(true);

  const fetchAccount = React.useCallback(async() => {
    setLoading(true);
    try {
      const res = await AuthBackend.getAccount();
      if (res.status === "ok") {
        const next = res.data;
        next.organization = res.data2;
        setAccountState(next);
        setAccessToken(res.data.accessToken ?? null);
        // the organization decides whether the product tour runs at all
        TourConfig.setTourLogo(next.organization?.logo ?? "");
        TourConfig.setOrgIsTourVisible(next.organization?.enableTour);
      } else {
        setAccountState(null);
        if (res.data !== "Please login first" && res.msg) {
          Setting.showMessage("error", `${i18next.t("application:Failed to sign in")}: ${res.msg}`);
        }
      }
    } catch (e: any) {
      setAccountState(null);
      Setting.showMessage("error", e?.message ?? String(e));
    } finally {
      setLoading(false);
    }
  }, []);

  React.useEffect(() => {
    fetchAccount();
  }, [fetchAccount]);

  const value = React.useMemo<AccountContextValue>(
    () => ({
      account,
      accessToken,
      loading,
      setAccount: (next) => setAccountState(next),
      reload: fetchAccount,
    }),
    [account, accessToken, loading, fetchAccount],
  );

  return <AccountContext.Provider value={value}>{children}</AccountContext.Provider>;
}

export function useAccount() {
  return React.useContext(AccountContext);
}
