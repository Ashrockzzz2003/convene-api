import { z } from "zod";

export const appSchema = z.object({
  NodeEnv: z.enum(["development", "test", "production"]).default("development"),
  OtpPepper: z.string().default(""),
});
