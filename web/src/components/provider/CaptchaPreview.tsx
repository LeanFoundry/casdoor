import * as React from "react";
import i18next from "i18next";
import {Button} from "@/components/ui/button";
import {CaptchaModal} from "@/components/common/CaptchaModal";
import * as UserBackend from "@/backend/UserBackend";

interface CaptchaPreviewProps {
  owner: string;
  name: string;
  provider: any;
  captchaType: string;
  clientId?: string;
  clientSecret?: string;
}

/**
 * "Preview" button of a Captcha provider — opens the real captcha challenge and
 * verifies the token against /api/verify-captcha. Ported from
 * web/src/common/CaptchaPreview.js.
 */
export function CaptchaPreview({
  owner,
  name,
  provider,
  captchaType,
  clientId,
  clientSecret,
}: CaptchaPreviewProps) {
  const [visible, setVisible] = React.useState(false);

  const clickPreview = () => {
    setVisible(true);
  };

  const isButtonDisabled = () => {
    if (captchaType === "ALTCHA") {
      return provider.endpoint ? !clientId : !clientSecret;
    }
    return captchaType !== "Default" && (!clientId || !clientSecret);
  };

  const onOk = (type: string, captchaToken: string, secret: string) => {
    UserBackend.verifyCaptcha(owner, name, type, captchaToken, secret).then(() => {
      setVisible(false);
    });
  };

  return (
    <React.Fragment>
      <Button onClick={clickPreview} disabled={isButtonDisabled()}>
        {i18next.t("general:Preview")}
      </Button>
      <CaptchaModal
        owner={owner}
        name={name}
        visible={visible}
        isCurrentProvider={true}
        onOk={onOk}
        onCancel={() => setVisible(false)}
      />
    </React.Fragment>
  );
}
