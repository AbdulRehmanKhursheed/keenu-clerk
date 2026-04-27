import { useState } from "react";
import { Outlet } from "react-router-dom";
import { useAuth } from "react-oidc-context";
import Sidebar from "./Sidebar";
import Button from "../ui/Button";

export default function AppShell() {
  const auth = useAuth();
  const [sidebarOpen, setSidebarOpen] = useState(false);

  return (
    <div className="min-h-screen flex" style={{ background: "var(--parchment)" }}>
      {/* Desktop sidebar */}
      <aside className="hidden lg:block w-60 shrink-0 sticky top-0 h-screen overflow-y-auto">
        <Sidebar />
      </aside>

      {/* Mobile sidebar overlay */}
      {sidebarOpen && (
        <div
          className="fixed inset-0 z-50 lg:hidden"
          onClick={() => setSidebarOpen(false)}
        >
          <div className="absolute inset-0" style={{ background: "rgba(0,0,0,0.3)" }} />
          <aside
            className="relative w-60 h-full overflow-y-auto"
            onClick={(e) => e.stopPropagation()}
          >
            <Sidebar onClose={() => setSidebarOpen(false)} />
          </aside>
        </div>
      )}

      {/* Main */}
      <div className="flex-1 flex flex-col min-w-0">
        {/* Top bar */}
        <header
          className="sticky top-0 z-40 h-14 flex items-center justify-between px-6 shrink-0"
          style={{
            background: "var(--ivory)",
            borderBottom: "1px solid var(--border-cream)",
          }}
        >
          <button
            className="lg:hidden cursor-pointer p-1"
            onClick={() => setSidebarOpen(true)}
            style={{
              background: "none",
              border: "none",
              fontSize: 20,
              color: "var(--text-secondary)",
            }}
          >
            &#9776;
          </button>
          <div className="hidden lg:block" />
          <Button variant="ghost" size="sm" onClick={() => auth.signoutRedirect()}>
            Sign out
          </Button>
        </header>

        {/* Content */}
        <main className="flex-1 p-6 lg:p-10">
          <div className="max-w-4xl mx-auto">
            <Outlet />
          </div>
        </main>
      </div>
    </div>
  );
}
