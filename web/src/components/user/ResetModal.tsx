import * as React from "react";
import i18next from "i18next";
import {Button} from "@/components/ui/button";
import {Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle} from "@/components/ui/dialog";
import {Input} from "@/components/ui/input";
import {Label} from "@/components/ui/label";
import {SendCodeInput} from "@/components/auth/SendCodeInput";
import * as UserBackend from "@/backend/UserBackend";
import * as Setting from "@/lib/setting";

interface ResetModalProps {
  application: any;
  buttonText: string;
  disabled?: boolean;
}

/**
 * "Reset Email..." of the user page. Ported from
 * web/src/common/modal/ResetModal.js: the code is sent with method "reset" and
 * the new address is confirmed through /api/reset-email-or-phone.
 */
export function ResetModal({application, buttonText, disabled}: ResetModalProps) {
  const [open, setOpen] = React.useState(false);
  const [submitting, setSubmitting] = React.useState(false);
  const [dest, setDest] = React.useState("");
  const [code, setCode] = React.useState("");
  // the new email belongs to another account, which is merged into this one once it is verified
  const [mergeable, setMergeable] = React.useState(false);

  React.useEffect(() => {
    setMergeable(false);
    if (!open || !Setting.isValidEmail(dest)) {
      return;
    }
    let active = true;
    const timer = setTimeout(() => {
      UserBackend.checkUserMerge(dest, "current").then((res: any) => {
        if (active && res.status === "ok" && res.data === "merge") {
          setMergeable(true);
        }
      });
    }, 400);
    return () => {
      active = false;
      clearTimeout(timer);
    };
  }, [open, dest]);

  const close = () => {
    setOpen(false);
    setDest("");
    setCode("");
  };

  const handleOk = () => {
    if (dest === "") {
      Setting.showMessage("error", i18next.t("user:Email cannot be empty"));
      return;
    }
    if (code === "") {
      Setting.showMessage("error", i18next.t("code:Empty code"));
      return;
    }

    setSubmitting(true);
    const request = mergeable
      ? UserBackend.mergeUser({type: "email", dest, code, keep: "current"})
      : UserBackend.resetEmail(dest, code);
    request.then((res: any) => {
      if (res.status === "ok") {
        Setting.showMessage("success", mergeable ? i18next.t("user:Accounts merged successfully") : i18next.t("user:Email reset successfully"));
        window.location.reload();
      } else {
        Setting.showMessage("error", i18next.t("user:" + res.msg));
        setSubmitting(false);
      }
    });
  };

  return (
    <>
      <Button disabled={disabled} onClick={() => setOpen(true)}>
        {buttonText}
      </Button>
      <Dialog open={open} onOpenChange={(next) => (next ? setOpen(true) : close())}>
        <DialogContent className="sm:max-w-[600px]">
          <DialogHeader>
            <DialogTitle>{buttonText}</DialogTitle>
          </DialogHeader>
          <div className="space-y-4">
            <div className="space-y-2">
              <Label>{i18next.t("user:New Email")}</Label>
              <Input
                value={dest}
                placeholder={i18next.t("user:Input your email")}
                onChange={(e) => setDest(e.target.value)}
              />
            </div>
            <div className="space-y-2">
              <Label>{i18next.t("code:Code you received")}</Label>
              <SendCodeInput
                value={code}
                onChange={setCode}
                method="reset"
                dest={dest}
                applicationId={Setting.getApplicationName(application)}
                application={application}
              />
            </div>
            {mergeable ? (
              <p className="text-sm text-muted-foreground">{i18next.t("user:It already belongs to another account. Once it is verified, that account is merged into this one and deleted.")}</p>
            ) : null}
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={close}>{i18next.t("general:Cancel")}</Button>
            <Button loading={submitting} onClick={handleOk}>{mergeable ? i18next.t("user:Merge accounts") : buttonText}</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  );
}
