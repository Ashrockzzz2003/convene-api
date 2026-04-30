import { resolve } from "node:path";
import { z } from "zod";

const DEFAULT_PRIVATE_KEY_FILENAME = "paseto-private.pem";
const DEFAULT_PUBLIC_KEY_FILENAME = "paseto-public.pem";
const DEFAULT_KEY_DIRECTORY = resolve(process.cwd(), "keys");

export const tokenSchema = z.object({
  PasetoPrivateKeyPath: z
    .string()
    .default(resolve(DEFAULT_KEY_DIRECTORY, DEFAULT_PRIVATE_KEY_FILENAME)),
  PasetoPublicKeyPath: z
    .string()
    .default(resolve(DEFAULT_KEY_DIRECTORY, DEFAULT_PUBLIC_KEY_FILENAME)),
  PasetoIssuer: z.string().optional(),
  PasetoAudience: z.string().optional(),
  PasetoAccessTokenExpiresIn: z.string().default("15m"),
  PasetoRefreshTokenExpiresIn: z.string().default("30d"),
});
