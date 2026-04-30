import { V4, type ConsumeOptions, type ProduceOptions } from "paseto";

import { withDefaultClaims } from "@/utils/token/config";
import { getPrivateKey, getPublicKey } from "@/utils/token/keys";

export async function createPasetoToken<T extends Record<string, unknown>>(
  payload: T,
  options?: ProduceOptions,
): Promise<string> {
  const privateKey = getPrivateKey();
  const signOptions = withDefaultClaims(options);

  return V4.sign(payload, privateKey, signOptions);
}

export async function verifyPasetoToken<T extends Record<string, unknown>>(
  token: string,
  options?: ConsumeOptions<false>,
): Promise<T> {
  const publicKey = getPublicKey();
  const verifyOptions = withDefaultClaims(options);

  return V4.verify<T>(token, publicKey, verifyOptions);
}
