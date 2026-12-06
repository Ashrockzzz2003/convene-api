package poster

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	approvalrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/approval"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/poster"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/poster"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/google/uuid"
)

const targetTypePoster = "poster"

func (s *impl) lookupUserDisplay(ctx context.Context, userID uuid.UUID) (name, email string) {
	u, err := s.store.GetStaffRepo().GetUserByID(ctx, userID)
	if err != nil || u == nil {
		return "", ""
	}
	return u.Name, u.EmailNormalized
}

func toACLPrincipal(p authmodels.AuthenticatedPrincipal) acl.Principal {
	ms := make([]acl.Membership, 0, len(p.Memberships))
	for _, m := range p.Memberships {
		ms = append(ms, acl.Membership{
			OrgID:   m.OrgID,
			OrgSlug: m.OrgSlug,
			Role:    m.Role,
		})
	}
	return acl.Principal{
		UserID:                  p.UserID,
		IsPlatformAdministrator: p.IsPlatformAdministrator,
		IsGeneralAdmin:          p.IsGeneralAdmin,
		Memberships:             ms,
	}
}

func (s *impl) authorize(principal authmodels.AuthenticatedPrincipal, permission string, orgID *uuid.UUID) error {
	catalog := acl.Global()
	if catalog == nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL)
	}
	if !catalog.Authorize(toACLPrincipal(principal), permission, orgID) {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
	}
	return nil
}

func (s *impl) canAuthorize(principal authmodels.AuthenticatedPrincipal, permission string, orgID *uuid.UUID) bool {
	catalog := acl.Global()
	if catalog == nil {
		return false
	}
	return catalog.Authorize(toACLPrincipal(principal), permission, orgID)
}

func (s *impl) prOrgID(ctx context.Context) (uuid.UUID, error) {
	org, err := s.store.GetPosterRepo().GetOrganizationBySlug(ctx, models.OrgSlugPR)
	if err != nil {
		return uuid.Nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if org == nil {
		return uuid.Nil, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST).
			SetCustAppError(custerr.SetMessage("pr org not seeded"))
	}
	return org.ID, nil
}

