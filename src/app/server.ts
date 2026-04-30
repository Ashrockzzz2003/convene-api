import { createApi } from "@/app/bootstrap-api";
import { deps } from "@/app/registry";

const app = (await createApi()).listen(3000, () =>
  console.log("Starting server on 3000"),
);

const shutdown = async () => {
  app.server?.stop();
  await deps.queues.email.close();
  await deps.queues.cleanup.close();
  await deps.prisma.$disconnect();
  await deps.redis.quit();
  process.exit(0);
};

process.on("SIGINT", shutdown);
process.on("SIGTERM", shutdown);
