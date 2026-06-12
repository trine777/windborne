import { NextRequest } from "next/server";

const adminBase = process.env.ADMIN_API_BASE ?? "http://admin:8087";

async function proxyAdmin(
  req: NextRequest,
  { params }: { params: Promise<{ path: string[] }> },
) {
  const { path } = await params;
  const url = new URL(req.url);
  const target = new URL(`/admin/${path.join("/")}${url.search}`, adminBase);

  const headers = new Headers();
  const adminToken = req.headers.get("x-admin-token");
  if (adminToken) headers.set("X-Admin-Token", adminToken);
  headers.set("Accept", "application/json");
  const contentType = req.headers.get("content-type");
  if (contentType) headers.set("Content-Type", contentType);

  const init: RequestInit = {
    method: req.method,
    headers,
    cache: "no-store",
  };
  if (req.method !== "GET" && req.method !== "HEAD") {
    init.body = await req.text();
  }

  const res = await fetch(target, init);
  return new Response(res.body, {
    status: res.status,
    headers: {
      "Content-Type": res.headers.get("content-type") ?? "application/json",
      "Cache-Control": "no-store",
    },
  });
}

export const GET = proxyAdmin;
export const POST = proxyAdmin;