func (s *impl) requireHead(ctx context.Context, lineageID uuid.UUID) (*repo.Poster, error) {
	head, err := s.store.GetPosterRepo().GetHeadByLineageID(ctx, lineageID)
	if err != nil {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if head == nil {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	return head, nil
}

func (s *impl) authorizeRead(ctx context.Context, principal authmodels.AuthenticatedPrincipal, head *repo.Poster) error {
	prOrgID, err := s.prOrgID(ctx)
	if err != nil {
		return err
	}
	if s.canAuthorize(principal, "poster.read", &prOrgID) {
		return nil
	}
	if head.VenueID != nil {
		venue, err := s.store.GetVenueRepo().GetVenueByID(ctx, *head.VenueID)
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if venue != nil && s.canAuthorize(principal, "venue.read", &venue.OrgID) {
			return nil
		}
	}
	if head.EventID != nil {
		ev, err := s.store.GetEventRepo().GetEventByID(ctx, *head.EventID)
		if err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
		if ev != nil && s.canAuthorize(principal, "event.read", &ev.OrgID) {
			return nil
		}
	}
	return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
}

func (s *impl) authorizeCreate(
	ctx context.Context,
	principal authmodels.AuthenticatedPrincipal,
	prOrgID uuid.UUID,
	venueID, eventID *uuid.UUID,
	venueOrgID, eventOrgID *uuid.UUID,
) error {
	if s.canAuthorize(principal, "poster.write", &prOrgID) {
		return nil
	}
	if venueID != nil && venueOrgID != nil && s.canAuthorize(principal, "venue.read", venueOrgID) {
		return nil
	}
	if eventID != nil && eventOrgID != nil && s.canAuthorize(principal, "event.read", eventOrgID) {
		return nil
	}
	return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
}

func (s *impl) resolveVenueEvent(
	ctx context.Context,
	venueID, eventID *uuid.UUID,
) (resolvedVenueID, resolvedEventID *uuid.UUID, venueName string, eventName *string, venueOrgID, eventOrgID *uuid.UUID, err error) {
	if venueID == nil && eventID == nil {
		return nil, nil, "", nil, nil, nil, nil
	}

	var venue *struct {
		ID    uuid.UUID
		OrgID uuid.UUID
		Name  string
	}

	if eventID != nil {
		ev, eerr := s.store.GetEventRepo().GetEventByID(ctx, *eventID)
		if eerr != nil {
			return nil, nil, "", nil, nil, nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(eerr))
		}
		if ev == nil {
			return nil, nil, "", nil, nil, nil, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST).
				SetCustAppError(custerr.SetMessage("event not found"))
		}
		resolvedEventID = eventID
		name := ev.Name
		eventName = &name
		oid := ev.OrgID
		eventOrgID = &oid
		if venueID != nil && *venueID != ev.VenueID {
			return nil, nil, "", nil, nil, nil, custerr.NewBasicAppError(custerr.ERR_CODE_INVALID_REQ, custerr.ERR_KIND_INVALID_REQUEST).
				SetCustAppError(custerr.SetMessage("event does not belong to venue"))
		}
		vid := ev.VenueID
		resolvedVenueID = &vid
	} else if venueID != nil {
		resolvedVenueID = venueID
	}

	if resolvedVenueID != nil {
		vrow, verr := s.store.GetVenueRepo().GetVenueByID(ctx, *resolvedVenueID)
		if verr != nil {
			return nil, nil, "", nil, nil, nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(verr))
		}
		if vrow == nil {
			return nil, nil, "", nil, nil, nil, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST).
				SetCustAppError(custerr.SetMessage("venue not found"))
		}
		venue = &struct {
			ID    uuid.UUID
			OrgID uuid.UUID
			Name  string
		}{ID: vrow.ID, OrgID: vrow.OrgID, Name: vrow.Name}
		venueName = venue.Name
		oid := venue.OrgID
		venueOrgID = &oid
	}

	_ = venue
	return resolvedVenueID, resolvedEventID, venueName, eventName, venueOrgID, eventOrgID, nil
}

func (s *impl) appendTimeline(
	ctx context.Context,
	posterRowID uuid.UUID,
	kind, message string,
	detail *string,
	actor uuid.UUID,
	at time.Time,
) error {
	_, err := s.store.GetPosterRepo().InsertTimeline(ctx, repo.InsertTimelineParams{
		ID:          idutils.NewUUID(),
		PosterID:    posterRowID,
		Kind:        kind,
		Message:     message,
		Detail:      detail,
		ActorUserID: actor,
		OccurredAt:  at,
	})
	if err != nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	return nil
}

// copyAttachmentsFrom clones attachment rows onto a new version row, reusing storage keys.
func (s *impl) copyAttachmentsFrom(
	ctx context.Context,
	fromPosterRowID, toPosterRowID uuid.UUID,
	actor uuid.UUID,
	at time.Time,
) error {
	atts, err := s.store.GetPosterRepo().ListAttachments(ctx, fromPosterRowID)
	if err != nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	for _, a := range atts {
		if _, err := s.store.GetPosterRepo().InsertAttachment(ctx, repo.InsertAttachmentParams{
			ID:         idutils.NewUUID(),
			PosterID:   toPosterRowID,
			Name:       a.Name,
			Kind:       a.Kind,
			StorageKey: a.StorageKey,
			SizeBytes:  a.SizeBytes,
			Dimensions: a.Dimensions,
			UploadedBy: actor,
			CreatedAt:  at,
		}); err != nil {
			return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
				SetCustAppError(custerr.SetErr(err))
		}
	}
	return nil
}

