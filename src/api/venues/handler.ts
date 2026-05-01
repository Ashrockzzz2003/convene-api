import { type Context } from "elysia";
import type {
  CreateVenueBody,
  ListVenuesQuery,
  UpdateVenueBody,
  VenueIdParams,
} from "@/api/venues/models";
import type { VenuesService } from "@/service/venues/service";
import { notImplemented, sendHttpError } from "@/utils/http";

export interface VenuesHandlerDeps {
  venuesService: VenuesService;
}

type VenueByIdContext = Context & { params: VenueIdParams };
type CreateVenueContext = Context & { body: CreateVenueBody };
type UpdateVenueContext = Context & { params: VenueIdParams; body: UpdateVenueBody };

export function createVenuesHandlers(deps: VenuesHandlerDeps) {
  const listVenuesHandler = async (c: Context) => {
    try {
      const query = c.query as ListVenuesQuery;
      const result = await deps.venuesService.listVenues(query);
      c.set.status = 200;
      return result;
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const createVenueHandler = async (c: Context) => {
    try {
      const body = (c as CreateVenueContext).body;
      const result = await deps.venuesService.createVenue(body);
      c.set.status = 201;
      return result;
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const getVenueHandler = async (c: Context) => {
    try {
      const { venueId } = (c as VenueByIdContext).params;
      const result = await deps.venuesService.getVenue(venueId);
      c.set.status = 200;
      return result;
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const updateVenueHandler = async (c: Context) => {
    try {
      const { venueId } = (c as UpdateVenueContext).params;
      const body = (c as UpdateVenueContext).body;
      const result = await deps.venuesService.updateVenue(venueId, body);
      c.set.status = 200;
      return result;
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const deleteVenueHandler = async (c: Context) => {
    try {
      const { venueId } = (c as VenueByIdContext).params;
      await deps.venuesService.deleteVenue(venueId);
      c.set.status = 200;
      return { message: "Venue deleted" };
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const getVenueEventsHandler = async (c: Context) => notImplemented(c);
  const getVenueStaffAllotmentsHandler = async (c: Context) => notImplemented(c);
  const getVenueProcurementsHandler = async (c: Context) => notImplemented(c);

  return {
    listVenuesHandler,
    createVenueHandler,
    getVenueHandler,
    updateVenueHandler,
    deleteVenueHandler,
    getVenueEventsHandler,
    getVenueStaffAllotmentsHandler,
    getVenueProcurementsHandler,
  };
}
