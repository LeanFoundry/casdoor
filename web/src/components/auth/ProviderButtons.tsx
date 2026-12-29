import * as React from "react";
import i18next from "i18next";
import {useLocation} from "react-router-dom";
import {Button} from "@/components/ui/button";
import {Tooltip, TooltipContent, TooltipTrigger} from "@/components/ui/tooltip";
import * as AuthBackend from "@/backend/AuthBackend";
import * as Provider from "@/auth/Provider";
import * as Util from "@/auth/Util";
import * as Setting from "@/lib/setting";

interface ProviderButtonsProps {
  application: any;
  /** "signup" | "signin" | "link" */
  method: "signup" | "signin" | "link";
  /**
   * the item rule: "big" for a labelled button per provider, "small" for a logo grid,
   * "grid" for two columns of logo + name tiles
   */
  rule?: string;
  /** with rule "grid", a full-width last cell of the grid */
  children?: React.ReactNode;
  /** return false to swallow the click, e.g. on an unaccepted agreement */
  onBeforeClick?: () => boolean;
}

/** The providers an application offers for that method, in the order it lists them. */
export function getVisibleProviders(application: any, method: "signup" | "signin" | "link") {
  return (application?.providers ?? []).filter((item: any) =>
    method === "signup" ? Setting.isProviderVisibleForSignUp(item) : Setting.isProviderVisibleForSignIn(item),
  );
}

/** SAML sign-in goes through /api/get-saml-login, which answers with a redirect or a POST form. */
function goToSamlUrl(application: any, provider: any) {
  const applicationName = application.isShared ? `${application.name}-org-${application.organization}` : application.name;
  // the whole request is kept for SamlCallback: a relay state is too short for all of it
  const query = atob(Util.getStateFromQueryParams(applicationName, provider.name, "signup", false));
  const params = new URLSearchParams(query);
  const nonce = params.get("authNonce");
  localStorage.setItem(Util.SAML_QUERY_PREFIX + nonce, query);
  const clientId = params.get("client_id") ?? "";
  const state = params.get("state");
  const realRedirectUri = params.get("redirect_uri");
  const redirectUri = `${Setting.getOriginUrl()}/callback/saml`;

  // the sixth field is the nonce SamlCallback checks, so an assertion sent from elsewhere is refused.
  // The server reads the fifth, the fields before it are encoded so an "&" in them cannot move it.
  const fields = [clientId, `${state}`, provider.name, `${realRedirectUri}`].map(encodeURIComponent);
  const relayState = [...fields, redirectUri, nonce].join("&");
  AuthBackend.getSamlLogin(`${provider.owner}/${provider.name}`, btoa(relayState)).then((res: any) => {
    if (res.status !== "ok") {
      Setting.showMessage("error", res.msg);
      return;
    }
    if (res.data2 === "POST") {
      document.write(res.data);
    } else {
      window.location.href = res.data;
    }
  });
}

/**
 * The third-party login buttons of an application. The visibility rules and the
 * authorize URL are the ones the antd frontend used, so the round-trip through
 * /callback keeps working unchanged. SAML takes its own path, as in
 * web/src/auth/ProviderButton.js.
 */
export function ProviderButtons({application, method, rule, onBeforeClick, children}: ProviderButtonsProps) {
  const location = useLocation();

  const items = getVisibleProviders(application, method);

  const goTo = (providerItem: any) => {
    const provider = providerItem.provider;

    if (provider.category === "SAML") {
      goToSamlUrl(application, provider);
      return;
    }

    const url = Provider.getAuthUrl(application, provider, method);
    if (url) {
      Setting.goToLink(url);
    }
  };

  /**
   * `?provider_hint=<name>` skips the picker and goes straight to that provider,
   * through getAuthUrl so the hop carries the sign-in nonce.
   */
  const hint = method === "link" ? null : new URLSearchParams(location.search).get("provider_hint");
  const hintedName = items.find((item: any) => item.provider?.name === hint)?.provider?.name;
  const goToRef = React.useRef(goTo);
  goToRef.current = goTo;

  React.useEffect(() => {
    if (!hintedName) {
      return;
    }
    goToRef.current(items.find((item: any) => item.provider?.name === hintedName));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [hintedName]);

  const onClick = (providerItem: any) => {
    if (onBeforeClick && onBeforeClick() === false) {
      return;
    }
    goTo(providerItem);
  };

  if (items.length === 0) {
    return null;
  }

  if (rule === "grid") {
    return (
      <div className="login-sso-grid grid grid-cols-2 gap-3">
        {items.map((item: any, index: number) => {
          const name = item.provider.displayName || item.provider.type;
          return (
            <Button
              key={item.name}
              type="button"
              variant="outline"
              title={name}
              className={`login-sso-provider h-11 min-w-0 gap-2.5 px-3 ${index === items.length - 1 && items.length % 2 === 1 ? "col-span-2" : ""}`}
              onClick={() => onClick(item)}
            >
              <img src={Setting.getProviderLogoURL(item.provider)} alt="" className="h-5 w-5 shrink-0 object-contain" />
              <span className="truncate">{name}</span>
            </Button>
          );
        })}
        {children ? <div className="col-span-2">{children}</div> : null}
      </div>
    );
  }

  // "big" is a labelled button per provider, "small" a grid of logos; without a
  // rule a short list still gets the buttons and a long one the grid.
  const big = rule === "big" || (rule !== "small" && items.length <= 3);
  if (big) {
    // gaps are the buttons' own margins, so the default "Providers" CSS (.provider-big-img margin-bottom) applies to every gap
    return (
      <div className="flex flex-col">
        {items.map((item: any) => (
          <Button
            key={item.name}
            type="button"
            variant="outline"
            className="provider-big-img mb-2 w-full justify-start gap-3 px-4 font-normal last:mb-0"
            onClick={() => onClick(item)}
          >
            <img
              src={Setting.getProviderLogoURL(item.provider)}
              alt={item.provider.displayName}
              className="h-5 w-5 shrink-0 object-contain"
            />
            <span className="min-w-0 flex-1 truncate text-center">
              {i18next.t("login:Sign in with {type}").replace("{type}", item.provider.displayName || item.provider.type)}
            </span>
            {/* balances the logo, so the label stays centred in the button */}
            <span className="h-5 w-5 shrink-0" aria-hidden />
          </Button>
        ))}
      </div>
    );
  }

  return (
    <div className="flex flex-wrap justify-center gap-2">
      {items.map((item: any) => (
        <Tooltip key={item.name}>
          <TooltipTrigger asChild>
            <button
              type="button"
              onClick={() => onClick(item)}
              className="flex h-11 w-11 items-center justify-center rounded-lg border bg-background transition-colors hover:bg-accent"
            >
              <img
                src={Setting.getProviderLogoURL(item.provider)}
                alt={item.provider.displayName}
                className="provider-img h-6 w-6 object-contain"
              />
            </button>
          </TooltipTrigger>
          <TooltipContent>{item.provider.displayName || item.provider.type}</TooltipContent>
        </Tooltip>
      ))}
    </div>
  );
}
