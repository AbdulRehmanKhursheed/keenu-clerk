import type { InputHTMLAttributes } from "react";

interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
  label: string;
  error?: string;
}

export default function Input({ label, error, ...props }: InputProps) {
  return (
    <div className="flex flex-col gap-1.5">
      <label
        className="text-xs uppercase tracking-wider"
        style={{
          color: "var(--text-tertiary)",
          fontFamily: "var(--sans)",
          fontWeight: 500,
          fontSize: 11,
          letterSpacing: "0.5px",
        }}
      >
        {label}
      </label>
      <input
        {...props}
        className="w-full text-sm outline-none transition-colors"
        style={{
          background: "var(--parchment)",
          color: "var(--text-primary)",
          border: `1px solid ${error ? "var(--error)" : "var(--border-cream)"}`,
          borderRadius: 12,
          padding: "10px 14px",
          fontFamily: "var(--sans)",
          fontSize: 14,
        }}
      />
      {error && (
        <span className="text-xs" style={{ color: "var(--error)", fontSize: 12 }}>
          {error}
        </span>
      )}
    </div>
  );
}
