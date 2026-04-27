import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api, type UpdateRolePermissionsReq } from "../api/client";
import { useToken } from "./useToken";
import { useToast } from "./useToast";

export function useRoles() {
  const token = useToken();
  const queryClient = useQueryClient();
  const { addToast } = useToast();

  const query = useQuery({
    queryKey: ["roles"],
    queryFn: () => api.roles(token),
    enabled: !!token,
  });

  const updateMutation = useMutation({
    mutationFn: ({ role, data }: { role: string; data: UpdateRolePermissionsReq }) =>
      api.updateRolePermissions(token, role, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["roles"] });
      addToast("Permissions updated");
    },
    onError: (err: Error) => addToast(err.message, "error"),
  });

  return { ...query, updatePermissions: updateMutation };
}
