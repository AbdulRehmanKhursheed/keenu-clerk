import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api, type CreateEmployeeReq, type UpdateEmployeeReq } from "../api/client";
import { useToken } from "./useToken";
import { useToast } from "./useToast";

export function useEmployees() {
  const token = useToken();
  const queryClient = useQueryClient();
  const { addToast } = useToast();

  const query = useQuery({
    queryKey: ["employees"],
    queryFn: () => api.employees(token),
    enabled: !!token,
  });

  const createMutation = useMutation({
    mutationFn: (data: CreateEmployeeReq) => api.createEmployee(token, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["employees"] });
      addToast("Employee created");
    },
    onError: (err: Error) => addToast(err.message, "error"),
  });

  const updateMutation = useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateEmployeeReq }) =>
      api.updateEmployee(token, id, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["employees"] });
      addToast("Employee updated");
    },
    onError: (err: Error) => addToast(err.message, "error"),
  });

  const deleteMutation = useMutation({
    mutationFn: (id: string) => api.deleteEmployee(token, id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["employees"] });
      addToast("Employee deactivated");
    },
    onError: (err: Error) => addToast(err.message, "error"),
  });

  return {
    ...query,
    createEmployee: createMutation,
    updateEmployee: updateMutation,
    deleteEmployee: deleteMutation,
  };
}
