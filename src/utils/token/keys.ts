import { readFileSync } from "fs";
import { createPrivateKey, createPublicKey, type KeyObject } from "crypto";
import { env } from "../../config";

let cachedPrivateKey: KeyObject | null = null;
let cachedPublicKey: KeyObject | null = null;

export function getPrivateKey(): KeyObject {
  if (cachedPrivateKey) {
    return cachedPrivateKey;
  }

  const keyPem = readFileSync(env.token.pasetoPrivateKeyPath, "utf8");

  cachedPrivateKey = createPrivateKey(keyPem);
  return cachedPrivateKey;
}

export function getPublicKey(): KeyObject {
  if (cachedPublicKey) {
    return cachedPublicKey;
  }

  const keyPem = readFileSync(env.token.pasetoPublicKeyPath, "utf8");

  cachedPublicKey = createPublicKey(keyPem);
  return cachedPublicKey;
}
