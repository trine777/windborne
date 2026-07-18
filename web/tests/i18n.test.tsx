import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { LanguageSwitcher } from "@/components/LanguageSwitcher";
import {
  defaultLocale,
  dir,
  locales,
  normalizeLocale,
} from "@/lib/i18n/config";
import { ar, en, zh } from "@/lib/i18n/dictionaries";
import { LocaleProvider } from "@/lib/i18n/provider";
import { translate, translateDocument } from "@/lib/i18n/translate";
import { loginSchema } from "@/lib/auth/schemas";

const { refreshMock } = vi.hoisted(() => ({ refreshMock: vi.fn() }));
vi.mock("next/navigation", () => ({
  useRouter: () => ({ refresh: refreshMock }),
}));

function flatten(
  value: unknown,
  prefix = "",
  result: Record<string, string> = {},
): Record<string, string> {
  for (const [key, child] of Object.entries(value as Record<string, unknown>)) {
    const path = prefix ? `${prefix}.${key}` : key;
    if (typeof child === "string") result[path] = child;
    else flatten(child, path, result);
  }
  return result;
}

function placeholders(value: string): string[] {
  return [...value.matchAll(/\{([A-Za-z0-9_]+)\}/g)]
    .map((match) => match[1])
    .sort();
}

describe("三语配置", () => {
  afterEach(() => {
    cleanup();
    refreshMock.mockClear();
  });

  it("按中文、阿拉伯语、英语排序，并以中文为默认语言", () => {
    expect(locales).toEqual(["zh", "ar", "en"]);
    expect(defaultLocale).toBe("zh");
    expect(normalizeLocale("zh")).toBe("zh");
    expect(normalizeLocale("ar")).toBe("ar");
    expect(normalizeLocale("en")).toBe("en");
    expect(normalizeLocale("unknown")).toBe("zh");
    expect(dir("zh")).toBe("ltr");
    expect(dir("ar")).toBe("rtl");
    expect(dir("en")).toBe("ltr");
  });

  it("三套词典的键与插值占位符保持一致", () => {
    const dictionaries = { zh: flatten(zh), ar: flatten(ar), en: flatten(en) };
    const canonicalKeys = Object.keys(dictionaries.en).sort();
    const placeholderMismatches: string[] = [];

    for (const [locale, dictionary] of Object.entries(dictionaries)) {
      expect(Object.keys(dictionary).sort(), `${locale} dictionary keys`).toEqual(
        canonicalKeys,
      );
      for (const key of canonicalKeys) {
        const actual = placeholders(dictionary[key]);
        const expected = placeholders(dictionaries.en[key]);
        if (actual.join(",") !== expected.join(",")) {
          placeholderMismatches.push(
            `${locale}:${key} expected {${expected.join(",")}} got {${actual.join(",")}}`,
          );
        }
      }
    }
    expect(placeholderMismatches).toEqual([]);
  });

  it("语言选择器展示固定顺序并同步 lang、dir 与 cookie", () => {
    render(
      <LocaleProvider initialLocale="zh">
        <LanguageSwitcher />
      </LocaleProvider>,
    );

    const select = screen.getByRole("combobox", {
      name: "语言 / اللغة / Language",
    }) as HTMLSelectElement;
    expect([...select.options].map((option) => option.text)).toEqual([
      "中文",
      "العربية",
      "English",
    ]);

    fireEvent.change(select, { target: { value: "ar" } });
    expect(document.documentElement.lang).toBe("ar");
    expect(document.documentElement.dir).toBe("rtl");
    expect(document.cookie).toContain("locale=ar");
    expect(refreshMock).toHaveBeenCalledOnce();
  });

  it("数字插值按当前语言格式化", () => {
    expect(translate("zh", "me.walletFreeForge", { n: 12 })).toContain("12");
    expect(translate("en", "me.walletFreeForge", { n: 12 })).toContain("12");
    expect(translate("ar", "me.walletFreeForge", { n: 12 })).toContain("١٢");
  });

  it("认证校验与 Provider 外错误均按当前语言取词", () => {
    const result = loginSchema.safeParse({ provider_uid: "", password: "" });
    expect(result.success).toBe(false);
    const key = result.error?.issues[0]?.message ?? "";
    expect(key).toBe("auth.validationAccountRequired");
    expect(translate("en", key)).toBe(en.auth.validationAccountRequired);
    expect(translate("ar", key)).toBe(ar.auth.validationAccountRequired);

    document.documentElement.lang = "ar";
    expect(translateDocument("errors.AccountSuspended")).toBe(
      ar.errors.AccountSuspended,
    );
  });
});
