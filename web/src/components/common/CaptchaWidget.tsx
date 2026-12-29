import * as React from "react";
import * as Setting from "@/lib/setting";

interface CaptchaWidgetProps {
  captchaType: string;
  siteKey?: string;
  /** ALTCHA: where the widget fetches its proof-of-work challenge */
  challengeUrl?: string;
  onChange: (token: string) => void;
}

function loadScript(src: string) {
  const tag = document.createElement("script");
  tag.async = false;
  tag.src = src;
  document.getElementsByTagName("body")[0].appendChild(tag);
}

/**
 * Mounts the third-party captcha widget the application is configured with.
 * Ported from web/src/common/CaptchaWidget.js — the vendor scripts, the element
 * id ("captcha") and the token formats are unchanged, so the backend keeps
 * validating exactly what it validated before.
 */
export function CaptchaWidget({
  captchaType,
  siteKey,
  challengeUrl,
  onChange,
}: CaptchaWidgetProps) {
  const onChangeRef = React.useRef(onChange);
  onChangeRef.current = onChange;

  React.useEffect(() => {
    const emit = (token: string) => onChangeRef.current(token);
    let timer: number | undefined;
    let unmounted = false;
    let destroyCaptcha: (() => void) | undefined;

    switch (captchaType) {
    case "Cloudflare Turnstile": {
      timer = window.setInterval(() => {
        if (!(window as any).turnstile) {
          loadScript("https://challenges.cloudflare.com/turnstile/v0/api.js");
        }
        if ((window as any).turnstile?.render) {
          (window as any).turnstile.render("#captcha", {sitekey: siteKey, callback: emit});
          window.clearInterval(timer);
        }
      }, 300);
      break;
    }
    case "ALTCHA": {
      // bundled rather than loaded from a CDN, so no third party sees the visitor
      import("altcha/i18n").then(() => {
        const container = document.getElementById("captcha");
        if (unmounted || !container || !challengeUrl) {
          return;
        }
        const widget = document.createElement("altcha-widget");
        widget.setAttribute("challenge", challengeUrl.startsWith("/") ? `${Setting.ServerUrl}${challengeUrl}` : challengeUrl);
        widget.setAttribute("auto", "onload");
        widget.addEventListener("statechange", (event: any) => {
          if (event.detail?.state === "verified") {
            emit(event.detail.payload);
          } else if (event.detail?.state === "expired") {
            emit("");
          }
        });
        container.replaceChildren(widget);
        destroyCaptcha = () => widget.remove();
      });
      break;
    }
    default:
      break;
    }

    return () => {
      unmounted = true;
      if (timer !== undefined) {
        window.clearInterval(timer);
      }
      destroyCaptcha?.();
    };
  }, [captchaType, siteKey, challengeUrl]);

  return <div id="captcha" />;
}
