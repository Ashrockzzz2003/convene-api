import { Elysia } from "elysia";

const router = new Elysia({
  prefix: "/users",
});

export { router as usersRouter };
