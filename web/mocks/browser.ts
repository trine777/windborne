/**
 * MSW worker 启动（ACCEPTANCE D3）：仅 NEXT_PUBLIC_MOCK=1 时由 app/providers.tsx
 * 条件动态 import 本模块——生产构建（env 未置 1）该分支为死代码，msw 零引入。
 */
import { setupWorker } from "msw/browser";
import { handlers } from "./handlers";
import {
  exposeMockControl,
  initScenariosFromEnvironment,
} from "./scenarios";

export const worker = setupWorker(...handlers);

export async function startWorker(): Promise<void> {
  initScenariosFromEnvironment(); // localStorage["wb_mock"] + ?mock= 开关
  exposeMockControl(); // window.__wbMock 编程接口
  await worker.start({
    onUnhandledRequest: "bypass", // next 静态资源/HMR 直放
    serviceWorker: { url: "/mockServiceWorker.js" },
    quiet: false,
  });
}
