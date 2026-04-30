import { Elysia } from "elysia";

const router = new Elysia({
  prefix: "/reviewers",
});

export { router as reviewersRouter };
