import { Elysia } from "elysia";
import { BunAdapter } from "elysia/adapter/bun";
import { healthRouter } from "../api/health";

export const createApi = () => {
  return new Elysia({
    prefix: "/api/v1",
    aot: true,
    adapter: BunAdapter,
    precompile: true,
    strictPath: false,
  }).use(healthRouter);
};
