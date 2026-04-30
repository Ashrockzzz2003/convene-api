import { prisma } from "@/app/bootstrap-prisma";
import { redis } from "@/app/bootstrap-redis";
import {
  cleanupQueue,
  emailQueue,
  enqueueCleanupJob,
  enqueueEmailJob,
} from "@/app/bootstrap-queue";

export const deps = {
  prisma,
  redis,
  queues: {
    email: emailQueue,
    cleanup: cleanupQueue,
  },
  enqueueEmailJob,
  enqueueCleanupJob,
};
