import { Elysia } from "elysia";
import { healthHandler } from "./service";

const router = new Elysia({
  prefix: "/health",
});

router.get("", healthHandler);

export { router as healthRouter };
