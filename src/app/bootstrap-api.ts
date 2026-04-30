import { Elysia } from "elysia";
import { BunAdapter } from "elysia/adapter/bun";
import { healthRouter } from "@/api/health";
import { createBullBoardPlugin } from "@/plugins/bull-board";

export const createApi = async () => {
  const app = new Elysia({
    prefix: "/api/v1",
    aot: true,
    adapter: BunAdapter,
    precompile: true,
    strictPath: false,
  })
    .use(await createBullBoardPlugin())
    .use(healthRouter);

  return app;
};
