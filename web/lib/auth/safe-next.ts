const CONTROL_CHAR = /[\u0000-\u001f\u007f]/;

/**
 * Accept only an application-local path for post-auth navigation. Next's
 * router executes javascript: URLs, so query-string input must never reach it
 * without this closed check.
 */
export function safeNext(value: string | null | undefined, fallback = "/forge"): string {
  if (!value || CONTROL_CHAR.test(value) || value.includes("\\")) return fallback;

  let decoded = value;
  try {
    // Decode twice to catch encoded protocol-relative/backslash payloads.
    decoded = decodeURIComponent(decoded);
    decoded = decodeURIComponent(decoded);
  } catch {
    return fallback;
  }
  if (
    CONTROL_CHAR.test(decoded) ||
    decoded.includes("\\") ||
    !decoded.startsWith("/") ||
    decoded.startsWith("//")
  ) {
    return fallback;
  }

  try {
    const base = new URL("https://windborne.invalid");
    const resolved = new URL(value, base);
    if (resolved.origin !== base.origin) return fallback;
    return `${resolved.pathname}${resolved.search}${resolved.hash}`;
  } catch {
    return fallback;
  }
}
