import type { AuthProviderProps } from "react-oidc-context";

export const oidcConfig: AuthProviderProps = {
  authority: "https://kababjees-5gpm3k.us1.zitadel.cloud",
  client_id: "369841560285710742",
  redirect_uri: window.location.origin + "/callback",
  post_logout_redirect_uri: window.location.origin,
  scope: "openid profile email urn:zitadel:iam:org:project:roles urn:zitadel:iam:user:resourceowner",
  response_type: "code",
  onSigninCallback: () => {
    window.history.replaceState({}, document.title, window.location.pathname);
  },
};
