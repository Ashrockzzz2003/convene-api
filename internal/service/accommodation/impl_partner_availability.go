package accommodation

import (
	"context"
	"sort"

	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/accommodation"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/accommodation"
)

func (s *impl) PartnerAvailability(ctx context.Context, q models.AvailabilityQuery) (models.AvailabilityResponse, error) {
	orgID, err := s.accommodationOrgID(ctx)
	if err != nil {
		return models.AvailabilityResponse{}, err
	}
	rooms, err := s.store.GetAccommodationRepo().ListRoomsWithOccupancy(ctx, orgID, repo.RoomFilter{
		Gender:           q.Gender,
		AC:               q.AC,
		AttachedBathroom: q.AttachedBathroom,
		Sharing:          q.Sharing,
	}, nowUTC(), repo.StayWindow{CheckIn: q.CheckIn, CheckOut: q.CheckOut})
	if err != nil {
		return models.AvailabilityResponse{}, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}

	byCategory := map[models.RoomCategory]*models.AvailabilityDTO{}
	for i := range rooms {
		cat := categoryOf(&rooms[i].Room)
		agg, ok := byCategory[cat]
		if !ok {
			agg = &models.AvailabilityDTO{Category: cat}
			byCategory[cat] = agg
		}
		agg.RoomsMatching++
		agg.TotalBeds += rooms[i].Capacity
		agg.OccupiedBeds += rooms[i].Occupied
	}

	out := make([]models.AvailabilityDTO, 0, len(byCategory))
	for _, agg := range byCategory {
		agg.AvailableBeds = max(0, agg.TotalBeds-agg.OccupiedBeds)
		agg.Available = agg.AvailableBeds > 0
		out = append(out, *agg)
	}
	// A fully specified query that matches no rooms still gets a definitive
	// zero row so the partner never has to interpret an empty list.
	if len(out) == 0 && q.Gender != nil && q.Sharing != nil && q.AC != nil && q.AttachedBathroom != nil {
		out = append(out, models.AvailabilityDTO{Category: models.RoomCategory{
			Gender:           *q.Gender,
			Sharing:          *q.Sharing,
			AC:               *q.AC,
			AttachedBathroom: *q.AttachedBathroom,
		}})
	}
	sort.Slice(out, func(i, j int) bool { return categoryLess(out[i].Category, out[j].Category) })
	return models.AvailabilityResponse{Categories: out}, nil
}

func categoryLess(a, b models.RoomCategory) bool {
	if a.Gender != b.Gender {
		return a.Gender < b.Gender
	}
	if a.Sharing != b.Sharing {
		return !a.Sharing
	}
	if a.AC != b.AC {
		return !a.AC
	}
	if a.AttachedBathroom != b.AttachedBathroom {
		return !a.AttachedBathroom
	}
	return false
}
