import * as React from "react";
import i18next from "i18next";
import {Button} from "@/components/ui/button";
import {Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle} from "@/components/ui/dialog";
import {Input} from "@/components/ui/input";
import {FormRow} from "@/components/crud/FormRow";
import {useAccount} from "@/hooks/use-account";
import * as UserBackend from "@/backend/UserBackend";
import * as Setting from "@/lib/setting";
import {newUser} from "@/pages/defaults";

/** Creates the account of a person who has not signed in yet; their first sign-in with a verified email binds to it. */
export function AddPersonDialog({application, open, onOpenChange, onAdded}: {
  application: any;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onAdded: (userId: string) => void;
}) {
  const {account} = useAccount();
  const [email, setEmail] = React.useState("");
  const [name, setName] = React.useState("");
  const [saving, setSaving] = React.useState(false);
  const organization = application.organization;
  const canonicalDomain = application.organizationObj?.oauthCanonicalEmailDomain;

  const add = async() => {
    const address = email.trim().toLowerCase();
    if (!Setting.isValidEmail(address)) {
      Setting.showMessage("error", i18next.t("login:The input is not valid Email!"));
      return;
    }
    const username = address.split("@")[0];
    setSaving(true);
    try {
      const res: any = await UserBackend.addUser({
        ...newUser(account!, application.organizationObj ?? {}, organization),
        owner: organization,
        name: username,
        displayName: name.trim() || username,
        email: address,
        affiliation: "",
        tag: "",
        signupApplication: application.name,
      });
      if (res.status !== "ok") {
        Setting.showMessage("error", `${i18next.t("general:Failed to add")}: ${res.msg}`);
        return;
      }
      onAdded(`${organization}/${username}`);
      setEmail("");
      setName("");
      onOpenChange(false);
    } catch (error) {
      Setting.showMessage("error", `${i18next.t("general:Failed to connect to server")}: ${error}`);
    } finally {
      setSaving(false);
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <form
          onSubmit={(event) => {
            event.preventDefault();
            add();
          }}
        >
          <DialogHeader>
            <DialogTitle>{i18next.t("application:Add a person")}</DialogTitle>
            <DialogDescription>
              {i18next.t("application:Their first sign-in with this email address opens the account you create here.")}
            </DialogDescription>
          </DialogHeader>
          <FormRow
            label={i18next.t("general:Email")}
            htmlFor="add-person-email"
            required
          >
            <Input id="add-person-email" type="email" autoFocus value={email} onChange={(e) => setEmail(e.target.value)} />
            <p className="mt-1.5 text-xs text-muted-foreground">
              {canonicalDomain
                ? i18next.t("application:Google accounts sign in here as name@{domain}, so enter that address.").replace("{domain}", canonicalDomain)
                : i18next.t("application:If the server has a canonical email domain, enter name@that domain instead of the Google address.")}
            </p>
          </FormRow>
          <FormRow label={i18next.t("general:Display name")} htmlFor="add-person-name">
            <Input id="add-person-name" value={name} onChange={(e) => setName(e.target.value)} />
          </FormRow>
          <DialogFooter className="mt-2">
            <Button type="submit" disabled={saving}>{i18next.t("application:Add a person")}</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