func (s *impl) enrichVersion(ctx context.Context, row *repo.Poster) (models.PosterDTO, error) {
	dto := mapSummary(row)
	atts, err := s.store.GetPosterRepo().ListAttachments(ctx, row.ID)
	if err != nil {
		return dto, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	dto.Attachments = s.mapAttachmentsWithURL(ctx, atts)
	return dto, nil
}

func (s *impl) enrichDetail(ctx context.Context, head *repo.Poster) (models.PosterDTO, error) {
	dto := mapSummary(head)
	atts, err := s.store.GetPosterRepo().ListAttachments(ctx, head.ID)
	if err != nil {
		return dto, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	dto.Attachments = s.mapAttachmentsWithURL(ctx, atts)

	comments, err := s.store.GetPosterRepo().ListComments(ctx, head.ID)
	if err != nil {
		return dto, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	dto.Comments = make([]models.CommentDTO, 0, len(comments))
	for _, c := range comments {
		name, email := s.lookupUserDisplay(ctx, c.AuthorUserID)
		dto.Comments = append(dto.Comments, models.CommentDTO{
			ID:           c.ID,
			AuthorUserID: c.AuthorUserID,
			AuthorName:   name,
			AuthorEmail:  email,
			Body:         c.Body,
			CreatedAt:    c.CreatedAt,
		})
	}

	timeline, err := s.store.GetPosterRepo().ListTimelineByLineage(ctx, head.LineageID)
	if err != nil {
		return dto, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	dto.Timeline = s.mapTimeline(ctx, timeline)

	if err := s.attachReviewers(ctx, &dto, head.LineageID); err != nil {
		return dto, err
	}

	allots, err := s.store.GetStaffAllotmentRepo().ListByTarget(ctx, targetTypePoster, head.LineageID)
	if err != nil {
		return dto, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if len(allots) > 0 {
		summaries := make([]models.AllotmentSummaryDTO, 0, len(allots))
		for i := range allots {
			summaries = append(summaries, models.AllotmentSummaryDTO{
				ID:          allots[i].ID,
				OrgMemberID: allots[i].OrgMemberID,
				Title:       allots[i].Title,
				Description: allots[i].Description,
				Status:      allots[i].Status,
			})
		}
		dto.StaffAllotments = summaries
	}

	updates, err := s.store.GetStatusUpdateRepo().ListByTarget(ctx, targetTypePoster, head.LineageID)
	if err != nil {
		return dto, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if len(updates) > 0 {
		u := updates[0]
		dto.LatestStatus = &models.StatusSummaryDTO{
			ID:        u.ID,
			Message:   u.Message,
			Severity:  u.Severity,
			CreatedAt: u.CreatedAt,
		}
	}
	return dto, nil
}

func (s *impl) enrichListItem(ctx context.Context, row *repo.Poster) (models.PosterDTO, error) {
	dto := mapSummary(row)
	atts, err := s.store.GetPosterRepo().ListAttachments(ctx, row.ID)
	if err != nil {
		return dto, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	pick := pickListAttachment(atts)
	if len(pick) == 0 {
		dto.Attachments = []models.AttachmentDTO{}
		return dto, nil
	}
	dto.Attachments = s.mapAttachmentsWithURL(ctx, pick)
	return dto, nil
}

func pickListAttachment(atts []repo.Attachment) []repo.Attachment {
	if len(atts) == 0 {
		return nil
	}
	for i := len(atts) - 1; i >= 0; i-- {
		if atts[i].Kind == models.AttachmentImage {
			return []repo.Attachment{atts[i]}
		}
	}
	return []repo.Attachment{atts[len(atts)-1]}
}

func mapSummary(row *repo.Poster) models.PosterDTO {
	return models.PosterDTO{
		ID:                row.LineageID,
		Version:           row.Version,
		OrgID:             row.OrgID,
		VenueID:           row.VenueID,
		EventID:           row.EventID,
		Title:             row.Title,
		Details:           row.Details,
		PosterType:        row.PosterType,
		AudienceType:      row.AudienceType,
		Status:            row.Status,
		VenueName:         row.VenueName,
		EventName:         row.EventName,
		RequestedByUserID: row.RequestedByUserID,
		AssignedDesigner:  row.AssignedDesigner,
		RejectionReason:   row.RejectionReason,
		DueAt:             row.DueAt,
		CreatedAt:         row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
	}
}

func (s *impl) attachReviewers(ctx context.Context, dto *models.PosterDTO, lineageID uuid.UUID) error {
	assignees, _, err := s.approvalEngine().Enrich(ctx, approvalrepo.SubjectPoster, lineageID)
	if err != nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	approved := false
	dto.Reviewers = make([]models.ReviewerDTO, 0, len(assignees))
	for _, a := range assignees {
		kind := models.ReviewerKindOptional
		if a.Kind == approvalrepo.KindMandatory {
			kind = models.ReviewerKindPRAdmin
			if a.Status == approvalrepo.StatusApproved || a.Status == approvalrepo.StatusSkipped {
				approved = true
			}
		}
		var userID uuid.UUID
		name := ""
		email := ""
		if a.UserID != nil {
			userID = *a.UserID
			if a.UserName != nil {
				name = *a.UserName
			} else {
				name, _ = s.store.GetPosterRepo().GetUserName(ctx, userID)
			}
			if a.UserEmail != nil {
				email = *a.UserEmail
			}
		}
		status := a.Status
		dto.Reviewers = append(dto.Reviewers, models.ReviewerDTO{
			UserID:    userID,
			Name:      name,
			Email:     email,
			Kind:      kind,
			Status:    status,
			Reason:    a.Reason,
			DecidedAt: a.DecidedAt,
		})
	}
	dto.ReviewSummary = &models.ReviewSummaryDTO{
		PRAdminApprovalRequired: true,
		PRAdminApproved:         approved,
	}
	return nil
}

func (s *impl) mapAttachmentsWithURL(ctx context.Context, rows []repo.Attachment) []models.AttachmentDTO {
	out := make([]models.AttachmentDTO, 0, len(rows))
	for _, a := range rows {
		dto := models.AttachmentDTO{
			ID:         a.ID,
			Name:       a.Name,
			Kind:       a.Kind,
			StorageKey: a.StorageKey,
			SizeBytes:  a.SizeBytes,
			Dimensions: a.Dimensions,
			UploadedBy: a.UploadedBy,
			CreatedAt:  a.CreatedAt,
		}
		if url, exp, err := s.store.GetPosterRepo().PresignDownload(ctx, a.StorageKey); err == nil {
			dto.DownloadURL = &url
			dto.ExpiresAt = &exp
		}
		out = append(out, dto)
	}
	return out
}

func (s *impl) mapTimeline(ctx context.Context, rows []repo.TimelineEvent) []models.TimelineDTO {
	out := make([]models.TimelineDTO, 0, len(rows))
	for _, t := range rows {
		name, email := s.lookupUserDisplay(ctx, t.ActorUserID)
		out = append(out, models.TimelineDTO{
			ID:          t.ID,
			Version:     t.Version,
			Kind:        t.Kind,
			Message:     t.Message,
			Detail:      t.Detail,
			ActorUserID: t.ActorUserID,
			ActorName:   name,
			ActorEmail:  email,
			OccurredAt:  t.OccurredAt,
		})
	}
	return out
}

func sortHeadsByUpdatedAt(rows []repo.Poster) {
	sort.SliceStable(rows, func(i, j int) bool {
		return rows[i].UpdatedAt.After(rows[j].UpdatedAt)
	})
}

func filterHeads(rows []repo.Poster, query models.ListPostersQuery) []repo.Poster {
	out := make([]repo.Poster, 0, len(rows))
	q := strings.ToLower(query.Q)
	for _, row := range rows {
		if query.Status != "" && row.Status != query.Status {
			continue
		}
		if query.PosterType != "" && row.PosterType != query.PosterType {
			continue
		}
		if query.AudienceType != "" {
			if row.AudienceType == nil || *row.AudienceType != query.AudienceType {
				continue
			}
		}
		if q != "" {
			hay := strings.ToLower(row.Title + " " + row.Details + " " + row.VenueName)
			if row.EventName != nil {
				hay += " " + strings.ToLower(*row.EventName)
			}
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, row)
	}
	return out
}

func canEditStatus(status string) bool {
	switch status {
	case models.StatusDraft, models.StatusInReview, models.StatusRejected, models.StatusApproved:
		return true
	default:
		return false
	}
}

func nowUTC() time.Time { return time.Now().UTC() }

func ptr(s string) *string { return &s }
