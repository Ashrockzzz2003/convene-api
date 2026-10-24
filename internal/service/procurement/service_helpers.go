package procurement

import (
	"context"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/IAmRiteshKoushik/convene-platform/internal/approval"
	"github.com/IAmRiteshKoushik/convene-platform/internal/custerr"
	approvalrepo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/approval"
	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/procurement"
	authmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/auth"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/procurement"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/idutils"
	"github.com/google/uuid"
)

func nowUTC() time.Time { return time.Now().UTC() }

func toACLPrincipal(p authmodels.AuthenticatedPrincipal) acl.Principal {
	ms := make([]acl.Membership, 0, len(p.Memberships))
	for _, m := range p.Memberships {
		ms = append(ms, acl.Membership{OrgID: m.OrgID, OrgSlug: m.OrgSlug, Role: m.Role})
	}
	return acl.Principal{
		UserID:                  p.UserID,
		IsPlatformAdministrator: p.IsPlatformAdministrator,
		IsGeneralAdmin:          p.IsGeneralAdmin,
		Memberships:             ms,
	}
}

func (s *impl) canAuthorize(principal authmodels.AuthenticatedPrincipal, permission string, orgID *uuid.UUID) bool {
	return acl.Global().Authorize(toACLPrincipal(principal), permission, orgID)
}

func (s *impl) authorize(principal authmodels.AuthenticatedPrincipal, permission string, orgID *uuid.UUID) error {
	if s.canAuthorize(principal, permission, orgID) {
		return nil
	}
	return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
}

func (s *impl) anyMembership(principal authmodels.AuthenticatedPrincipal) bool {
	return principal.IsPlatformAdministrator || principal.IsGeneralAdmin || len(principal.Memberships) > 0
}

func (s *impl) isOrgAdmin(principal authmodels.AuthenticatedPrincipal, orgID uuid.UUID) bool {
	if principal.IsPlatformAdministrator || principal.IsGeneralAdmin {
		return true
	}
	for _, m := range principal.Memberships {
		if m.OrgID == orgID && m.Role == acl.RoleAdmin {
			return true
		}
	}
	return false
}

func (s *impl) requireProcurement(ctx context.Context, id uuid.UUID) (*repo.Procurement, error) {
	row, err := s.store.GetProcurementRepo().GetProcurementByID(ctx, id)
	if err != nil {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	if row == nil {
		return nil, custerr.NewBasicAppError(custerr.ERR_CODE_RESOURCE_NOT_FOUND, custerr.ERR_KIND_NOT_EXIST)
	}
	return row, nil
}

// authorizeRead: proposers see their own; finance/vertical admins see org scope;
// members do not see others' proposals.
func (s *impl) authorizeRead(principal authmodels.AuthenticatedPrincipal, row *repo.Procurement) error {
	if principal.IsPlatformAdministrator || principal.IsGeneralAdmin {
		return nil
	}
	if row.RequestedByUserID == principal.UserID {
		return nil
	}
	if s.isOrgAdmin(principal, row.OrgID) || s.isOrgAdmin(principal, row.VerticalOrgID) {
		return nil
	}
	return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_FORBIDDEN)
}

func (s *impl) approvalEngine() *approval.Engine {
	return approval.NewEngine(s.store.GetApprovalRepo(), approval.Global())
}

func (s *impl) appendTimeline(ctx context.Context, procurementID uuid.UUID, kind, message string, detail *string, actor uuid.UUID, at time.Time) error {
	_, err := s.store.GetProcurementRepo().InsertTimeline(ctx, idutils.NewUUID(), procurementID, kind, message, detail, actor, at)
	if err != nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	return nil
}

