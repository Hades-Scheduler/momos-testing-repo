import { useCallback, useEffect, useState } from "react";

interface RequestInfo {
  clientIP: string;
  remoteAddr: string;
  forwardedFor?: string;
  method: string;
  path: string;
  protocol: string;
  host: string;
  scheme: string;
  userAgent: string;
  language?: string;
  referer?: string;
  tls: boolean;
  headers: Record<string, string[]>;
  timestamp: string;
}

export function App() {
  const [info, setInfo] = useState<RequestInfo | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await fetch("/api/request-info", {
        headers: { Accept: "application/json" },
      });
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      setInfo((await res.json()) as RequestInfo);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Request failed");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  return (
    <main className="page">
      <header className="header">
        <h1>What&apos;s my request?</h1>
        <p className="subtitle">
          Details the server sees about your connection.
        </p>
      </header>

      {loading && <p className="status">Loading…</p>}
      {error && <p className="status error">Could not load request info: {error}</p>}

      {info && (
        <>
          <section className="ip-card">
            <span className="ip-label">Your IP address</span>
            <span className="ip-value">{info.clientIP}</span>
          </section>

          <section className="grid">
            <Field label="Method" value={info.method} />
            <Field label="Path" value={info.path} />
            <Field label="Protocol" value={info.protocol} />
            <Field label="Scheme" value={info.scheme} />
            <Field label="Host" value={info.host} />
            <Field label="TLS" value={info.tls ? "yes" : "no"} />
            <Field label="Remote addr" value={info.remoteAddr} />
            {info.forwardedFor && (
              <Field label="X-Forwarded-For" value={info.forwardedFor} />
            )}
            {info.language && <Field label="Language" value={info.language} />}
            {info.referer && <Field label="Referer" value={info.referer} />}
            <Field label="User agent" value={info.userAgent} full />
          </section>

          <section className="headers">
            <h2>Request headers</h2>
            <table>
              <tbody>
                {Object.entries(info.headers)
                  .sort(([a], [b]) => a.localeCompare(b))
                  .map(([name, values]) => (
                    <tr key={name}>
                      <th>{name}</th>
                      <td>{values.join(", ")}</td>
                    </tr>
                  ))}
              </tbody>
            </table>
          </section>

          <footer className="footer">
            <span>Served {info.timestamp}</span>
            <button onClick={() => void load()}>Refresh</button>
          </footer>
        </>
      )}
    </main>
  );
}

function Field({
  label,
  value,
  full,
}: {
  label: string;
  value: string;
  full?: boolean;
}) {
  return (
    <div className={full ? "field field-full" : "field"}>
      <span className="field-label">{label}</span>
      <span className="field-value">{value}</span>
    </div>
  );
}
