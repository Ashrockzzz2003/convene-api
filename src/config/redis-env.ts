import { z } from "zod";

export const redisSchema = z.object({
  RedisHost: z.string().default("localhost"),
  RedisPort: z.coerce.number().int().min(1).max(65535).default(6379),
  RedisUsername: z.string().optional(),
  RedisPassword: z.string().optional(),
  RedisDatabase: z.coerce.number().int().min(0).default(0),
  RedisTls: z.stringbool().default(false),
});
