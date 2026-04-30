import Redis from "ioredis";
import { env } from "../config";

export const redis = new Redis({
  host: env.redis.host,
  port: env.redis.port,
  username: env.redis.username,
  password: env.redis.password,
  db: env.redis.database,
  tls: env.redis.tls ? {} : undefined,
  lazyConnect: true,
  maxRetriesPerRequest: null,
});
