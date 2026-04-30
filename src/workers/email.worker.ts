import { createEmailWorker } from "@/app/bootstrap-worker";

const emailWorker = createEmailWorker();

const shutdown = async () => {
  await emailWorker.close();
  process.exit(0);
};

process.on("SIGINT", shutdown);
process.on("SIGTERM", shutdown);
