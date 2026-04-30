import { appSchema } from "@/config/app-env";
import { tokenSchema } from "@/config/token-env";
import { postgresSchema } from "@/config/postgres-env";
import { redisSchema } from "@/config/redis-env";

export const envSchema = appSchema
  .merge(tokenSchema)
  .merge(postgresSchema)
  .merge(redisSchema)
  .transform((value) => ({
    app: {
      nodeEnv: value.NodeEnv,
      otpPepper: value.OtpPepper,
    },
    token: {
      pasetoPrivateKeyPath: value.PasetoPrivateKeyPath,
      pasetoPublicKeyPath: value.PasetoPublicKeyPath,
      pasetoIssuer: value.PasetoIssuer,
      pasetoAudience: value.PasetoAudience,
      pasetoAccessTokenExpiresIn: value.PasetoAccessTokenExpiresIn,
      pasetoRefreshTokenExpiresIn: value.PasetoRefreshTokenExpiresIn,
    },
    postgres: {
      host: value.PostgresHost,
      port: value.PostgresPort,
      user: value.PostgresUser,
      password: value.PostgresPassword,
      database: value.PostgresDatabase,
      ssl: value.PostgresSsl,
    },
    redis: {
      host: value.RedisHost,
      port: value.RedisPort,
      username: value.RedisUsername,
      password: value.RedisPassword,
      database: value.RedisDatabase,
      tls: value.RedisTls,
    },
  }));
