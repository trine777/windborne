/**
 * 分解数量阶梯计费的前端档位推导（forge_order_loop_spec §13.4）。
 * nail = 分解计划提出的「可独立交付的 SKILL 包」数量；与包内部的
 * hidden_atomic 原子粒度正交。计费按包数阶梯（每 perUnit 个包 = 1 个 500
 * 预留单元，封顶 maxUnits 个单元）。本模块只做纯展示推导，必须与后端
 * DecompUnits（backend/internal/nailforge/domain.go）阶梯逐字一致——
 * 最终计费仍以后端决策为准，前端仅用于实时预览档位。
 */
import type { DecompTier } from "@/lib/api/types";

/**
 * 保留包数 → 计费档位（units / credits / 是否超上限）。
 * units = ceil(count / perUnit)，下限 1、上限 maxUnits；
 * count > perUnit*maxUnits 标记 over_limit（continue 必须先裁剪）。
 */
export function decompTier(
  count: number,
  perUnit: number,
  maxUnits: number,
  unitCredits: number,
): DecompTier {
  const maxPackages = perUnit * maxUnits;
  const units = Math.min(maxUnits, Math.max(1, Math.ceil(count / perUnit)));
  return {
    count,
    units,
    credits: units * unitCredits,
    over_limit: count > maxPackages,
  };
}
