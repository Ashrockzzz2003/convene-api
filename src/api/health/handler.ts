import { type Context } from "elysia";

export const healthHandler = async (c: Context) => {
  c.set.status = 200;
  return { message: "ok" };
};
