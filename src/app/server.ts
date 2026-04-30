import { createApi } from "./bootstrap-api";
import { deps } from "./registry";

const app = createApi().listen(3000, () => console.log("Starting server on 3000"));

const shutdown = async () => {
  app.server?.stop();
  await deps.prisma.$disconnect();
  await deps.redis.quit();
  process.exit(0);
};

process.on("SIGINT", shutdown);
process.on("SIGTERM", shutdown);
