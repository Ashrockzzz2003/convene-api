import { randomInt } from "node:crypto";
import { argon2id, hash, verify } from "argon2";
import { env } from "../config";

const DEFAULT_OTP_LENGTH = 6;
const MIN_OTP_LENGTH = 4;
const MAX_OTP_LENGTH = 10;

export interface GeneratedOtp {
  otp: string;
  otpForStorage: string;
  isHashedForStorage: boolean;
}

function isProduction(): boolean {
  return env.app.nodeEnv === "production";
}

function withPepper(otp: string): string {
  return `${otp}${env.app.otpPepper}`;
}

function assertOtpLength(length: number): void {
  if (!Number.isInteger(length) || length < MIN_OTP_LENGTH || length > MAX_OTP_LENGTH) {
    throw new Error(
      `OTP length must be an integer between ${MIN_OTP_LENGTH} and ${MAX_OTP_LENGTH}.`,
    );
  }
}

function createNumericOtp(length: number): string {
  const max = 10 ** length;
  return randomInt(0, max).toString().padStart(length, "0");
}

export async function generateOtp(
  length = DEFAULT_OTP_LENGTH,
): Promise<GeneratedOtp> {
  assertOtpLength(length);

  const otp = createNumericOtp(length);
  const shouldHashForStorage = isProduction();

  if (!shouldHashForStorage) {
    return {
      otp,
      otpForStorage: otp,
      isHashedForStorage: false,
    };
  }

  const otpForStorage = await hash(withPepper(otp), { type: argon2id });

  return {
    otp,
    otpForStorage,
    isHashedForStorage: true,
  };
}

export async function verifyOtp(
  otp: string,
  storedOtpValue: string,
  isHashedForStorage = isProduction(),
): Promise<boolean> {
  if (!isHashedForStorage) {
    return otp === storedOtpValue;
  }

  try {
    return await verify(storedOtpValue, withPepper(otp));
  } catch {
    return false;
  }
}
