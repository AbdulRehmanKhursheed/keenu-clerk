import { useAuth } from "react-oidc-context";
import { Routes, Route, Navigate } from "react-router-dom";
import { ToastProvider } from "./components/ui/Toast";
import AppShell from "./components/layout/AppShell";
import LoginScreen from "./pages/LoginScreen";
import DashboardPage from "./pages/DashboardPage";
import BranchesPage from "./pages/BranchesPage";
import EmployeesPage from "./pages/EmployeesPage";
import RolesPage from "./pages/RolesPage";

function App() {
  const auth = useAuth();

  if (auth.isLoading) {
    return (
      <div className="min-h-screen flex items-center justify-center" style={{ background: "var(--parchment)" }}>
        <p className="text-sm" style={{ color: "var(--text-tertiary)" }}>Initializing...</p>
      </div>
    );
  }

  if (auth.error) {
    return (
      <div className="min-h-screen flex items-center justify-center" style={{ background: "var(--parchment)" }}>
        <div className="text-center max-w-sm px-6">
          <p className="text-sm mb-3" style={{ color: "var(--error)", fontFamily: "var(--mono)" }}>
            Authentication Error
          </p>
          <p className="text-sm mb-6" style={{ color: "var(--text-secondary)" }}>
            {auth.error.message}
          </p>
          <button
            onClick={() => auth.signinRedirect()}
            className="px-6 py-2.5 text-sm font-medium cursor-pointer"
            style={{ background: "var(--terracotta)", color: "var(--ivory)", borderRadius: 12, border: "none" }}
          >
            Try again
          </button>
        </div>
      </div>
    );
  }

  if (!auth.isAuthenticated) {
    return (
      <Routes>
        <Route path="/callback" element={<CallbackHandler />} />
        <Route path="*" element={<LoginScreen />} />
      </Routes>
    );
  }

  return (
    <ToastProvider>
      <Routes>
        <Route path="/callback" element={<CallbackHandler />} />
        <Route element={<AppShell />}>
          <Route index element={<DashboardPage />} />
          <Route path="branches" element={<BranchesPage />} />
          <Route path="employees" element={<EmployeesPage />} />
          <Route path="roles" element={<RolesPage />} />
        </Route>
      </Routes>
    </ToastProvider>
  );
}

function CallbackHandler() {
  const auth = useAuth();
  if (auth.isLoading) return null;
  return <Navigate to="/" replace />;
}

export default App;
