import { z } from "zod";

export const postgresSchema = z.object({
  PostgresHost: z.string().default("localhost"),
  PostgresPort: z.coerce.number().int().min(1).max(65535).default(5432),
  PostgresUser: z.string().default("postgres"),
  PostgresPassword: z.string().default("postgres"),
  PostgresDatabase: z.string().default("convene"),
  PostgresSsl: z.stringbool().default(false),
});
