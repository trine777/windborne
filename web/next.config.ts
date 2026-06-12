import type { NextConfig } from "next";

/**
 * dev 代理（FRONTEND_TECH_DESIGN §3/§8）：
 * - 生产为同源部署（SECURITY_DESIGN S5），NEXT_PUBLIC_API_BASE 留空，无 rewrites，由 front-proxy 分流。
 * - dev 填 NEXT_PUBLIC_API_BASE=http://localhost:8080，下列 rewrites 把 /v1|/me|/webhooks 代理到 gateway。
 * - /me/* 与页面路由（/me、/me/wallet…）同路径：API 请求由 apiFetch 显式携带
 *   `Accept: application/json`，rewrite 以该头分流；浏览器导航（Accept: text/html）落到页面。
 */
const apiBase = process.env.NEXT_PUBLIC_API_BASE;

const acceptJson = [
  { type: "header" as const, key: "accept", value: ".*application/json.*" },
];

const nextConfig: NextConfig = {
  output: "standalone",
  async rewrites() {
    if (!apiBase) {
      return [];
    }
    return {
      beforeFiles: [
        { source: "/v1/:path*", destination: `${apiBase}/v1/:path*` },
        { source: "/webhooks/:path*", destination: `${apiBase}/webhooks/:path*` },
        {
          source: "/me/:path*",
          has: acceptJson,
          destination: `${apiBase}/me/:path*`,
        },
      ],
      afterFiles: [],
      fallback: [],
    };
  },
};

export default nextConfig;
