import type { ButtonHTMLAttributes, ReactNode } from "react";

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: "primary" | "secondary" | "danger" | "ghost";
  size?: "sm" | "md";
  loading?: boolean;
  children: ReactNode;
}

const styles: Record<string, React.CSSProperties> = {
  primary: {
    background: "var(--terracotta)",
    color: "var(--ivory)",
    boxShadow: "var(--terracotta) 0px 0px 0px 0px, var(--terracotta) 0px 0px 0px 1px",
  },
  secondary: {
    background: "var(--warm-sand)",
    color: "var(--charcoal)",
    boxShadow: "var(--warm-sand) 0px 0px 0px 0px, var(--ring-warm) 0px 0px 0px 1px",
  },
  danger: {
    background: "var(--error)",
    color: "var(--ivory)",
    boxShadow: "var(--error) 0px 0px 0px 0px, var(--error) 0px 0px 0px 1px",
  },
  ghost: {
    background: "transparent",
    color: "var(--text-secondary)",
  },
};

export default function Button({
  variant = "secondary",
  size = "md",
  loading,
  children,
  disabled,
  ...props
}: ButtonProps) {
  const pad = size === "sm" ? "6px 12px" : "8px 16px";
  const fontSize = size === "sm" ? 13 : 14;
  const radius = variant === "primary" ? 12 : 8;

  return (
    <button
      {...props}
      disabled={disabled || loading}
      className="inline-flex items-center justify-center gap-2 font-medium transition-all duration-150 cursor-pointer hover:brightness-95 active:scale-[0.98] disabled:opacity-50 disabled:cursor-not-allowed"
      style={{
        ...styles[variant],
        padding: pad,
        fontSize,
        borderRadius: radius,
        fontFamily: "var(--sans)",
        border: "none",
      }}
    >
      {loading && (
        <span
          className="w-3.5 h-3.5 border-2 border-current border-t-transparent rounded-full animate-spin"
          style={{ opacity: 0.7 }}
        />
      )}
      {children}
    </button>
  );
}
