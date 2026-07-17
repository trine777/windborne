/**
 * ✅R2-4：StepLog 步骤流水渲染（INTERACTION §2.3 步骤流升级）。
 * - ok/error 行：状态符 + 中文 label + 时戳 + 步间耗时（created_at 为首步基准）
 * - 进行中：wire started 末行升级 live；wire 未给则按 activeNodeIndex 合成
 * - 终态总计时静止「共 mm:ss」；未知 node/phase 行跳过（M7）；空数据返回 null
 */
import { describe, expect, it } from "vitest";
import { screen } from "@testing-library/react";
import { StepLog } from "@/components/forge/StepLog";
import type { ForgeJob } from "@/lib/api/types";
import { en } from "@/lib/i18n/dictionaries";
import { renderL } from "./i18nRender";

const T0 = "2026-06-12T06:00:00Z";
const at = (sec: number) =>
  new Date(Date.parse(T0) + sec * 1000).toISOString();

describe("R2-4 StepLog 步骤流水", () => {
  it("done 终态：✓ 行 + 步间耗时 + 总计时静止", () => {
    const job: ForgeJob = {
      id: "j1",
      status: "done",
      created_at: T0,
      steps: [
        { node: "wind", state: "ok", at: at(42) },
        { node: "fire", state: "ok", at: at(42 + 192) },
      ],
    };
    const { container } = renderL(<StepLog job={job} />);
    const text = container.textContent ?? "";
    expect(text).toContain(en.forge.stepWindLabel + en.forge.stepStateOk);
    expect(text).toContain(en.forge.stepFireLabel + en.forge.stepStateOk);
    expect(screen.getByText("42s")).toBeTruthy();
    expect(screen.getByText("3m12s")).toBeTruthy();
    // 总计时 = 末步 - created_at = 234s → 03:54（静止「共」=Total）
    expect(text).toContain(en.forge.stepLogTotalTerminal + "03:54");
  });

  it("进行中（wire 无 started 行）：合成 live 行 = 节点 activeText", () => {
    const job: ForgeJob = {
      id: "j2",
      status: "forging",
      phase: "auditing",
      created_at: T0,
      steps: [{ node: "wind", state: "ok", at: at(30) }],
    };
    renderL(<StepLog job={job} />);
    // 合成 live 行 = audit 节点 activeText（nodeAuditActive = "Quality review"）
    expect(screen.getByText(en.forge.nodeAuditActive)).toBeTruthy();
    // 头部进行中总计时前缀（stepLogTotalRunning = "Elapsed "）
    expect(
      screen.getByText((c) => c.includes(en.forge.stepLogTotalRunning.trim())),
    ).toBeTruthy();
  });

  it("wire started 末行升级 live，不重复合成；error 行 ✕", () => {
    const job: ForgeJob = {
      id: "j3",
      status: "forging",
      phase: "forging",
      created_at: T0,
      steps: [
        { node: "wind", state: "ok", at: at(10) },
        { node: "fire", state: "started", at: at(12) },
      ],
    };
    const { container } = renderL(<StepLog job={job} />);
    const items = container.querySelectorAll("li");
    expect(items).toHaveLength(2); // ✓解析 + ●锻造中（无第三合成行）

    const failed: ForgeJob = {
      id: "j4",
      status: "failed",
      created_at: T0,
      steps: [{ node: "earth", state: "error", at: at(60) }],
    };
    const r2 = renderL(<StepLog job={failed} />);
    expect(r2.getByText("✕")).toBeTruthy();
  });

  it("逐节点独立标签 + 简述：wind/materials/confirm 不再坍缩成同一句「解析」", () => {
    // 站主线上反馈：clarifying 阶段的 wind/materials/confirm 三步以前都显示
    // 「解析，完成」；现在每个节点各有独立中文标签与简述。
    const job: ForgeJob = {
      id: "j7",
      status: "done",
      created_at: T0,
      steps: [
        { node: "wind", phase: "clarifying", state: "ok", at: at(5) },
        { node: "materials", phase: "clarifying", state: "ok", at: at(9) },
        { node: "confirm", phase: "clarifying", state: "ok", at: at(14) },
        { node: "fire", phase: "forging", state: "ok", at: at(60) },
        { node: "earth", phase: "auditing", state: "ok", at: at(90) },
        { node: "engrave", phase: "forging", state: "ok", at: at(95) },
        { node: "water", phase: "documenting", state: "ok", at: at(110) },
      ],
    };
    const { container } = renderL(<StepLog job={job} />);
    const labels = Array.from(container.querySelectorAll("li")).map(
      (li) => li.querySelector("span.truncate")?.textContent ?? "",
    );
    // span.truncate = t(label) + sr-only t("forge.stepStateOk")
    const ok = en.forge.stepStateOk;
    expect(labels).toEqual([
      en.forge.stepWindLabel + ok,
      en.forge.stepMaterialsLabel + ok,
      en.forge.stepConfirmLabel + ok,
      en.forge.stepFireLabel + ok,
      en.forge.stepEarthLabel + ok,
      en.forge.stepEngraveLabel + ok,
      en.forge.stepWaterLabel + ok,
    ]);
    // 简述同行可见（取原料一句为例）
    expect(screen.getByText(en.forge.stepMaterialsBrief)).toBeTruthy();
  });

  it("未知 node/phase 跳过（M7）；steps 空且无 created_at → null", () => {
    const job: ForgeJob = {
      id: "j5",
      status: "done",
      created_at: T0,
      steps: [
        { node: "mystery_future_node", state: "ok", at: at(5) },
        { node: "water", state: "ok", at: at(9) },
      ],
    };
    const { container } = renderL(<StepLog job={job} />);
    expect(container.querySelectorAll("li")).toHaveLength(1);

    const empty: ForgeJob = { id: "j6", status: "done", steps: [] };
    const r2 = renderL(<StepLog job={empty} />);
    expect(r2.container.firstChild).toBeNull();
  });
});
