import * as React from "react";
import i18next from "i18next";
import {useNavigate, useParams} from "react-router-dom";
import {UnauthorizedPage} from "@/components/common/UnauthorizedPage";
import {Button} from "@/components/ui/button";
import {Tabs, TabsContent, TabsList, TabsTrigger} from "@/components/ui/tabs";
import {Loading} from "@/components/common/Loading";
import {ApplicationExportButton, ApplicationImportModal} from "@/components/application/ApplicationImportExport";
import {ApplicationAccessTab} from "@/components/application/ApplicationAccessTab";
import {ApplicationAuthenticationTab} from "@/components/application/ApplicationAuthenticationTab";
import {ApplicationBasicTab} from "@/components/application/ApplicationBasicTab";
import {ApplicationOidcOauthTab} from "@/components/application/ApplicationOidcOauthTab";
import {ApplicationProvidersTab} from "@/components/application/ApplicationProvidersTab";
import {ApplicationSamlTab} from "@/components/application/ApplicationSamlTab";
import {ApplicationSecurityTab} from "@/components/application/ApplicationSecurityTab";
import {ApplicationUiCustomizationTab} from "@/components/application/ApplicationUiCustomizationTab";
import type {MenuMode} from "@/components/application/types";
import {EditPageShell} from "@/components/crud/EditPageShell";
import {formGridClass} from "@/components/crud/FormRow";
import NotFoundPage from "@/pages/NotFoundPage";
import {useAccount} from "@/hooks/use-account";
import {useApplicationAccess} from "@/hooks/use-application-access";
import {useEditRecord} from "@/hooks/use-edit-record";
import {useCertOptions, useOrganizationOptions, useProviderList, useProviderOptions} from "@/hooks/use-options";
import {getModeTitleKey, submitEdit} from "@/lib/crud";
import * as ApplicationBackend from "@/backend/ApplicationBackend";
import * as Setting from "@/lib/setting";
import {authConfig} from "@/auth/Auth";
import {cn} from "@/lib/utils";

/** the tabs, in the antd page's order after "access"; also what the URL hash may name */
const TAB_KEYS = [
  "basic",
  "access",
  "authentication",
  "oidc-oauth",
  "saml",
  "providers",
  "ui-customization",
  "security",
];

