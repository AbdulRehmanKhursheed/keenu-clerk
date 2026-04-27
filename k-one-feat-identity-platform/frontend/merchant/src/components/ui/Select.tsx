import type { SelectHTMLAttributes } from "react";

interface SelectProps extends SelectHTMLAttributes<HTMLSelectElement> {
  label: string;
  error?: string;
  options: { value: string; label: string }[];
  placeholder?: string;
}

export default function Select({ label, error, options, placeholder, ...props }: SelectProps) {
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
      <select
        {...props}
        className="w-full text-sm outline-none transition-colors cursor-pointer"
        style={{
          background: "var(--parchment)",
          color: "var(--text-primary)",
          border: `1px solid ${error ? "var(--error)" : "var(--border-cream)"}`,
          borderRadius: 12,
          padding: "10px 14px",
          fontFamily: "var(--sans)",
          fontSize: 14,
        }}
      >
        {placeholder && <option value="">{placeholder}</option>}
        {options.map((o) => (
          <option key={o.value} value={o.value}>
            {o.label}
          </option>
        ))}
      </select>
      {error && (
        <span className="text-xs" style={{ color: "var(--error)", fontSize: 12 }}>
          {error}
        </span>
      )}
    </div>
  );
}
