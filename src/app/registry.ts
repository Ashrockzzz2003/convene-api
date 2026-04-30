import { prisma } from "@/app/bootstrap-prisma";
import { redis } from "@/app/bootstrap-redis";

export const deps = {
  prisma,
  redis,
};
