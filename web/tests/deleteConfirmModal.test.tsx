/**
 * DeleteConfirmModal「输入删除确认」摩擦设计 + 软删端点（决策1/2）。
 * - 确认按钮在 input ≠「删除」时禁用，精确等于「删除」后启用、可触发 onConfirm。
 * - deleteSkill / removeLibraryAsset 命中正确端点（DELETE，204→void），并从内存 store 移除。
 */
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";
import {
  cleanup,
  fireEvent,
  screen,
} from "@testing-library/react";
import { setupServer } from "msw/node";
import { DeleteConfirmModal } from "@/components/ui/DeleteConfirmModal";
import { en } from "@/lib/i18n/dictionaries";
import { renderL } from "./i18nRender";
import { handlers } from "@/mocks/handlers";
import { resetScenario } from "@/mocks/scenarios";
import { useAuthStore } from "@/lib/auth/store";
import { deleteSkill, listSkills } from "@/lib/api/endpoints/skills";
import { removeLibraryAsset, listLibrary } from "@/lib/api/endpoints/assets";

describe("DeleteConfirmModal 输入删除确认", () => {
  afterEach(() => cleanup());

  it("input 非「删除」时确认按钮禁用，等于「删除」后可确认", () => {
    const onConfirm = vi.fn();
    renderL(
      <DeleteConfirmModal
        title="删除技能"
        itemLabel="解析器"
        onConfirm={onConfirm}
        onClose={() => {}}
      />,
    );

    // 确认按钮文案来自字典（deleteConfirmButton = "Confirm delete"）
    const confirm = screen.getByRole("button", {
      name: en.misc.deleteConfirmButton,
    }) as HTMLButtonElement;
    // 初始空输入 → 禁用
    expect(confirm.disabled).toBe(true);

    // 输入框 aria-label 来自字典；confirmWord 默认仍是中文「删除」
    const input = screen.getByLabelText(
      en.misc.deleteConfirmTypeAria.replace("{word}", "删除"),
    );
    // 错字 → 仍禁用
    fireEvent.change(input, { target: { value: "删" } });
    expect(confirm.disabled).toBe(true);
    fireEvent.change(input, { target: { value: "删除技能" } });
    expect(confirm.disabled).toBe(true);

    // 精确「删除」（含前后空格 trim 后相等）→ 启用
    fireEvent.change(input, { target: { value: " 删除 " } });
    expect(confirm.disabled).toBe(false);

    fireEvent.click(confirm);
    expect(onConfirm).toHaveBeenCalledTimes(1);
  });

  it("input 非「删除」时点击确认不触发 onConfirm（提交也被门禁拦住）", () => {
    const onConfirm = vi.fn();
    renderL(
      <DeleteConfirmModal
        title="删除技能"
        itemLabel="解析器"
        onConfirm={onConfirm}
        onClose={() => {}}
      />,
    );
    const input = screen.getByLabelText(
      en.misc.deleteConfirmTypeAria.replace("{word}", "删除"),
    );
    fireEvent.change(input, { target: { value: "xxx" } });
    // 直接提交表单（回车）也不应触发
    fireEvent.submit(input.closest("form")!);
    expect(onConfirm).not.toHaveBeenCalled();
  });

  it("付费资产 warning 文案展示", () => {
    // warning 是调用方传入的 prop（非被翻译 UI 文案），原样渲染，保持中文断言。
    renderL(
      <DeleteConfirmModal
        title="从资产库移除"
        itemLabel="成套钉装文件包"
        warning="这是你购买的资产，移除后权益仍保留，日后可由站主恢复显示。"
        onConfirm={() => {}}
        onClose={() => {}}
      />,
    );
    expect(screen.getByText(/移除后权益仍保留/)).toBeTruthy();
  });
});

const server = setupServer(...handlers);

describe("软删端点命中正确路径（决策1/2）", () => {
  beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
  afterEach(() => {
    server.resetHandlers();
    resetScenario(); // 场景 + 内存 store 全复位
  });
  afterAll(() => server.close());

  // authGuard 仅认 `Bearer mock_jwt_*`；apiFetch 从 auth store 读 access 注入。
  useAuthStore.setState({ access: "mock_jwt_test" });

  it("deleteSkill 调用 DELETE /me/skills/:id 并从列表隐藏", async () => {
    const before = await listSkills();
    expect(before.items.length).toBeGreaterThan(0);
    const target = before.items[0];

    await expect(deleteSkill(target.id)).resolves.toBeUndefined();

    const after = await listSkills();
    expect(after.items.some((s) => s.id === target.id)).toBe(false);
  });

  it("removeLibraryAsset 调用 DELETE /me/library/detail?asset_ref= 并从列表隐藏", async () => {
    const before = await listLibrary();
    expect(before.items.length).toBeGreaterThan(0);
    const target = before.items[0];

    await expect(removeLibraryAsset(target.asset_ref)).resolves.toBeUndefined();

    const after = await listLibrary();
    expect(after.items.some((i) => i.asset_ref === target.asset_ref)).toBe(false);
  });
});
