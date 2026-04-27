import { useAuth } from "react-oidc-context";

export default function LoginScreen() {
  const auth = useAuth();

  return (
    <div
      className="min-h-screen flex items-center justify-center"
      style={{ background: "var(--parchment)" }}
    >
      <div className="text-center max-w-sm mx-auto px-6">
        {/* Brand mark */}
        <div className="mb-10">
          <h1
            className="text-5xl mb-3"
            style={{
              fontFamily: "var(--serif)",
              fontWeight: 500,
              lineHeight: 1.1,
              color: "var(--text-primary)",
            }}
          >
            Keenu One
          </h1>
          <p
            className="text-base"
            style={{ color: "var(--text-tertiary)", fontFamily: "var(--sans)" }}
          >
            Merchant Portal
          </p>
        </div>

        {/* Divider */}
        <div
          className="w-12 h-px mx-auto mb-10"
          style={{ background: "var(--border-warm)" }}
        />

        {/* Sign in */}
        <button
          onClick={() => auth.signinRedirect()}
          className="w-full py-3 px-6 text-base font-medium transition-all duration-200 cursor-pointer hover:brightness-95 active:scale-[0.98]"
          style={{
            background: "var(--terracotta)",
            color: "var(--ivory)",
            borderRadius: 12,
            fontFamily: "var(--sans)",
            boxShadow: "var(--terracotta) 0px 0px 0px 0px, var(--terracotta) 0px 0px 0px 1px",
          }}
        >
          Sign in
        </button>

        <p
          className="mt-8 text-xs tracking-wide"
          style={{ color: "var(--text-tertiary)" }}
        >
          Secured by OIDC &middot; PKCE
        </p>
      </div>
    </div>
  );
}
