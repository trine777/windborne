/**
 * vitest 全局 setup：act 环境标记 + crypto.randomUUID 兜底（jsdom 版本差异防御）
 * + 内存版 localStorage（Node 23+ 暴露的实验性 webstorage 无 --localstorage-file 会抛
 * SecurityError，且会遮蔽 jsdom 实现——统一覆写为内存实现）。
 */

(globalThis as Record<string, unknown>).IS_REACT_ACT_ENVIRONMENT = true;

class MemStorage implements Storage {
  private m = new Map<string, string>();
  get length(): number {
    return this.m.size;
  }
  clear(): void {
    this.m.clear();
  }
  getItem(key: string): string | null {
    return this.m.has(key) ? this.m.get(key)! : null;
  }
  key(index: number): string | null {
    return [...this.m.keys()][index] ?? null;
  }
  removeItem(key: string): void {
    this.m.delete(key);
  }
  setItem(key: string, value: string): void {
    this.m.set(key, String(value));
  }
}

const sharedStorage = new MemStorage();
for (const target of [globalThis, globalThis.window].filter(Boolean)) {
  Object.defineProperty(target, "localStorage", {
    value: sharedStorage,
    configurable: true,
    writable: true,
  });
}

if (typeof globalThis.crypto === "undefined") {
  (globalThis as Record<string, unknown>).crypto = {};
}
if (typeof globalThis.crypto.randomUUID !== "function") {
  let n = 0;
  Object.defineProperty(globalThis.crypto, "randomUUID", {
    value: () =>
      `00000000-0000-4000-8000-${String(++n).padStart(12, "0")}` as ReturnType<
        Crypto["randomUUID"]
      >,
    configurable: true,
  });
}
