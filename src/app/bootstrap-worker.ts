import { QueueEvents, Worker, type Job } from "bullmq";
import Redis from "ioredis";
import { getRedisConnectionOptions } from "@/app/bootstrap-redis";
import {
  queueNames,
  type CleanupJobData,
  type EmailJobData,
} from "@/app/bootstrap-queue";

type WorkerResources = {
  worker: Worker;
  events: QueueEvents;
  close: () => Promise<void>;
};

function createWorkerRedisClient(): Redis {
  return new Redis({
    ...getRedisConnectionOptions(),
    maxRetriesPerRequest: null,
  });
}

async function processEmailJob(job: Job<EmailJobData>): Promise<void> {
  const { to, subject } = job.data;
  console.log(`Processing email job ${job.id}: ${to} - ${subject}`);
}

export function createEmailWorker(): WorkerResources {
  const workerConnection = createWorkerRedisClient();
  const eventsConnection = createWorkerRedisClient();

  const worker = new Worker<EmailJobData>(
    queueNames.email,
    async (job) => processEmailJob(job),
    {
      connection: workerConnection,
      concurrency: 5,
    },
  );

  const events = new QueueEvents(queueNames.email, {
    connection: eventsConnection,
  });

  worker.on("failed", (job, error) => {
    console.error(`Email job ${job?.id ?? "unknown"} failed`, error);
  });

  const close = async (): Promise<void> => {
    await Promise.all([
      worker.close(),
      events.close(),
      workerConnection.quit(),
      eventsConnection.quit(),
    ]);
  };

  return { worker, events, close };
}

async function processCleanupJob(job: Job<CleanupJobData>): Promise<void> {
  const { resource, resourceId } = job.data;
  console.log(`Processing cleanup job ${job.id}: ${resource}:${resourceId}`);
}

export function createCleanupWorker(): WorkerResources {
  const workerConnection = createWorkerRedisClient();
  const eventsConnection = createWorkerRedisClient();

  const worker = new Worker<CleanupJobData>(
    queueNames.cleanup,
    async (job) => processCleanupJob(job),
    {
      connection: workerConnection,
      concurrency: 2,
    },
  );

  const events = new QueueEvents(queueNames.cleanup, {
    connection: eventsConnection,
  });

  worker.on("failed", (job, error) => {
    console.error(`Cleanup job ${job?.id ?? "unknown"} failed`, error);
  });

  const close = async (): Promise<void> => {
    await Promise.all([
      worker.close(),
      events.close(),
      workerConnection.quit(),
      eventsConnection.quit(),
    ]);
  };

  return { worker, events, close };
}
