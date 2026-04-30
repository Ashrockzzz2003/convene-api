import { Elysia } from "elysia";

const router = new Elysia({
  prefix: "/procurements",
});

export { router as procurementsRouter };
