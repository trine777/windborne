"use client";

import { useEffect, useMemo, useState } from "react";
import {
  AlertTriangle,
  CheckCircle2,
  CircleDollarSign,
  ClipboardList,
  KeyRound,
  Loader2,
  RefreshCw,
  ShieldCheck,
} from "lucide-react";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";
import { Chip, type ChipTone } from "@/components/ui/Chip";
import { useT } from "@/lib/i18n/provider";

type FeedbackStatus = "new" | "triaged" | "resolved";

interface Feedback {
  id: string;
  account_id: string;
  category: string;
  content: string;
  contact?: string;
  status: FeedbackStatus;
  admin_note?: string;
  created_at: string;
  updated_at: string;
}

interface PageResponse<T> {
  items: T[];
  cursor?: string;
}

interface LLMKey {
  idx: number;
  hash: string;
  tail4: string;
  inflight?: number;
  requests_1h?: Record<string, number>;
  last_error_code?: string;
}

interface LLMKeysResponse {
  base_url: string;
  model: string;
  max_inflight_per_key: number;
  keys: LLMKey[];
  prometheus_ok: boolean;
}

interface PromSample {
  labels?: Record<string, string>;
  value: number;
}

interface OverviewItem {
  name: string;
  query: string;
  samples?: PromSample[];
  error?: string;
}

interface OverviewResponse {
  prometheus_ok: boolean;
  groups: Record<string, OverviewItem[]>;
}

interface MaterialRequest {
  id: string;
  domain: string;
  gap_key: string;
  gap_label: string;
  detail?: string;
  status: "open" | "fulfilled" | "dismissed";
  seen_count: number;
  last_forge_id?: string;
  fulfilled_by?: string;
  created_at: string;
  updated_at: string;
}

const tokenKey = "windborne_admin_token";

const statusTone: Record<string, ChipTone> = {
  new: "warning",
  triaged: "info",
  resolved: "success",
  open: "warning",
  fulfilled: "success",
  dismissed: "neutral",
};

function shortID(id: string) {
  return id.length > 12 ? `${id.slice(0, 8)}…${id.slice(-4)}` : id;
}

