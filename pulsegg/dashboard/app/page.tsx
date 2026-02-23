import Link from "next/link";

export default function Home() {
  return (
    <main style={{
      minHeight: "100vh",
      display: "flex",
      flexDirection: "column",
      alignItems: "center",
      justifyContent: "center",
      padding: "2rem",
      background: "radial-gradient(ellipse at 20% 50%, #0d1a2e 0%, #080c14 60%)"
    }}>
      <div style={{ textAlign: "center", maxWidth: "600px" }}>
        <div style={{
          fontSize: "11px",
          letterSpacing: "0.3em",
          color: "var(--accent)",
          marginBottom: "1rem",
          textTransform: "uppercase"
        }}>
          AI-Powered Esports Intelligence
        </div>

        <h1 style={{
          fontSize: "clamp(3rem, 10vw, 6rem)",
          fontFamily: "'Barlow Condensed', sans-serif",
          fontWeight: 800,
          lineHeight: 0.9,
          marginBottom: "1.5rem",
          background: "linear-gradient(135deg, #fff 0%, var(--accent) 100%)",
          WebkitBackgroundClip: "text",
          WebkitTextFillColor: "transparent",
        }}>
          PULSE<span style={{ color: "var(--accent2)", WebkitTextFillColor: "var(--accent2)" }}>GG</span>
        </h1>

        <p style={{ color: "var(--muted)", marginBottom: "2.5rem", lineHeight: 1.8 }}>
          Vector-powered draft intelligence. Real-time performance analytics.
          Know your opponent before the match starts.
        </p>

        <div style={{ display: "flex", gap: "1rem", justifyContent: "center", flexWrap: "wrap" }}>
          <Link href="/dashboard" style={{
            background: "var(--accent)",
            color: "#000",
            padding: "0.75rem 2rem",
            textDecoration: "none",
            fontWeight: 700,
            fontFamily: "'Barlow Condensed', sans-serif",
            fontSize: "1.1rem",
            letterSpacing: "0.05em"
          }}>
            OPEN DASHBOARD →
          </Link>
          <Link href="/scout" style={{
            border: "1px solid var(--border)",
            color: "var(--text)",
            padding: "0.75rem 2rem",
            textDecoration: "none",
            fontFamily: "'Barlow Condensed', sans-serif",
            fontSize: "1.1rem",
            letterSpacing: "0.05em"
          }}>
            DRAFT SCOUT
          </Link>
        </div>

        <div style={{
          marginTop: "4rem",
          display: "grid",
          gridTemplateColumns: "repeat(3, 1fr)",
          gap: "1px",
          background: "var(--border)"
        }}>
          {[
            { label: "VECTOR DIMS", value: "768" },
            { label: "FREE TIER", value: "100%" },
            { label: "LATENCY P99", value: "<50ms" },
          ].map((stat) => (
            <div key={stat.label} style={{
              background: "var(--surface)",
              padding: "1.5rem",
              textAlign: "center"
            }}>
              <div style={{
                fontSize: "1.8rem",
                fontFamily: "'Barlow Condensed', sans-serif",
                fontWeight: 700,
                color: "var(--accent)"
              }}>{stat.value}</div>
              <div style={{ fontSize: "10px", letterSpacing: "0.2em", color: "var(--muted)", marginTop: "0.25rem" }}>
                {stat.label}
              </div>
            </div>
          ))}
        </div>
      </div>
    </main>
  );
}
