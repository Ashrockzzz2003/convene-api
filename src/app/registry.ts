import { prisma } from "./bootstrap-prisma";
import { redis } from "./bootstrap-redis";

export const deps = {
  prisma,
  redis,
};
