import Redis, { type RedisOptions } from "ioredis";
import { env } from "@/config";

export function getRedisConnectionOptions(): RedisOptions {
  return {
    host: env.redis.host,
    port: env.redis.port,
    username: env.redis.username,
    password: env.redis.password,
    db: env.redis.database,
    tls: env.redis.tls ? {} : undefined,
    lazyConnect: true,
    maxRetriesPerRequest: null,
  };
}

export const redis = new Redis(getRedisConnectionOptions());
