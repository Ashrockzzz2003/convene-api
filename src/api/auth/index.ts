import { Elysia } from "elysia";

const router = new Elysia({
  prefix: "/auth",
});

export { router as authRouter };
