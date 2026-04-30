import { createCleanupWorker } from "@/app/bootstrap-worker";

const cleanupWorker = createCleanupWorker();

const shutdown = async () => {
  await cleanupWorker.close();
  process.exit(0);
};

process.on("SIGINT", shutdown);
process.on("SIGTERM", shutdown);
