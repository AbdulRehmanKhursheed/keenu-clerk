import { useAuth } from "react-oidc-context";

export function useToken(): string {
  const auth = useAuth();
  return auth.user?.access_token ?? "";
}
