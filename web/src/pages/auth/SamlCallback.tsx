import * as React from "react";
import i18next from "i18next";
import {useLocation, useNavigate} from "react-router-dom";
import {Alert, AlertDescription} from "@/components/ui/alert";
import {Loading} from "@/components/common/Loading";
import {AuthLayout} from "@/components/auth/AuthLayout";
import {RedirectForm} from "@/components/auth/RedirectForm";
import {MfaVerify, NextMfa} from "@/components/auth/MfaVerify";
import * as ApplicationBackend from "@/backend/ApplicationBackend";
import * as AuthBackend from "@/backend/AuthBackend";
import * as Util from "@/auth/Util";
import * as Setting from "@/lib/setting";
import {useAccount} from "@/hooks/use-account";

/**
 * Landing page of a sign-in through an external SAML identity provider.
 *
 * Unlike `/callback`, the IdP does not hand back an authorization code: it posts a
 * `samlResponse` plus the base64 `relayState` that Casdoor put into the AuthnRequest.
 * The relay state ends in a nonce, under which the request the sign-in started with is
 * kept: `/api/login` needs it to turn the assertion into a session or an answer to the client.
 */
/** A login the backend answered with "NextMfa", waiting on the second factor. */
interface PendingMfa {
  props: any;
  values: Record<string, any>;
  authParams: any;
  onSuccess: (res: any) => void;
}

export default function SamlCallback() {
  const location = useLocation();
  const navigate = useNavigate();
  // a login that needed a second factor started this page signed out: reload the
  // account before leaving it, or the console still sees nobody and shows the sign-in page
  const {reload} = useAccount();
  const [msg, setMsg] = React.useState<string | null>(null);
  // The assertion is single-use, so the second factor is collected here rather
  // than by sending the user back to /login with the pending login dropped.
  const [mfa, setMfa] = React.useState<PendingMfa | null>(null);
  const [application, setApplication] = React.useState<any>(null);
  const [saml, setSaml] = React.useState<{response: string; redirectUrl: string; relayState: string} | null>(null);
  // the device flow ends on this page
  const [deviceApproved, setDeviceApproved] = React.useState(false);
  const startedRef = React.useRef(false);

  React.useEffect(() => {
    if (startedRef.current) {
      return;
    }
    startedRef.current = true;

    const params = new URLSearchParams(location.search);
    const relayState = params.get("relayState") ?? "";
    const samlResponse = params.get("samlResponse") ?? "";

    let nonce: string;
    try {
      // the nonce is the last field (ProviderButtons): only the browser that started the sign-in holds it
      nonce = atob(relayState).split("&").pop() ?? "";
    } catch (error) {
      setMsg(i18next.t("general:Error"));
      return;
    }

    const query = localStorage.getItem(Util.SAML_QUERY_PREFIX + nonce);
    localStorage.removeItem(Util.SAML_QUERY_PREFIX + nonce);
    if (!Util.consumeAuthNonce(nonce) || query === null) {
      setMsg(i18next.t("general:Unauthorized"));
      return;
    }

    const innerParams = new URLSearchParams(query);
    const oAuthParams = Util.getOAuthGetParameters(innerParams);
    const responseType = Util.getCallbackResponseType(innerParams);
    const applicationName = innerParams.get("application") ?? "";

    const body: Record<string, any> = {
      type: responseType,
      clientId: innerParams.get("client_id") ?? "",
      provider: innerParams.get("provider"),
      state: oAuthParams?.state ?? "",
      application: applicationName,
      redirectUri: `${Setting.getOriginUrl()}/callback`,
      method: "signup",
      relayState: relayState,
      samlResponse: encodeURIComponent(samlResponse),
      samlRequest: Util.getParameterIgnoreCase(innerParams, "SAMLRequest"),
      userCode: innerParams.get("userCode") || "",
    };

    const handleLogin = (res: any) => {
      // the user still has to consent, the consent page issues the real code
      if (res.data?.required === true) {
        Setting.goToLink(`/consent/${applicationName}?${innerParams}`);
        return;
      }

      if (responseType === "device") {
        setDeviceApproved(true);
      } else if (responseType === "login") {
        Setting.showMessage("success", i18next.t("application:Logged in successfully"));
        reload().then(() => navigate(Setting.getFromLink()));
      } else if (responseType === "code") {
        Util.sendOAuthResponse(oAuthParams, {code: res.data});
      } else if (responseType === "saml") {
        if (res.data2?.method === "POST") {
          setSaml({response: res.data, redirectUrl: res.data2.redirectUrl, relayState: oAuthParams.relayState});
        } else {
          const redirectUrl = res.data2.redirectUrl;
          Setting.goToLink(
            `${redirectUrl}${redirectUrl.includes("?") ? "&" : "?"}SAMLResponse=${encodeURIComponent(res.data)}&RelayState=${
              encodeURIComponent(oAuthParams.relayState)
            }`,
          );
        }
      } else {
        Util.sendOAuthResponse(oAuthParams, Util.getTokenResponsePayload(responseType, res));
      }
    };

    // Same second-factor / password-update handling the OAuth callback does.
    const checkMfa = (res: any, onDone: (res: any) => void) => {
      if (res.data === Setting.RequiredUpdatePassword) {
        Setting.goToUpdatePassword(applicationName || undefined);
      } else if (res.data === "RequiredMfa") {
        localStorage.setItem("mfaRedirectUrl", Util.getSigninRequestUrl(innerParams));
        Setting.goToLink(Setting.getOriginUrl());
      } else if (res.data === NextMfa) {
        // the panel needs the application for its branding and the captcha rule
        // behind "Get Code"
        if (applicationName) {
          ApplicationBackend.getApplication("admin", applicationName).then((appRes: any) => {
            setApplication(appRes.status === "ok" ? appRes.data : null);
          });
        }
        setMfa({
          props: res.data2,
          values: {...body, providerBack: body.provider, provider: ""},
          authParams: oAuthParams,
          onSuccess: (mfaRes: any) => checkMfa(mfaRes, onDone),
        });
      } else {
        onDone(res);
      }
    };

    AuthBackend.login(body, oAuthParams)
      .then((res: any) => {
        if (res.status === "ok") {
          checkMfa(res, handleLogin);
        } else {
          setMsg(res.msg);
        }
      })
      .catch((error) => setMsg(`${i18next.t("general:Failed to connect to server")}: ${error}`));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  if (deviceApproved) {
    return (
      <AuthLayout application={application}>
        <Alert>
          <AlertDescription>{i18next.t("application:Logged in successfully")}</AlertDescription>
        </Alert>
      </AuthLayout>
    );
  }

  if (saml !== null) {
    return <RedirectForm samlResponse={saml.response} redirectUrl={saml.redirectUrl} relayState={saml.relayState} />;
  }

  if (mfa !== null) {
    return (
      <AuthLayout application={application}>
        <MfaVerify
          formValues={mfa.values}
          authParams={mfa.authParams}
          mfaProps={mfa.props}
          application={application}
          onSuccess={(res) => mfa.onSuccess(res)}
        />
      </AuthLayout>
    );
  }

  if (msg !== null) {
    return (
      <AuthLayout>
        <Alert variant="destructive">
          <AlertDescription>{msg}</AlertDescription>
        </Alert>
      </AuthLayout>
    );
  }

  return <Loading className="min-h-screen" />;
}