export default function ApplicationEditPage() {
  const {applicationName = ""} = useParams();
  const navigate = useNavigate();
  const {account} = useAccount();
  const [saving, setSaving] = React.useState(false);

  const organizations = useOrganizationOptions();
  const {record: application, updateField, setRecord, loading, notFound, denied, mode, setMode, reload} = useEditRecord<any>({
    fetch: () => ApplicationBackend.getApplication("admin", applicationName),
    transform: (app) => ({...app, enableDarkLogo: !!app.logoDark}),
    deps: [applicationName],
  });

  // the application's organization, the one in the URL may be another
  const providers = useProviderOptions(application?.organization ?? "");
  const providerList = useProviderList(application?.organization ?? "");
  const providerObjs = providerList ?? [];
  const certs = useCertOptions((application?.isShared ? account?.owner : application?.organization) ?? "");

  const {access, update: updateAccess, save: saveAccess} = useApplicationAccess(application?.organization ?? "", applicationName);

  // antd keeps the open tab in the URL hash and lets the user lay the tabs out
  // across the top or down the side; both are page state, not application fields
  const [activeTab, setActiveTab] = React.useState(() => {
    const hash = window.location.hash.replace("#", "");
    return TAB_KEYS.includes(hash) ? hash : "basic";
  });
  const [menuMode, setMenuMode] = React.useState<MenuMode>("horizontal");
  const selectTab = (key: string) => {
    setActiveTab(key);
    window.location.hash = key;
  };
  const [samlMetadata, setSamlMetadata] = React.useState("");
  const enableSamlPostBinding = !!application?.enableSamlPostBinding;

  React.useEffect(() => {
    // the metadata is generated from the saved application, so it needs it to exist
    if (mode === "add" || !applicationName) {
      return;
    }
    ApplicationBackend.getSamlMetadata("admin", applicationName, enableSamlPostBinding).then((data: any) => {
      setSamlMetadata(data?.toString() ?? "");
    });
  }, [mode, applicationName, enableSamlPostBinding]);

  if (denied) {
    return <UnauthorizedPage />;
  }

  if (notFound) {
    return <NotFoundPage />;
  }

  if (loading || application === null) {
    return <Loading />;
  }

  const idpInitiatedSsoUrl =
    `${Setting.getOriginUrl()}/login/saml/authorize/${application.owner}/${encodeURIComponent(applicationName)}`;
  const samlMetadataUrl =
    `${Setting.getOriginUrl()}/api/saml/metadata?application=admin/${encodeURIComponent(applicationName)}` +
    `&enablePostBinding=${enableSamlPostBinding}`;

  // without a sign-in URL of its own the application signs in on this server, not on its home page
  const preview = () => {
    if (application.signinUrl || authConfig.appName === application.name) {
      Setting.goToLink(Setting.getLoginLink(application));
      return;
    }
    const redirectUri = application.redirectUris?.[0];
    const clientId = application.isShared ? `${application.clientId}-org-${account?.owner}` : application.clientId;
    Setting.goToLink(redirectUri
      ? `/login/oauth/authorize?client_id=${clientId}&response_type=code&redirect_uri=${encodeURIComponent(redirectUri)}&scope=read&state=door`
      : `/login/${application.organization}`);
  };

  const save = async(exitAfterSave: boolean) => {
    // a provider row whose provider has since been deleted, or a sign-in method
    // this Door does not know, would be posted back as a dangling reference;
    // without the provider list no row can be called dangling
    const knownProviders = providerList?.map((item: any) => item.name);
    const applicationProviders = (application.providers ?? []).filter((item: any) =>
      knownProviders?.includes(item.name) ?? true,
    );
    const signinMethods = (application.signinMethods ?? []).filter((item: any) =>
      ["Password", "Magic link", "Device login"].includes(item.name),
    );
    // a row added but never given a name would show up on the signup page as a text box
    const signinItems = application.signinItems?.filter((item: any) => !item.name?.startsWith("Please select a signin item"));
    const signupItems = application.signupItems?.filter((item: any) => !item.name?.startsWith("Please select a signup item"));

    // antd trims every custom scope and refuses to save one without a scope name,
    // which is also what the backend's validateCustomScopes() enforces
    const customScopes = (application.customScopes ?? []).map((item: any) => ({
      ...item,
      scope: (item?.scope ?? "").trim(),
      displayName: (item?.displayName ?? "").trim(),
      description: (item?.description ?? "").trim(),
    }));
    if (customScopes.some((scope: any) => scope.scope === "")) {
      Setting.showMessage("error", `${i18next.t("general:Name")}: ${i18next.t("general:This field is required")}`);
      return;
    }

    const providerRows = applicationProviders.map((item: any) => ({
      ...item,
      provider: item.provider ?? providerObjs.find((provider: any) => provider.name === item.name),
    }));
    const hasSigninMethod = Setting.hasAnySigninMethod({...application, providers: providerRows, signinMethods, signinItems});

    // the list of the Access tab is a permission of its own, written once the application is
    const thenSaveAccess = async(res: any) => {
      if (res.status !== "ok") {
        return res;
      }
      const accessRes = await saveAccess(application, account);
      if (accessRes === null) {
        return res;
      }
      return accessRes.status === "ok" ? {...res, data: accessRes.data === "Unaffected" ? res.data : accessRes.data} : accessRes;
    };

    const isAdd = mode === "add";
    setSaving(true);
    await submitEdit({
      mode,
      record: {...Setting.deepCopy(application), providers: applicationProviders, signinMethods, signinItems, signupItems, customScopes},
      add: (record) => ApplicationBackend.addApplication(record).then(thenSaveAccess),
      update: (record) => ApplicationBackend.updateApplication("admin", applicationName, record).then(thenSaveAccess),
      onSaved: () => {
        if (!hasSigninMethod) {
          Setting.showMessage("warning", i18next.t("application:No sign-in method is enabled, users will have no way to sign in. Enable one in Signin methods, or turn on Can signin for a provider."));
        }
        setMode("edit");
        if (exitAfterSave) {
          navigate("/applications");
        } else if (application.name !== applicationName) {
          navigate(`/applications/${application.organization}/${application.name}${window.location.hash}`, {replace: true});
        } else if (isAdd) {
          // the client ID, the client secret and the token format are generated by the
          // server, so the application has to be reloaded to pick them up
          reload();
        }
      },
    });
    setSaving(false);
  };

  const tabClassName = cn(formGridClass, menuMode === "vertical" && "mt-0 min-w-0 flex-1");

  return (
    <EditPageShell
      title={`${i18next.t(getModeTitleKey("application:Edit Application", mode))} - ${application.displayName || application.name}`}
      mode={mode}
      backTo="/applications"
      onSave={save}
      saving={saving}
      extraActions={
        <>
          <Button variant="outline" onClick={preview}>
            {i18next.t("general:Preview")}
          </Button>
          {mode !== "add" ? (
            <>
              <ApplicationExportButton application={application} />
              <ApplicationImportModal
                application={application}
                onImport={(updates) => setRecord((prev: any) => (prev === null ? prev : {...prev, ...updates}))}
              />
            </>
          ) : null}
        </>
      }
    >
      <Tabs
        value={activeTab}
        onValueChange={selectTab}
        orientation={menuMode === "vertical" ? "vertical" : "horizontal"}
        className={menuMode === "vertical" ? "flex items-start gap-4" : undefined}
      >
        <TabsList className={menuMode === "vertical" ? "sticky top-0 h-auto flex-col items-stretch" : "mb-2 flex-wrap"}>
          <TabsTrigger value="basic">{i18next.t("application:Basic")}</TabsTrigger>
          <TabsTrigger value="access">{i18next.t("general:Access")}</TabsTrigger>
          <TabsTrigger value="authentication">{i18next.t("application:Authentication")}</TabsTrigger>
          <TabsTrigger value="oidc-oauth">OIDC/OAuth</TabsTrigger>
          <TabsTrigger value="saml">SAML</TabsTrigger>
          <TabsTrigger value="providers">{i18next.t("application:Providers")}</TabsTrigger>
          <TabsTrigger value="ui-customization">{i18next.t("application:UI Customization")}</TabsTrigger>
          <TabsTrigger value="security">{i18next.t("application:Security")}</TabsTrigger>
        </TabsList>

        <TabsContent value="basic" className={tabClassName}>
          <ApplicationBasicTab
            application={application}
            updateField={updateField}
            mode={mode}
            account={account}
            organizations={organizations}
            menuMode={menuMode}
            setMenuMode={setMenuMode}
          />
        </TabsContent>

        <TabsContent value="access" className={tabClassName}>
          <ApplicationAccessTab
            application={application}
            updateField={updateField}
            providerObjs={providerObjs}
            access={access}
            updateAccess={updateAccess}
          />
        </TabsContent>

        <TabsContent value="authentication" className={tabClassName}>
          <ApplicationAuthenticationTab application={application} updateField={updateField} />
        </TabsContent>

        <TabsContent value="oidc-oauth" className={tabClassName}>
          <ApplicationOidcOauthTab application={application} updateField={updateField} />
        </TabsContent>

        <TabsContent value="saml" className={tabClassName}>
          <ApplicationSamlTab
            application={application}
            updateField={updateField}
            mode={mode}
            samlMetadata={samlMetadata}
            samlMetadataUrl={samlMetadataUrl}
            idpInitiatedSsoUrl={idpInitiatedSsoUrl}
          />
        </TabsContent>

        <TabsContent value="providers" className={tabClassName}>
          <ApplicationProvidersTab
            application={application}
            updateField={updateField}
            providers={providers}
            providerObjs={providerObjs}
          />
        </TabsContent>

        <TabsContent value="ui-customization" className={tabClassName}>
          <ApplicationUiCustomizationTab application={application} updateField={updateField} />
        </TabsContent>

        <TabsContent value="security" className={tabClassName}>
          <ApplicationSecurityTab
            application={application}
            updateField={updateField}
            mode={mode}
            account={account}
            certs={certs}
          />
        </TabsContent>
      </Tabs>
    </EditPageShell>
  );
}
