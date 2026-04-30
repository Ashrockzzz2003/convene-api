import { Elysia } from "elysia";

const router = new Elysia({
  prefix: "/papers",
});

export { router as papersRouter };
