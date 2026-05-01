import { Prisma, type PrismaClient } from "@/generated/client";
import type { Vertical } from "@/types/constants";
import type { VenueMetadata } from "@/types/venue-metadata";
import { AppError } from "@/utils/errors";

export interface VenueItem {
  id: string;
  name: string;
  desc: string | null;
  venueType: Vertical;
  meta: VenueMetadata | null;
  createdAt: Date;
  updatedAt: Date;
}

export interface VenuesRepo {
  listVenues(input: { q?: string; limit: number; offset: number }): Promise<VenueItem[]>;
  countVenues(input: { q?: string }): Promise<number>;
  findVenueById(venueId: string): Promise<VenueItem | null>;
  createVenue(input: {
    name: string;
    desc?: string;
    venueType: Vertical;
    meta?: VenueMetadata;
  }): Promise<VenueItem>;
  updateVenueById(
    venueId: string,
    input: {
      name?: string;
      desc?: string | null;
      venueType?: Vertical;
      meta?: VenueMetadata | null;
    },
  ): Promise<VenueItem>;
  deleteVenueById(venueId: string): Promise<void>;
}

export class VenuesDataRepo implements VenuesRepo {
  constructor(private readonly prisma: PrismaClient) {}

  private toPrismaJson(meta: VenueMetadata): Prisma.InputJsonValue {
    return meta as Prisma.InputJsonValue;
  }

  private toVenueItem(venue: {
    id: string;
    name: string;
    desc: string | null;
    venueType: string;
    meta: Prisma.JsonValue;
    createdAt: Date;
    updatedAt: Date;
  }): VenueItem {
    return {
      ...venue,
      venueType: venue.venueType as Vertical,
      meta: venue.meta as VenueMetadata | null,
    };
  }

  async listVenues(input: { q?: string; limit: number; offset: number }): Promise<VenueItem[]> {
    try {
      const venues = await this.prisma.venue.findMany({
        where: input.q
          ? {
              OR: [
                { name: { contains: input.q, mode: "insensitive" } },
                { venueType: { contains: input.q, mode: "insensitive" } },
              ],
            }
          : undefined,
        orderBy: { createdAt: "desc" },
        skip: input.offset,
        take: input.limit,
        select: {
          id: true,
          name: true,
          desc: true,
          venueType: true,
          meta: true,
          createdAt: true,
          updatedAt: true,
        },
      });
      return venues.map((venue) => this.toVenueItem(venue));
    } catch (cause) {
      throw new AppError("DB_ERROR", { message: "Failed to list venues", cause });
    }
  }

  async countVenues(input: { q?: string }): Promise<number> {
    try {
      return await this.prisma.venue.count({
        where: input.q
          ? {
              OR: [
                { name: { contains: input.q, mode: "insensitive" } },
                { venueType: { contains: input.q, mode: "insensitive" } },
              ],
            }
          : undefined,
      });
    } catch (cause) {
      throw new AppError("DB_ERROR", { message: "Failed to count venues", cause });
    }
  }

  async findVenueById(venueId: string): Promise<VenueItem | null> {
    try {
      const venue = await this.prisma.venue.findUnique({
        where: { id: venueId },
        select: {
          id: true,
          name: true,
          desc: true,
          venueType: true,
          meta: true,
          createdAt: true,
          updatedAt: true,
        },
      });
      return venue ? this.toVenueItem(venue) : null;
    } catch (cause) {
      throw new AppError("DB_ERROR", { message: "Failed to fetch venue by id", cause });
    }
  }

  async createVenue(input: {
    name: string;
    desc?: string;
    venueType: Vertical;
    meta?: VenueMetadata;
  }): Promise<VenueItem> {
    try {
      const venue = await this.prisma.venue.create({
        data: {
          name: input.name,
          desc: input.desc,
          venueType: input.venueType,
          meta: input.meta === undefined ? undefined : this.toPrismaJson(input.meta),
        },
        select: {
          id: true,
          name: true,
          desc: true,
          venueType: true,
          meta: true,
          createdAt: true,
          updatedAt: true,
        },
      });
      return this.toVenueItem(venue);
    } catch (cause) {
      throw new AppError("DB_ERROR", { message: "Failed to create venue", cause });
    }
  }

  async updateVenueById(
    venueId: string,
    input: {
      name?: string;
      desc?: string | null;
      venueType?: Vertical;
      meta?: VenueMetadata | null;
    },
  ): Promise<VenueItem> {
    try {
      const venue = await this.prisma.venue.update({
        where: { id: venueId },
        data: {
          name: input.name,
          desc: input.desc,
          venueType: input.venueType,
          meta:
            input.meta === undefined
              ? undefined
              : input.meta === null
                ? Prisma.JsonNull
                : this.toPrismaJson(input.meta),
        },
        select: {
          id: true,
          name: true,
          desc: true,
          venueType: true,
          meta: true,
          createdAt: true,
          updatedAt: true,
        },
      });
      return this.toVenueItem(venue);
    } catch (cause) {
      throw new AppError("DB_ERROR", { message: "Failed to update venue", cause });
    }
  }

  async deleteVenueById(venueId: string): Promise<void> {
    try {
      await this.prisma.venue.delete({
        where: { id: venueId },
      });
    } catch (cause) {
      throw new AppError("DB_ERROR", { message: "Failed to delete venue", cause });
    }
  }
}

export function createVenuesRepo(prisma: PrismaClient): VenuesRepo {
  return new VenuesDataRepo(prisma);
}
