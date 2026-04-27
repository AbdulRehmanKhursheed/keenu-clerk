import { useQuery } from "@tanstack/react-query";
import { api } from "../api/client";
import { useToken } from "./useToken";

export function useMe() {
  const token = useToken();
  return useQuery({
    queryKey: ["me"],
    queryFn: () => api.me(token),
    enabled: !!token,
  });
}
