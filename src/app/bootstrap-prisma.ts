import { PrismaPg } from "@prisma/adapter-pg";
import { PrismaClient } from "../../prisma/generated/prisma/client";
import { env } from "../config";

function getPostgresConnectionString(): string {
  const sslMode = env.postgres.ssl ? "require" : "disable";

  return `postgresql://${encodeURIComponent(env.postgres.user)}:${encodeURIComponent(env.postgres.password)}@${env.postgres.host}:${env.postgres.port}/${env.postgres.database}?sslmode=${sslMode}`;
}

const adapter = new PrismaPg({
  connectionString: getPostgresConnectionString(),
});

export const prisma = new PrismaClient({ adapter });
