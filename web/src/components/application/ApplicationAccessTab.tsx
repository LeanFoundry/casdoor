import * as React from "react";
import i18next from "i18next";
import {UserPlus} from "lucide-react";
import {Link} from "react-router-dom";
import {Button} from "@/components/ui/button";
import {RadioGroup, RadioGroupItem} from "@/components/ui/radio-group";
import {AddPersonDialog} from "@/components/application/AddPersonDialog";
import type {ApplicationTabProps} from "@/components/application/types";
import {MultiSelect} from "@/components/common/MultiSelect";
import {FormRow} from "@/components/crud/FormRow";
import type {ApplicationAccess} from "@/hooks/use-application-access";
import {useGroupOptions, useUserOptions} from "@/hooks/use-options";
import * as Setting from "@/lib/setting";

interface Choice {
  value: string;
  title: string;
  description: string;
}

function Choices({name, value, onChange, choices}: {name: string; value: string; onChange: (value: string) => void; choices: Choice[]}) {
  return (
    <RadioGroup value={value} onValueChange={onChange} className="gap-0 divide-y rounded-lg border" aria-label={name}>
      {choices.map((choice) => (
        <label key={choice.value} htmlFor={`${name}-${choice.value}`} className="flex cursor-pointer items-start gap-3 p-3 has-[[data-state=checked]]:bg-muted/60">
          <RadioGroupItem id={`${name}-${choice.value}`} value={choice.value} className="mt-0.5 shrink-0" />
          <span className="min-w-0">
            <span className="block text-sm font-medium">{choice.title}</span>
            <span className="block text-sm text-muted-foreground">{choice.description}</span>
          </span>
        </label>
      ))}
    </RadioGroup>
  );
}

/** The providers a new person can come in with, each with the addresses it lets through. */
function SignupProviders({application, providerObjs}: {application: any; providerObjs: any[]}) {
  const rows = (application.providers ?? [])
    .filter((item: any) => item.canSignUp)
    .map((item: any) => providerObjs.find((provider) => provider.name === item.name))
    .filter((provider: any) => provider && ["OAuth", "SAML"].includes(provider.category));

  if (rows.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">
        {i18next.t("application:No provider of this app lets new people sign up. Turn on Can signup for one in the Providers tab.")}
      </p>
    );
  }
  return (
    <ul className="space-y-1 text-sm">
      {rows.map((provider: any) => (
        <li key={`${provider.owner}/${provider.name}`}>
          <Link to={`/providers/${provider.owner}/${provider.name}`} className="font-medium underline underline-offset-4">
            {provider.displayName || provider.name}
          </Link>
          {": "}
          {provider.emailRegex ? (
            <>
              {i18next.t("application:only addresses that match")} <code className="break-all rounded bg-muted px-1 py-0.5 text-xs">{provider.emailRegex}</code>
            </>
          ) : (
            <span className="text-destructive">{i18next.t("application:every account of this provider. Set its Email regex to limit it.")}</span>
          )}
        </li>
      ))}
    </ul>
  );
}

/** The "Access" tab: who may create an account here, and who of them may sign in. */
export function ApplicationAccessTab({application, updateField, providerObjs, access, updateAccess}: ApplicationTabProps & {
  providerObjs: any[];
  access: ApplicationAccess | null;
  updateAccess: (updates: Partial<ApplicationAccess>) => void;
}) {
  const organization = application.organization;
  const users = useUserOptions(organization);
  const groups = useGroupOptions(organization);
  const [addOpen, setAddOpen] = React.useState(false);

  if (organization === "built-in") {
    return (
      <p className="py-2.5 text-sm text-muted-foreground xl:col-span-2">
        {i18next.t("application:Everybody in the built-in organization is an administrator. Nobody can sign up there, and all of them can sign in. Give people an organization of their own.")}
      </p>
    );
  }

  const signup = !application.enableSignUp ? "nobody" : application.disableSelfSignup ? "provider" : "anybody";

  return (
    <>
      <FormRow label={i18next.t("application:Who may sign up")}>
        <div className="space-y-3">
          <Choices
            name="signup"
            value={signup}
            onChange={(value) => {
              updateField("enableSignUp", value !== "nobody");
              updateField("disableSelfSignup", value === "provider");
            }}
            choices={[
              {
                value: "nobody",
                title: i18next.t("application:Nobody"),
                description: i18next.t("application:Only the people you add get an account."),
              },
              {
                value: "provider",
                title: i18next.t("application:With a provider or an invitation"),
                description: i18next.t("application:A first sign-in with Google or another provider creates the account. The sign-up page needs an invitation code."),
              },
              {
                value: "anybody",
                title: i18next.t("application:Anybody"),
                description: i18next.t("application:The sign-up page is open to everybody who can reach it."),
              },
            ]}
          />
          {signup !== "nobody" ? <SignupProviders application={application} providerObjs={providerObjs} /> : null}
        </div>
      </FormRow>

      <FormRow label={i18next.t("application:Who may sign in")}>
        {application.isShared ? (
          <p className="text-sm text-muted-foreground">
            {i18next.t("application:This app is shared by all organizations. Each one limits its own people under Permissions.")}
          </p>
        ) : access === null ? null : access.mode === "custom" ? (
          <div className="space-y-2 text-sm">
            <p>{i18next.t("application:These permissions decide together, so change them on their own pages.")}</p>
            <ul className="list-disc pl-5">
              {access.active.map((permission) => (
                <li key={permission.name}>
                  <Link to={`/permissions/${permission.owner}/${permission.name}`} className="underline underline-offset-4">
                    {permission.displayName || permission.name}
                  </Link>
                </li>
              ))}
            </ul>
          </div>
        ) : (
          <div className="space-y-3">
            <Choices
              name="signin"
              value={access.mode}
              onChange={(value) => updateAccess({mode: value as ApplicationAccess["mode"]})}
              choices={[
                {
                  value: "everybody",
                  title: i18next.t("application:Everybody in the organization"),
                  description: i18next.t("application:Each account of {organization} can open this app.").replace("{organization}", organization),
                },
                {
                  value: "listed",
                  title: i18next.t("application:Only the people and groups listed"),
                  description: i18next.t("application:Others are refused, also right after they sign up. Administrators always get in."),
                },
              ]}
            />
            {access.mode === "listed" ? (
              <>
                <div className="space-y-1.5">
                  <span className="text-sm font-medium">{i18next.t("general:Users")}</span>
                  <MultiSelect value={access.users} onChange={(value) => updateAccess({users: value})} options={users} />
                </div>
                <div className="space-y-1.5">
                  <span className="text-sm font-medium">{i18next.t("general:Groups")}</span>
                  <MultiSelect value={access.groups} onChange={(value) => updateAccess({groups: value})} options={groups} />
                </div>
                {access.users.length + access.groups.length === 0 ? (
                  <p className="text-sm text-destructive">{i18next.t("application:The list is empty, so only administrators can sign in.")}</p>
                ) : null}
              </>
            ) : null}
          </div>
        )}
        <Button type="button" variant="outline" className="mt-3" onClick={() => setAddOpen(true)}>
          <UserPlus />
          {i18next.t("application:Add a person")}
        </Button>
      </FormRow>

      <AddPersonDialog
        application={application}
        open={addOpen}
        onOpenChange={setAddOpen}
        onAdded={(userId) => {
          if (access?.mode === "listed") {
            updateAccess({users: [...access.users, userId]});
            Setting.showMessage("success", i18next.t("application:Account created and put on the list. Save to let them in."));
          } else {
            Setting.showMessage("success", i18next.t("general:Successfully added"));
          }
        }}
      />
    </>
  );
}
