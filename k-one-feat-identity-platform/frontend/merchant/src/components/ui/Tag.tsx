interface TagProps {
  label: string;
  accent?: boolean;
}

export default function Tag({ label, accent }: TagProps) {
  return (
    <span
      className="text-xs px-2.5 py-1 inline-block"
      style={{
        fontFamily: "var(--mono)",
        fontSize: 12,
        borderRadius: 6,
        background: accent ? "var(--terracotta)" : "var(--warm-sand)",
        color: accent ? "var(--ivory)" : "var(--charcoal)",
        boxShadow: accent
          ? undefined
          : "var(--warm-sand) 0px 0px 0px 0px, var(--ring-warm) 0px 0px 0px 1px",
      }}
    >
      {label}
    </span>
  );
}