func (s *impl) appendBillTimeline(ctx context.Context, billID uuid.UUID, kind, message string, detail *string, actor uuid.UUID, at time.Time) error {
	_, err := s.store.GetProcurementRepo().InsertBillTimeline(ctx, idutils.NewUUID(), billID, kind, message, detail, actor, at)
	if err != nil {
		return custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	return nil
}

func mapProcurement(row *repo.Procurement) models.ProcurementDTO {
	return models.ProcurementDTO{
		ID:                row.ID,
		OrgID:             row.OrgID,
		VerticalOrgID:     row.VerticalOrgID,
		VenueID:           row.VenueID,
		EventID:           row.EventID,
		Title:             row.Title,
		Description:       row.Description,
		AmountCents:       row.AmountCents,
		Status:            row.Status,
		RequestedByUserID: row.RequestedByUserID,
		RejectionReason:   row.RejectionReason,
		CreatedAt:         row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
	}
}

func (s *impl) lookupUserDisplay(ctx context.Context, userID uuid.UUID) (name, email string) {
	u, err := s.store.GetStaffRepo().GetUserByID(ctx, userID)
	if err != nil || u == nil {
		return "", ""
	}
	return u.Name, u.EmailNormalized
}

func (s *impl) enrichProcurement(ctx context.Context, row *repo.Procurement) (models.ProcurementDTO, error) {
	dto := mapProcurement(row)
	assignees, _, err := s.approvalEngine().Enrich(ctx, approvalrepo.SubjectProcurement, row.ID)
	if err != nil {
		return dto, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	dto.Reviewers, dto.ReviewSummary = mapAssignees(assignees)

	comments, err := s.store.GetProcurementRepo().ListComments(ctx, row.ID)
	if err != nil {
		return dto, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	dto.Comments = make([]models.CommentDTO, 0, len(comments))
	for _, c := range comments {
		name, email := s.lookupUserDisplay(ctx, c.AuthorUserID)
		dto.Comments = append(dto.Comments, models.CommentDTO{
			ID: c.ID, AuthorUserID: c.AuthorUserID, AuthorName: name, AuthorEmail: email,
			Body: c.Body, CreatedAt: c.CreatedAt,
		})
	}

	timeline, err := s.store.GetProcurementRepo().ListTimeline(ctx, row.ID)
	if err != nil {
		return dto, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	dto.Timeline = make([]models.TimelineDTO, 0, len(timeline))
	for _, t := range timeline {
		name, email := s.lookupUserDisplay(ctx, t.ActorUserID)
		dto.Timeline = append(dto.Timeline, models.TimelineDTO{
			ID: t.ID, Kind: t.Kind, Message: t.Message, Detail: t.Detail,
			ActorUserID: t.ActorUserID, ActorName: name, ActorEmail: email, OccurredAt: t.OccurredAt,
		})
	}

	bills, err := s.store.GetProcurementRepo().ListBillHeadsByProcurementID(ctx, row.ID)
	if err != nil {
		return dto, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	receipt, heads := receiptFromHeads(bills)
	applySettlement(&dto, row, receipt, heads)
	dto.Bills = make([]models.BillDTO, 0, len(bills))
	for i := range bills {
		b, err := s.mapBillDTO(ctx, &bills[i])
		if err != nil {
			return dto, err
		}
		dto.Bills = append(dto.Bills, b)
	}
	return dto, nil
}

func mapAssignees(assignees []approvalrepo.Assignee) ([]models.ReviewerDTO, *models.ReviewSummaryDTO) {
	out := make([]models.ReviewerDTO, 0, len(assignees))
	summary := &models.ReviewSummaryDTO{}
	var current *int32
	allDone := true
	foundMandatory := false
	for _, a := range assignees {
		dto := models.ReviewerDTO{
			UserID: a.UserID, Kind: a.Kind, OrgSlug: a.OrgSlug, RoleName: a.RoleName,
			Stage: a.Stage, Status: a.Status, Reason: a.Reason, DecidedAt: a.DecidedAt,
		}
		if a.UserName != nil {
			dto.Name = *a.UserName
		}
		if a.UserEmail != nil {
			dto.Email = *a.UserEmail
		}
		out = append(out, dto)
		if a.Kind != approvalrepo.KindMandatory {
			continue
		}
		foundMandatory = true
		if a.Stage != nil && *a.Stage == 0 && (a.Status == approvalrepo.StatusApproved || a.Status == approvalrepo.StatusSkipped) {
			summary.FinanceApproved = true
		}
		if a.Stage != nil && *a.Stage == 1 && a.Status == approvalrepo.StatusSkipped {
			summary.VerticalSkipped = true
		}
		if a.Status == approvalrepo.StatusPending && !a.Skipped {
			allDone = false
			if current == nil || (a.Stage != nil && *a.Stage < *current) {
				current = a.Stage
			}
		}
		if a.Status != approvalrepo.StatusApproved && a.Status != approvalrepo.StatusSkipped {
			allDone = false
		}
	}
	summary.CurrentStage = current
	summary.MandatoryDone = foundMandatory && allDone && current == nil
	return out, summary
}

func (s *impl) mapBillDTO(ctx context.Context, b *repo.Bill) (models.BillDTO, error) {
	dto := models.BillDTO{
		ID: b.LineageID, LineageID: b.LineageID, Version: b.Version, VersionRowID: b.ID,
		ProcurementID: b.ProcurementID, OrgID: b.OrgID, VerticalOrgID: b.VerticalOrgID,
		FileName: b.FileName, FileType: b.FileType, StorageKey: b.StorageKey,
		SizeBytes: b.SizeBytes, AmountCents: b.AmountCents, Status: b.Status,
		UploadedByUserID: b.UploadedByUserID, RejectionReason: b.RejectionReason,
		CreatedAt: b.CreatedAt, UpdatedAt: b.UpdatedAt,
	}
	if url, exp, err := s.store.GetProcurementRepo().PresignDownload(ctx, b.StorageKey); err == nil {
		dto.DownloadURL = &url
		dto.ExpiresAt = &exp
	}
	assignees, _, err := s.approvalEngine().Enrich(ctx, approvalrepo.SubjectBill, b.LineageID)
	if err != nil {
		return dto, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	dto.Reviewers, dto.ReviewSummary = mapAssignees(assignees)
	timeline, err := s.store.GetProcurementRepo().ListBillTimelineByLineageID(ctx, b.LineageID)
	if err != nil {
		return dto, custerr.NewBasicAppError(custerr.ERR_CODE_DEF_INTERNAL, custerr.ERR_KIND_INTERNAL).
			SetCustAppError(custerr.SetErr(err))
	}
	dto.Timeline = make([]models.TimelineDTO, 0, len(timeline))
	for _, t := range timeline {
		name, email := s.lookupUserDisplay(ctx, t.ActorUserID)
		dto.Timeline = append(dto.Timeline, models.TimelineDTO{
			ID: t.ID, Kind: t.Kind, Message: t.Message, Detail: t.Detail,
			ActorUserID: t.ActorUserID, ActorName: name, ActorEmail: email, OccurredAt: t.OccurredAt,
		})
	}
	return dto, nil
}

func toStageChoices(in []models.StageAssigneeDTO) []approval.StageAssigneeChoice {
	out := make([]approval.StageAssigneeChoice, 0, len(in))
	for _, s := range in {
		out = append(out, approval.StageAssigneeChoice{Stage: s.Stage, UserID: s.UserID})
	}
	return out
}
