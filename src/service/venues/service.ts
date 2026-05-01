import type { CreateVenueBody, ListVenuesQuery, UpdateVenueBody } from "@/api/venues/models";
import type { VenuesRepo } from "@/datarepo/venues/repo";
import type { Vertical } from "@/types/constants";
import type { VenueMetadata } from "@/types/venue-metadata";
import { AppError } from "@/utils/errors";

export interface VenuesService {
  listVenues(input: ListVenuesQuery): Promise<{
    items: Array<{
      id: string;
      name: string;
      desc: string | null;
      venueType: Vertical;
      meta: VenueMetadata | null;
      createdAt: Date;
      updatedAt: Date;
    }>;
    pagination: { limit: number; offset: number; total: number };
  }>;
  getVenue(venueId: string): Promise<{
    id: string;
    name: string;
    desc: string | null;
    venueType: Vertical;
    meta: VenueMetadata | null;
    createdAt: Date;
    updatedAt: Date;
  }>;
  createVenue(input: CreateVenueBody): Promise<{
    id: string;
    name: string;
    desc: string | null;
    venueType: Vertical;
    meta: VenueMetadata | null;
    createdAt: Date;
    updatedAt: Date;
  }>;
  updateVenue(
    venueId: string,
    input: UpdateVenueBody,
  ): Promise<{
    id: string;
    name: string;
    desc: string | null;
    venueType: Vertical;
    meta: VenueMetadata | null;
    createdAt: Date;
    updatedAt: Date;
  }>;
  deleteVenue(venueId: string): Promise<void>;
}

export interface VenuesServiceDeps {
  venuesRepo: VenuesRepo;
}

export function createVenuesService(deps: VenuesServiceDeps): VenuesService {
  const parseLimit = (value?: string): number => {
    const parsed = Number(value ?? "20");
    if (!Number.isFinite(parsed) || parsed < 1) {
      return 20;
    }
    return Math.min(100, Math.trunc(parsed));
  };

  const parseOffset = (value?: string): number => {
    const parsed = Number(value ?? "0");
    if (!Number.isFinite(parsed) || parsed < 0) {
      return 0;
    }
    return Math.trunc(parsed);
  };

  const getVenue = async (venueId: string) => {
    const venue = await deps.venuesRepo.findVenueById(venueId);
    if (!venue) {
      throw new AppError("NOT_FOUND", { message: "Venue not found" });
    }
    return venue;
  };

  const listVenues = async (input: ListVenuesQuery) => {
    const limit = parseLimit(input.limit);
    const offset = parseOffset(input.offset);

    const [items, total] = await Promise.all([
      deps.venuesRepo.listVenues({ q: input.q, limit, offset }),
      deps.venuesRepo.countVenues({ q: input.q }),
    ]);

    return {
      items,
      pagination: { limit, offset, total },
    };
  };

  const createVenue = async (input: CreateVenueBody) => {
    return deps.venuesRepo.createVenue(input);
  };

  const updateVenue = async (venueId: string, input: UpdateVenueBody) => {
    await getVenue(venueId);
    return deps.venuesRepo.updateVenueById(venueId, input);
  };

  const deleteVenue = async (venueId: string): Promise<void> => {
    await getVenue(venueId);
    await deps.venuesRepo.deleteVenueById(venueId);
  };

  return {
    listVenues,
    getVenue,
    createVenue,
    updateVenue,
    deleteVenue,
  };
}
