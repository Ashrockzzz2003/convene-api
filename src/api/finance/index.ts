import { Elysia } from "elysia";

const router = new Elysia({
  prefix: "/finance",
});

export { router as financeRouter };
