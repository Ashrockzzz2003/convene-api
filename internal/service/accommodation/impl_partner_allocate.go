package accommodation

import (
	"context"
	"sort"
	"strings"

	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/accommodation"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/accommodation"
	"github.com/IAmRiteshKoushik/convene-platform/internal/partnerauth"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/textutils"
)

// PartnerAllocate places a PENDING hold on one bed matching the requested
// category. The whole decision runs in one transaction: stale holds are swept,
// the chosen room row is locked, the active count is re-checked under the lock,
// the guest's Convene account is provisioned, and the hold is inserted.
func (s *impl) PartnerAllocate(ctx context.Context, req *models.PartnerAllocateRequest) (models.PartnerAllocationDTO, error) {
	var out models.PartnerAllocationDTO
	orgID, err := s.accommodationOrgID(ctx)
	if err != nil {
		return out, err
	}
	email := textutils.NormalizeEmail(req.GuestEmail)
	name := strings.TrimSpace(req.GuestName)
	cat := req.Category()
	ttl := partnerauth.Global().HoldTTL()

	err = s.inTx(ctx, func(txs *impl) error {
		arepo := txs.store.GetAccommodationRepo()
		now := nowUTC()
		if _, err := arepo.ExpireStaleAllotments(ctx, now); err != nil {
			return internalErr(err)
		}

		stay := repo.StayWindow{CheckIn: req.CheckInAt.UTC(), CheckOut: req.CheckOutAt.UTC()}
		lives, err := arepo.ListActiveAllotmentsByGuestEmail(ctx, email, now)
		if err != nil {
			return internalErr(err)
		}
		if len(lives) > 0 {
			existing := &lives[0]
			same, err := txs.isSamePendingRequest(ctx, existing, req, cat)
			if err != nil {
				return err
			}
			if same {
				out, err = txs.partnerAllocationDTO(ctx, existing, "", now)
				return err
			}
			return conflictErr("guest already has an active allotment", map[string]any{
				"allocation_id": existing.ID,
				"status":        existing.Status,
			})
		}

		candidates, err := arepo.ListRoomsWithOccupancy(ctx, orgID, repo.RoomFilter{
			Gender:           &cat.Gender,
			AC:               &cat.AC,
			AttachedBathroom: &cat.AttachedBathroom,
			Sharing:          &cat.Sharing,
		}, now, stay)
		if err != nil {
			return internalErr(err)
		}
		for i := range candidates {
			if candidates[i].Occupied >= candidates[i].Capacity {
				continue
			}
			room, err := arepo.GetRoomByIDForUpdate(ctx, candidates[i].ID)
			if err != nil {
				return internalErr(err)
			}
			if room == nil {
				continue
			}
			count, err := arepo.CountActiveAllotmentsByRoomID(ctx, room.ID, now, stay)
			if err != nil {
				return internalErr(err)
			}
			if int(count) >= room.Capacity {
				continue
			}

			userID, provisional, err := txs.resolveGuestRequester(ctx, name, email)
			if err != nil {
				return err
			}
			expires := now.Add(ttl)
			gender := cat.Gender
			row, err := arepo.InsertAllotment(ctx, repo.InsertAllotmentParams{
				ID:                         idutils.NewUUID(),
				RoomID:                     room.ID,
				UserID:                     userID,
				GuestName:                  name,
				GuestEmail:                 email,
				GuestPhone:                 trimPtr(req.GuestPhone),
				GuestGender:                &gender,
				Status:                     models.AllotmentStatusPending,
				Source:                     models.AllotmentSourcePartner,
				PartnerRef:                 trimPtr(req.PartnerRef),
				RegistrationTransactionIDs: normalizeTxnIDs(req.RegistrationTransactionIDs),
				Notes:                      req.Notes,
				CheckInAt:                  stay.CheckIn,
				CheckOutAt:                 stay.CheckOut,
				ExpiresAt:                  &expires,
				AllottedAt:                 now,
			})
			if err != nil {
				if isExclusionViolation(err) {
					return conflictErr("guest already has an active allotment", nil)
				}
				return internalErr(err)
			}
			if err := arepo.CancelOpenRequestByUserID(ctx, userID, now); err != nil {
				return internalErr(err)
			}
			out, err = txs.partnerAllocationDTO(ctx, row, provisional, now)
			return err
		}
		return conflictErr("no beds available for the requested category", map[string]any{
			"category": cat,
		})
	})
	return out, err
}

// isSamePendingRequest reports whether an existing active allotment is the
// PENDING partner hold that an identical request already created, which makes
// the retry idempotent. Identity = same category, stay window and
// registration transaction ids.
func (s *impl) isSamePendingRequest(
	ctx context.Context,
	existing *repo.Allotment,
	req *models.PartnerAllocateRequest,
	cat models.RoomCategory,
) (bool, error) {
	if existing.Status != models.AllotmentStatusPending || existing.Source != models.AllotmentSourcePartner {
		return false, nil
	}
	if !existing.CheckInAt.Equal(req.CheckInAt.UTC()) || !existing.CheckOutAt.Equal(req.CheckOutAt.UTC()) {
		return false, nil
	}
	if !sameStringSet(existing.RegistrationTransactionIDs, normalizeTxnIDs(req.RegistrationTransactionIDs)) {
		return false, nil
	}
	room, err := s.store.GetAccommodationRepo().GetRoomByID(ctx, existing.RoomID)
	if err != nil {
		return false, internalErr(err)
	}
	if room == nil {
		return false, nil
	}
	return categoryOf(room) == cat, nil
}

func normalizeTxnIDs(ids []string) []string {
	seen := make(map[string]struct{}, len(ids))
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func sameStringSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	as := append([]string(nil), a...)
	bs := append([]string(nil), b...)
	sort.Strings(as)
	sort.Strings(bs)
	for i := range as {
		if as[i] != bs[i] {
			return false
		}
	}
	return true
}

func trimPtr(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}
	return &t
}
