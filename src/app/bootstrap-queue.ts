import { Queue } from "bullmq";
import { redis } from "@/app/bootstrap-redis";

export const queueNames = {
  email: "email",
  cleanup: "cleanup",
} as const;

export interface EmailJobData {
  to: string;
  subject: string;
  html: string;
}

export interface CleanupJobData {
  resource: string;
  resourceId: string;
}

export const emailQueue = new Queue<EmailJobData>(queueNames.email, {
  connection: redis,
  defaultJobOptions: {
    attempts: 3,
    backoff: {
      type: "exponential",
      delay: 1000,
    },
    removeOnComplete: 1000,
    removeOnFail: 5000,
  },
});

export const cleanupQueue = new Queue<CleanupJobData>(queueNames.cleanup, {
  connection: redis,
  defaultJobOptions: {
    attempts: 3,
    backoff: {
      type: "exponential",
      delay: 1000,
    },
    removeOnComplete: 1000,
    removeOnFail: 5000,
  },
});

export async function enqueueEmailJob(
  data: EmailJobData,
  jobId?: string,
): Promise<void> {
  await emailQueue.add("send-email", data, { jobId });
}

export async function enqueueCleanupJob(
  data: CleanupJobData,
  jobId?: string,
): Promise<void> {
  await cleanupQueue.add("cleanup-resource", data, { jobId });
}
