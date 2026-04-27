import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api, type CreateBranchReq } from "../api/client";
import { useToken } from "./useToken";
import { useToast } from "./useToast";

export function useBranches() {
  const token = useToken();
  const queryClient = useQueryClient();
  const { addToast } = useToast();

  const query = useQuery({
    queryKey: ["branches"],
    queryFn: () => api.branches(token),
    enabled: !!token,
  });

  const createMutation = useMutation({
    mutationFn: (data: CreateBranchReq) => api.createBranch(token, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["branches"] });
      addToast("Branch created");
    },
    onError: (err: Error) => addToast(err.message, "error"),
  });

  return { ...query, createBranch: createMutation };
}