function fmtTime(value?: string) {
  if (!value) return "—";
  return new Intl.DateTimeFormat("zh-CN", {
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(value));
}

async function adminFetch<T>(
  path: string,
  token: string,
  init: RequestInit = {},
): Promise<T> {
  const res = await fetch(path, {
    ...init,
    headers: {
      Accept: "application/json",
      "Content-Type": "application/json",
      "X-Admin-Token": token,
      ...(init.headers ?? {}),
    },
  });
  if (!res.ok) {
    let message = `HTTP ${res.status}`;
    try {
      const body = (await res.json()) as { error?: { message?: string } };
      message = body.error?.message ?? message;
    } catch {
      // keep synthesized message
    }
    throw new Error(message);
  }
  return (await res.json()) as T;
}

export default function OpsPage() {
  const t = useT();
  const [token, setToken] = useState("");
  const [draftToken, setDraftToken] = useState("");
  const [feedback, setFeedback] = useState<Feedback[]>([]);
  const [keys, setKeys] = useState<LLMKeysResponse | null>(null);
  const [overview, setOverview] = useState<OverviewResponse | null>(null);
  const [materials, setMaterials] = useState<MaterialRequest[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [note, setNote] = useState("");

  useEffect(() => {
    const saved = window.sessionStorage.getItem(tokenKey) ?? "";
    setToken(saved);
    setDraftToken(saved);
  }, []);

  const stats = useMemo(() => {
    const openFeedback = feedback.filter((f) => f.status !== "resolved").length;
    const keyErrors = keys?.keys.filter((k) => k.last_error_code).length ?? 0;
    const openMaterials = materials.filter((m) => m.status === "open").length;
    const cost = firstValue(overview, "forge", "deepseek_cost_usd_24h");
    return { openFeedback, keyErrors, openMaterials, cost };
  }, [feedback, keys, materials, overview]);

  async function refresh(nextToken = token) {
    if (!nextToken) return;
    setLoading(true);
    setError(null);
    try {
      const [fb, llm, ov, mr] = await Promise.all([
        adminFetch<PageResponse<Feedback>>("/admin/feedback?limit=12", nextToken),
        adminFetch<LLMKeysResponse>("/admin/llm/keys", nextToken),
        adminFetch<OverviewResponse>("/admin/overview", nextToken),
        adminFetch<{ items: MaterialRequest[] }>(
          "/admin/material-requests?status=open&limit=12",
          nextToken,
        ),
      ]);
      setFeedback(fb.items ?? []);
      setKeys(llm);
      setOverview(ov);
      setMaterials(mr.items ?? []);
    } catch (e) {
      setError(e instanceof Error ? e.message : "unknown error");
    } finally {
      setLoading(false);
    }
  }

  function saveToken() {
    const clean = draftToken.trim();
    window.sessionStorage.setItem(tokenKey, clean);
    setToken(clean);
    void refresh(clean);
  }

  async function moveFeedback(id: string, status: FeedbackStatus) {
    setError(null);
    try {
      const updated = await adminFetch<Feedback>(`/admin/feedback/${id}/status`, token, {
        method: "POST",
        body: JSON.stringify({ status, note }),
      });
      setFeedback((items) => items.map((f) => (f.id === id ? updated : f)));
    } catch (e) {
      setError(e instanceof Error ? e.message : "unknown error");
    }
  }

  return (
    <main className="min-h-screen bg-[var(--ws-paper)]">
      <header className="border-b border-[var(--ws-line)]">
        <div className="mx-auto flex max-w-[1280px] flex-col gap-4 px-4 py-5 md:flex-row md:items-center md:justify-between md:px-8">
          <div>
            <p className="text-xs uppercase tracking-[0.14em] text-[var(--ws-ink-faint)]">
              windborne ops
            </p>
            <h1 className="mt-1 text-2xl">{t("misc.opsTitle")}</h1>
          </div>
          <div className="flex w-full flex-col gap-2 md:w-auto md:min-w-[420px] md:flex-row">
            <input
              className="ws-input h-10 md:flex-1"
              type="password"
              value={draftToken}
              onChange={(e) => setDraftToken(e.target.value)}
              placeholder="ADMIN_TOKEN"
            />
            <Button variant="primary" onClick={saveToken}>
              <ShieldCheck size={16} />
              {t("misc.opsConnect")}
            </Button>
            <Button onClick={() => refresh()} disabled={!token || loading}>
              {loading ? <Loader2 size={16} className="animate-spin" /> : <RefreshCw size={16} />}
              {t("misc.opsRefresh")}
            </Button>
          </div>
        </div>
      </header>

      <div className="mx-auto max-w-[1280px] px-4 py-6 md:px-8">
        {error ? (
          <div className="mb-4 flex items-center gap-2 border border-[var(--ws-error)] bg-[var(--ws-paper-2)] px-3 py-2 text-sm text-[var(--ws-error)]">
            <AlertTriangle size={16} />
            {error}
          </div>
        ) : null}

        <section className="grid gap-3 md:grid-cols-4">
          <MetricCard icon={<ClipboardList size={18} />} label={t("misc.opsMetricOpenFeedback")} value={stats.openFeedback} />
          <MetricCard icon={<KeyRound size={18} />} label={t("misc.opsMetricKeyErrors")} value={stats.keyErrors} />
          <MetricCard icon={<AlertTriangle size={18} />} label={t("misc.opsMetricOpenMaterials")} value={stats.openMaterials} />
          <MetricCard
            icon={<CircleDollarSign size={18} />}
            label={t("misc.opsMetricLlmCost")}
            value={stats.cost == null ? "—" : `$${stats.cost.toFixed(3)}`}
          />
        </section>

        <section className="mt-6 grid gap-4 xl:grid-cols-[1.25fr_0.85fr]">
          <FeedbackPanel
            items={feedback}
            note={note}
            setNote={setNote}
            moveFeedback={moveFeedback}
          />
          <KeyPoolPanel data={keys} />
        </section>

        <section className="mt-4 grid gap-4 xl:grid-cols-[1fr_1fr]">
          <MaterialsPanel items={materials} />
          <OverviewPanel data={overview} />
        </section>
      </div>
    </main>
  );
}

function MetricCard({
  icon,
  label,
  value,
}: {
  icon: React.ReactNode;
  label: string;
  value: string | number;
}) {
  return (
    <Card className="p-3">
      <div className="flex items-center justify-between text-[var(--ws-ink-soft)]">
        {icon}
        <span className="text-xs">{label}</span>
      </div>
      <div className="mt-3 font-mono text-2xl text-[var(--ws-navy)]">{value}</div>
    </Card>
  );
}

function FeedbackPanel({
  items,
  note,
  setNote,
  moveFeedback,
}: {
  items: Feedback[];
  note: string;
  setNote: (v: string) => void;
  moveFeedback: (id: string, status: FeedbackStatus) => void;
}) {
  const t = useT();
  return (
    <Card className="p-0">
      <PanelHeader title={t("misc.opsFeedbackTitle")} subtitle={t("misc.opsFeedbackSubtitle")} />
      <div className="border-b border-[var(--ws-line)] p-3">
        <input
          className="ws-input"
          value={note}
          onChange={(e) => setNote(e.target.value)}
          placeholder={t("misc.opsFeedbackNotePlaceholder")}
        />
      </div>
      <div className="divide-y divide-[var(--ws-line)]">
        {items.length === 0 ? <EmptyLine text={t("misc.opsFeedbackEmpty")} /> : null}
        {items.map((f) => (
          <article key={f.id} className="grid gap-3 p-3 md:grid-cols-[1fr_auto]">
            <div>
              <div className="flex flex-wrap items-center gap-2">
                <Chip tone={statusTone[f.status]}>{f.status}</Chip>
                <span className="font-mono text-xs text-[var(--ws-ink-faint)]">
                  {shortID(f.id)}
                </span>
                <span className="text-xs text-[var(--ws-ink-faint)]">
                  {f.category} · {fmtTime(f.created_at)}
                </span>
              </div>
              <p className="mt-2 text-sm text-[var(--ws-ink)]">{f.content}</p>
              {f.contact || f.admin_note ? (
                <p className="mt-2 text-xs text-[var(--ws-ink-soft)]">
                  {f.contact ? `contact: ${f.contact}` : ""}
                  {f.contact && f.admin_note ? " · " : ""}
                  {f.admin_note ? `note: ${f.admin_note}` : ""}
                </p>
              ) : null}
            </div>
            <div className="flex gap-2 md:items-start">
              {f.status === "new" ? (
                <Button className="h-8 px-3" onClick={() => moveFeedback(f.id, "triaged")}>
                  triage
                </Button>
              ) : null}
              {f.status !== "resolved" ? (
                <Button
                  className="h-8 px-3"
                  variant="wind"
                  onClick={() => moveFeedback(f.id, "resolved")}
                >
                  resolve
                </Button>
              ) : (
                <Button className="h-8 px-3" onClick={() => moveFeedback(f.id, "triaged")}>
                  reopen
                </Button>
              )}
            </div>
          </article>
        ))}
      </div>
    </Card>
  );
}

function KeyPoolPanel({ data }: { data: LLMKeysResponse | null }) {
  const t = useT();
  return (
    <Card className="p-0">
      <PanelHeader
        title={t("misc.opsKeyPoolTitle")}
        subtitle={data ? `${data.model} · max ${data.max_inflight_per_key}/key` : t("misc.opsKeyPoolSubtitle")}
        right={<Chip tone={data?.prometheus_ok ? "success" : "warning"}>{data?.prometheus_ok ? t("misc.opsKeyPoolMetrics") : t("misc.opsKeyPoolDegraded")}</Chip>}
      />
      <div className="divide-y divide-[var(--ws-line)]">
        {!data ? <EmptyLine text={t("misc.opsKeyPoolNotConnected")} /> : null}
        {data?.keys.map((k) => (
          <div key={`${k.idx}-${k.hash}`} className="grid gap-2 p-3">
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2">
                <span className="font-mono text-sm">#{k.idx}</span>
                <span className="font-mono text-xs text-[var(--ws-ink-faint)]">
                  {k.hash} · ****{k.tail4}
                </span>
              </div>
              <Chip tone={k.last_error_code ? "error" : "success"}>
                {k.last_error_code ?? "ok"}
              </Chip>
            </div>
            <div className="grid grid-cols-4 gap-2 text-xs text-[var(--ws-ink-soft)]">
              <span>inflight {k.inflight ?? 0}</span>
              <span>ok {requestCount(k, "ok") + requestCount(k, "200")}</span>
              <span>429 {requestCount(k, "429")}</span>
              <span>401/402 {requestCount(k, "401") + requestCount(k, "402")}</span>
            </div>
          </div>
        ))}
      </div>
    </Card>
  );
}

function MaterialsPanel({ items }: { items: MaterialRequest[] }) {
  const t = useT();
  return (
    <Card className="p-0">
      <PanelHeader title={t("misc.opsMaterialsTitle")} subtitle={t("misc.opsMaterialsSubtitle")} />
      <div className="divide-y divide-[var(--ws-line)]">
        {items.length === 0 ? <EmptyLine text={t("misc.opsMaterialsEmpty")} /> : null}
        {items.map((m) => (
          <div key={m.id} className="p-3">
            <div className="flex items-center justify-between gap-3">
              <div className="min-w-0">
                <p className="truncate text-sm font-medium text-[var(--ws-ink)]">
                  {m.gap_label}
                </p>
                <p className="mt-1 text-xs text-[var(--ws-ink-faint)]">
                  {m.domain} · seen {m.seen_count} · {fmtTime(m.updated_at)}
                </p>
              </div>
              <Chip tone={statusTone[m.status]}>{m.status}</Chip>
            </div>
            {m.detail ? (
              <p className="mt-2 line-clamp-2 text-xs text-[var(--ws-ink-soft)]">
                {m.detail}
              </p>
            ) : null}
          </div>
        ))}
      </div>
    </Card>
  );
}

function OverviewPanel({ data }: { data: OverviewResponse | null }) {
  const t = useT();
  const rows = [
    [t("misc.opsOverviewRowServicesUp"), firstValue(data, "services", "up")],
    [t("misc.opsOverviewRow5xx"), firstValue(data, "http", "error_rate_5xx_15m")],
    [t("misc.opsOverviewRowOrders24h"), firstValue(data, "business", "orders_placed_24h")],
    [t("misc.opsOverviewRowPaid24h"), firstValue(data, "business", "orders_paid_24h")],
    [t("misc.opsOverviewRowFulfilled24h"), firstValue(data, "business", "orders_fulfilled_24h")],
    [t("misc.opsOverviewRowKeySwitch1h"), firstValue(data, "llm_relay", "key_switches_1h")],
  ] as const;
  return (
    <Card className="p-0">
      <PanelHeader
        title={t("misc.opsOverviewTitle")}
        subtitle={t("misc.opsOverviewSubtitle")}
        right={<Chip tone={data?.prometheus_ok ? "success" : "warning"}>{data?.prometheus_ok ? t("misc.opsOverviewPrometheus") : t("misc.opsOverviewDegraded")}</Chip>}
      />
      <div className="grid grid-cols-2 divide-x divide-y divide-[var(--ws-line)] md:grid-cols-3">
        {rows.map(([label, value]) => (
          <div key={label} className="p-3">
            <p className="text-xs text-[var(--ws-ink-faint)]">{label}</p>
            <p className="mt-2 font-mono text-lg text-[var(--ws-navy)]">
              {value == null ? "—" : value.toFixed(value < 10 ? 2 : 0)}
            </p>
          </div>
        ))}
      </div>
    </Card>
  );
}

function PanelHeader({
  title,
  subtitle,
  right,
}: {
  title: string;
  subtitle: string;
  right?: React.ReactNode;
}) {
  return (
    <div className="flex items-center justify-between gap-4 border-b border-[var(--ws-line)] p-3">
      <div>
        <h2 className="text-base">{title}</h2>
        <p className="mt-0.5 text-xs text-[var(--ws-ink-faint)]">{subtitle}</p>
      </div>
      {right}
    </div>
  );
}

function EmptyLine({ text }: { text: string }) {
  return (
    <div className="flex items-center gap-2 p-4 text-sm text-[var(--ws-ink-faint)]">
      <CheckCircle2 size={16} />
      {text}
    </div>
  );
}

function requestCount(key: LLMKey, code: string) {
  return key.requests_1h?.[code] ?? 0;
}

function firstValue(
  overview: OverviewResponse | null,
  group: string,
  name: string,
): number | null {
  const item = overview?.groups?.[group]?.find((i) => i.name === name);
  return item?.samples?.[0]?.value ?? null;
}
