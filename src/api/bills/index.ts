import { Elysia } from "elysia";

const router = new Elysia({
  prefix: "/bills",
});

export { router as billsRouter };
