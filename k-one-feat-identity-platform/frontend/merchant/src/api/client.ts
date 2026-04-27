const BASE = "/api";

async function request<T>(
  path: string,
  token: string,
  options?: RequestInit
): Promise<T> {
  const res = await fetch(`${BASE}${path}`, {
    ...options,
    headers: {
      "Content-Type": "application/json",
      Authorization: `Bearer ${token}`,
      ...options?.headers,
    },
  });
  if (!res.ok) {
    const text = await res.text();
    throw new Error(text || `${res.status} ${res.statusText}`);
  }
  if (res.status === 204) return undefined as T;
  return res.json();
}

// ─── Types ──────────────────────────────────────────────────────────

export interface MerchantMe {
  user_id: string;
  email: string;
  display_name: string;
  org_id: string;
  org_name: string;
  org_slug: string;
  primary_branch_id: string;
  authorized_branches: string[];
  role: string;
  permissions: string[];
}

export interface Org {
  id: string;
  slug: string;
  legal_name: string;
  ntn?: string;
  phone?: string;
  email?: string;
}

export interface Branch {
  id: string;
  name: string;
  address?: string;
  phone?: string;
  timezone: string;
}

export interface CreateBranchReq {
  name: string;
  address?: string;
  phone?: string;
  timezone?: string;
}

export interface Employee {
  id: string;
  email: string;
  display_name: string;
  primary_branch_id: string;
  authorized_branches: string[];
  role: string;
  is_active: boolean;
}

export interface CreateEmployeeReq {
  email: string;
  display_name: string;
  phone?: string;
  password: string;
  role: string;
  primary_branch_id: string;
  authorized_branches?: string[];
}

export interface UpdateEmployeeReq {
  role?: string;
  primary_branch_id?: string;
  authorized_branches?: string[];
  is_active?: boolean;
}

export interface Role {
  role: string;
  permissions: string[];
}

export interface UpdateRolePermissionsReq {
  permissions: string[];
}

// ─── API ────────────────────────────────────────────────────────────

export const api = {
  // Queries
  me: (token: string) =>
    request<MerchantMe>("/merchant/me", token),

  org: (token: string) =>
    request<Org>("/merchant/org", token),

  branches: (token: string) =>
    request<{ branches: Branch[] }>("/merchant/branches", token),

  employees: (token: string) =>
    request<{ employees: Employee[] }>("/merchant/employees", token),

  roles: (token: string) =>
    request<{ roles: Role[] }>("/merchant/roles", token),

  // Mutations
  createBranch: (token: string, data: CreateBranchReq) =>
    request<Branch>("/merchant/branches", token, {
      method: "POST",
      body: JSON.stringify(data),
    }),

  createEmployee: (token: string, data: CreateEmployeeReq) =>
    request<Employee>("/merchant/employees", token, {
      method: "POST",
      body: JSON.stringify(data),
    }),

  updateEmployee: (token: string, id: string, data: UpdateEmployeeReq) =>
    request<Employee>(`/merchant/employees/${id}`, token, {
      method: "PUT",
      body: JSON.stringify(data),
    }),

  deleteEmployee: (token: string, id: string) =>
    request<void>(`/merchant/employees/${id}`, token, {
      method: "DELETE",
    }),

  updateRolePermissions: (token: string, role: string, data: UpdateRolePermissionsReq) =>
    request<Role>(`/merchant/roles/${role}`, token, {
      method: "PUT",
      body: JSON.stringify(data),
    }),
};
