import { access, chmod, mkdir, readFile, writeFile } from "node:fs/promises";
import { constants as fsConstants } from "node:fs";
import { dirname } from "node:path";
import { generateKeyPairSync } from "node:crypto";
import { env } from "../config";

export interface RsaKeyPairPaths {
  privateKeyPath: string;
  publicKeyPath: string;
}

export interface RsaKeyPair {
  privateKey: string;
  publicKey: string;
}

async function fileExists(path: string): Promise<boolean> {
  try {
    await access(path, fsConstants.F_OK);
    return true;
  } catch {
    return false;
  }
}

export function resolveRsaKeyPairPaths(): RsaKeyPairPaths {
  return {
    privateKeyPath: env.token.pasetoPrivateKeyPath,
    publicKeyPath: env.token.pasetoPublicKeyPath,
  };
}

export async function ensureRsaKeyPairFiles(
  paths: RsaKeyPairPaths = resolveRsaKeyPairPaths(),
): Promise<RsaKeyPairPaths> {
  const privateExists = await fileExists(paths.privateKeyPath);
  const publicExists = await fileExists(paths.publicKeyPath);

  if (privateExists && publicExists) {
    return paths;
  }

  await mkdir(dirname(paths.privateKeyPath), { recursive: true });
  await mkdir(dirname(paths.publicKeyPath), { recursive: true });

  const { privateKey, publicKey } = generateKeyPairSync("rsa", {
    modulusLength: 2048,
    privateKeyEncoding: {
      type: "pkcs8",
      format: "pem",
    },
    publicKeyEncoding: {
      type: "spki",
      format: "pem",
    },
  });

  await writeFile(paths.privateKeyPath, privateKey, "utf8");
  await writeFile(paths.publicKeyPath, publicKey, "utf8");

  await chmod(paths.privateKeyPath, 0o600);
  await chmod(paths.publicKeyPath, 0o644);

  return paths;
}

export async function readRsaKeyPair(
  paths: RsaKeyPairPaths = resolveRsaKeyPairPaths(),
): Promise<RsaKeyPair> {
  const [privateKey, publicKey] = await Promise.all([
    readFile(paths.privateKeyPath, "utf8"),
    readFile(paths.publicKeyPath, "utf8"),
  ]);

  return { privateKey, publicKey };
}

export async function ensureAndReadRsaKeyPair(
  paths: RsaKeyPairPaths = resolveRsaKeyPairPaths(),
): Promise<RsaKeyPair> {
  await ensureRsaKeyPairFiles(paths);
  return readRsaKeyPair(paths);
}
