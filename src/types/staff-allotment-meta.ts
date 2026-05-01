import type { TransportCarType, TransportPickupLocation } from "@/types/constants";

export type TransportStaffAllotmentMeta = {
  requestedBy: string;
  regNo: string;
  driverName: string;
  driverContact: string;
  carModel: string;
  carType: TransportCarType;
  expectedTimeOfArrival: string;
  pickupLocation: TransportPickupLocation;
  mapsUrl?: string;
};

export type StaffAllotmentMeta = TransportStaffAllotmentMeta | Record<string, unknown>;
