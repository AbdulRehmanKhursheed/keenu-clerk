import { ToastContext, useToastState, type Toast as ToastType } from "../../hooks/useToast";
import type { ReactNode } from "react";

export function ToastProvider({ children }: { children: ReactNode }) {
  const state = useToastState();

  return (
    <ToastContext.Provider value={state}>
      {children}
      <ToastContainer toasts={state.toasts} onRemove={state.removeToast} />
    </ToastContext.Provider>
  );
}

function ToastContainer({
  toasts,
  onRemove,
}: {
  toasts: ToastType[];
  onRemove: (id: number) => void;
}) {
  if (toasts.length === 0) return null;

  return (
    <div className="fixed bottom-6 right-6 z-[200] flex flex-col gap-2" style={{ maxWidth: 360 }}>
      {toasts.map((t) => (
        <div
          key={t.id}
          className="flex items-center gap-3 px-4 py-3 text-sm animate-[slideIn_0.2s_ease-out]"
          style={{
            background: "var(--ivory)",
            border: "1px solid var(--border-cream)",
            borderLeft: `3px solid ${t.type === "error" ? "var(--error)" : "var(--success)"}`,
            borderRadius: 8,
            boxShadow: "rgba(0,0,0,0.05) 0px 4px 24px",
            fontFamily: "var(--sans)",
            color: "var(--text-primary)",
          }}
        >
          <span className="flex-1">{t.message}</span>
          <button
            onClick={() => onRemove(t.id)}
            className="cursor-pointer shrink-0"
            style={{ color: "var(--text-tertiary)", background: "none", border: "none", fontSize: 16 }}
          >
            &times;
          </button>
        </div>
      ))}
    </div>
  );
}
