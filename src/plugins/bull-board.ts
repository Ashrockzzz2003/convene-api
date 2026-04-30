import { createBullBoard } from "@bull-board/api";
import { BullMQAdapter } from "@bull-board/api/bullMQAdapter";
import { ElysiaAdapter } from "@bull-board/elysia";
import { Elysia } from "elysia";
import { cleanupQueue, emailQueue } from "@/app/bootstrap-queue";
import { env } from "@/config";

export async function createBullBoardPlugin() {
  if (env.app.nodeEnv !== "development") {
    return new Elysia();
  }

  const serverAdapter = new ElysiaAdapter({
    prefix: "/api/v1",
    basePath: "/dev/queues",
  });

  createBullBoard({
    queues: [new BullMQAdapter(emailQueue), new BullMQAdapter(cleanupQueue)],
    serverAdapter,
  });

  return serverAdapter.registerPlugin();
}
