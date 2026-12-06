package postermodels

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	v "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
)

const (
	OrgSlugPR = "pr"

	StatusDraft     = "DRAFT"
	StatusInReview  = "IN_REVIEW"
	StatusApproved  = "APPROVED"
	StatusRejected  = "REJECTED"
	StatusCancelled = "CANCELLED"

	TypeBanner         = "BANNER"
	TypeFlex           = "FLEX"
	TypeStandee        = "STANDEE"
	TypeBackdrop       = "BACKDROP"
	TypeDigitalDisplay = "DIGITAL_DISPLAY"
	TypeSocial         = "SOCIAL"
	TypeBadge          = "BADGE"
	TypeSignage        = "SIGNAGE"
	TypeIDCard         = "ID_CARD"

	AudienceTypeStudent  = "STUDENT"
	AudienceTypeFaculty  = "FACULTY"
	AudienceTypeIndustry = "INDUSTRY"
	AudienceTypeOther    = "OTHER"

	// Conference-role audiences (same catalog as staff.conference_role).
	AudienceTypePaperAuthor              = "PAPER_AUTHOR"
	AudienceTypeWorkingGroup             = "WORKING_GROUP"
	AudienceTypeKeynoteSpeaker           = "KEYNOTE_SPEAKER"
	AudienceTypeConferenceChair          = "CONFERENCE_CHAIR"
	AudienceTypeProgramChair             = "PROGRAM_CHAIR"
	AudienceTypeLocalOrganizingChair     = "LOCAL_ORGANIZING_CHAIR"
	AudienceTypePublicationChair         = "PUBLICATION_CHAIR"
	AudienceTypeSponsorshipIndustryChair = "SPONSORSHIP_INDUSTRY_CHAIR"
	AudienceTypeWorkshopChair            = "WORKSHOP_CHAIR"
	AudienceTypeWorkingGroupChair        = "WORKING_GROUP_CHAIR"
	AudienceTypePostersChair             = "POSTERS_CHAIR"
	AudienceTypeWebsiteChair             = "WEBSITE_CHAIR"
	AudienceTypeOutreachSocialMediaChair = "OUTREACH_SOCIAL_MEDIA_CHAIR"
	AudienceTypeLocalOrganizingCommittee = "LOCAL_ORGANIZING_COMMITTEE"
	AudienceTypeSteeringCommittee        = "STEERING_COMMITTEE"

	AttachmentImage  = "IMAGE"
	AttachmentPDF    = "PDF"
	AttachmentVector = "VECTOR"

	TimelineCreated         = "CREATED"
	TimelineEdited          = "EDITED"
	TimelineVersionUploaded = "VERSION_UPLOADED"
	TimelineStatusChanged   = "STATUS_CHANGED"
	TimelineCommentAdded    = "COMMENT_ADDED"
	TimelineReviewRecorded  = "REVIEW_RECORDED"

	ReviewerKindPRAdmin  = "PR_ADMIN"
	ReviewerKindOptional = "OPTIONAL"

	ReviewerStatusPending  = "PENDING"
	ReviewerStatusApproved = "APPROVED"
	ReviewerStatusRejected = "REJECTED"
	ReviewerStatusSkipped  = "SKIPPED"

	TargetTypePoster = "poster"
)

type AttachmentDTO struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Kind        string     `json:"kind"`
	StorageKey  string     `json:"storage_key"`
	DownloadURL *string    `json:"download_url,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	SizeBytes   *int64     `json:"size_bytes,omitempty"`
	Dimensions  *string    `json:"dimensions,omitempty"`
	UploadedBy  uuid.UUID  `json:"uploaded_by"`
	CreatedAt   time.Time  `json:"created_at"`
}

type AttachmentDownloadDTO struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Kind        string    `json:"kind"`
	DownloadURL string    `json:"download_url"`
	ExpiresAt   time.Time `json:"expires_at"`
}

type CommentDTO struct {
	ID           uuid.UUID `json:"id"`
	AuthorUserID uuid.UUID `json:"author_user_id"`
	AuthorName   string    `json:"author_name,omitempty"`
	AuthorEmail  string    `json:"author_email,omitempty"`
	Body         string    `json:"body"`
	CreatedAt    time.Time `json:"created_at"`
}

type TimelineDTO struct {
	ID          uuid.UUID `json:"id"`
	Version     int       `json:"version"`
	Kind        string    `json:"kind"`
	Message     string    `json:"message"`
	Detail      *string   `json:"detail,omitempty"`
	ActorUserID uuid.UUID `json:"actor_user_id"`
	ActorName   string    `json:"actor_name,omitempty"`
	ActorEmail  string    `json:"actor_email,omitempty"`
	OccurredAt  time.Time `json:"occurred_at"`
}

type AllotmentSummaryDTO struct {
	ID          uuid.UUID `json:"id"`
	OrgMemberID uuid.UUID `json:"org_member_id"`
	Title       string    `json:"title"`
	Description *string   `json:"description,omitempty"`
	Status      string    `json:"status"`
}

type StatusSummaryDTO struct {
	ID        uuid.UUID `json:"id"`
	Message   string    `json:"message"`
	Severity  string    `json:"severity"`
	CreatedAt time.Time `json:"created_at"`
}

type ReviewSummaryDTO struct {
	PRAdminApprovalRequired bool `json:"pr_admin_approval_required"`
	PRAdminApproved         bool `json:"pr_admin_approved"`
}

type ReviewerDTO struct {
	UserID    uuid.UUID  `json:"user_id"`
	Name      string     `json:"name,omitempty"`
	Email     string     `json:"email,omitempty"`
	Kind      string     `json:"kind"`
	Status    string     `json:"status"`
	Reason    *string    `json:"reason,omitempty"`
	DecidedAt *time.Time `json:"decided_at,omitempty"`
}

type PosterDTO struct {
	ID                uuid.UUID             `json:"id"`
	Version           int                   `json:"version"`
	OrgID             uuid.UUID             `json:"org_id"`
	VenueID           *uuid.UUID            `json:"venue_id,omitempty"`
	EventID           *uuid.UUID            `json:"event_id,omitempty"`
	Title             string                `json:"title"`
	Details           string                `json:"details"`
	PosterType        string                `json:"poster_type"`
	AudienceType      *string               `json:"audience_type,omitempty"`
	Status            string                `json:"status"`
	VenueName         string                `json:"venue_name"`
	EventName         *string               `json:"event_name,omitempty"`
	RequestedByUserID uuid.UUID             `json:"requested_by_user_id"`
	AssignedDesigner  *string               `json:"assigned_designer,omitempty"`
	RejectionReason   *string               `json:"rejection_reason,omitempty"`
	DueAt             *time.Time            `json:"due_at,omitempty"`
	Attachments       []AttachmentDTO       `json:"attachments,omitempty"`
	Comments          []CommentDTO          `json:"comments,omitempty"`
	Timeline          []TimelineDTO         `json:"timeline,omitempty"`
	ReviewSummary     *ReviewSummaryDTO     `json:"review_summary,omitempty"`
	Reviewers         []ReviewerDTO         `json:"reviewers,omitempty"`
	StaffAllotments   []AllotmentSummaryDTO `json:"staff_allotments,omitempty"`
	LatestStatus      *StatusSummaryDTO     `json:"latest_status,omitempty"`
	CreatedAt         time.Time             `json:"created_at"`
	UpdatedAt         time.Time             `json:"updated_at"`
}

type ListPostersResponse struct {
	Posters []PosterDTO `json:"posters"`
}

type ListVersionsResponse struct {
	Versions []PosterDTO `json:"versions"`
}

type ListCommentsResponse struct {
	Comments []CommentDTO `json:"comments"`
}

type ListTimelineResponse struct {
	Timeline []TimelineDTO `json:"timeline"`
}

func ParsePosterID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid poster id")
	}
	return id, nil
}

func ParseAttachmentID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid attachment id")
	}
	return id, nil
}

func ParseVersion(raw string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n < 1 {
		return 0, fmt.Errorf("invalid version")
	}
	return n, nil
}

type ListPostersQuery struct {
	VenueID      *uuid.UUID
	EventID      *uuid.UUID
	Status       string
	PosterType   string
	AudienceType string
	Q            string
}

func ParseListPostersQuery(q url.Values) (ListPostersQuery, error) {
	out := ListPostersQuery{
		Status:       strings.ToUpper(strings.TrimSpace(q.Get("status"))),
		PosterType:   strings.ToUpper(strings.TrimSpace(q.Get("poster_type"))),
		AudienceType: strings.ToUpper(strings.TrimSpace(q.Get("audience_type"))),
		Q:            strings.TrimSpace(q.Get("q")),
	}
	if raw := strings.TrimSpace(q.Get("venue_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return out, fmt.Errorf("invalid venue_id")
		}
		out.VenueID = &id
	}
	if raw := strings.TrimSpace(q.Get("event_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return out, fmt.Errorf("invalid event_id")
		}
		out.EventID = &id
	}
	if out.Status != "" {
		if err := validateStatus(out.Status); err != nil {
			return out, err
		}
	}
	if out.PosterType != "" {
		if err := validatePosterType(out.PosterType); err != nil {
			return out, err
		}
	}
	if out.AudienceType != "" {
		if err := validateAudienceType(out.AudienceType); err != nil {
			return out, err
		}
	}
	return out, nil
}

type CreatePosterRequest struct {
	Title            string     `json:"title"`
	Details          string     `json:"details"`
	PosterType       string     `json:"poster_type"`
	AudienceType     *string    `json:"audience_type"`
	VenueID          *uuid.UUID `json:"venue_id"`
	EventID          *uuid.UUID `json:"event_id"`
	AssignedDesigner *string    `json:"assigned_designer"`
	DueAt            *time.Time `json:"due_at"`
}

func (r *CreatePosterRequest) Validate() error {
	r.Title = strings.TrimSpace(r.Title)
	r.Details = strings.TrimSpace(r.Details)
	r.PosterType = strings.ToUpper(strings.TrimSpace(r.PosterType))
	if r.AssignedDesigner != nil {
		s := strings.TrimSpace(*r.AssignedDesigner)
		r.AssignedDesigner = &s
	}
	if err := v.ValidateStruct(r,
		v.Field(&r.Title, v.Required.Error("title is required")),
		v.Field(&r.PosterType, v.Required.Error("poster_type is required")),
	); err != nil {
		return err
	}
	if err := validatePosterType(r.PosterType); err != nil {
		return err
	}
	normalized, err := NormalizeAudienceForPosterType(r.PosterType, r.AudienceType)
	if err != nil {
		return err
	}
	r.AudienceType = normalized
	return nil
}

type UpdatePosterRequest struct {
	Title            *string    `json:"title"`
	Details          *string    `json:"details"`
	PosterType       *string    `json:"poster_type"`
	AudienceType     *string    `json:"audience_type"`
	AssignedDesigner *string    `json:"assigned_designer"`
	DueAt            *time.Time `json:"due_at"`
	// UpdateLinks applies VenueID/EventID (nil clears). Needed because JSON null
	// can't be distinguished from "field omitted" on *uuid.UUID alone.
	UpdateLinks bool       `json:"update_links"`
	VenueID     *uuid.UUID `json:"venue_id"`
	EventID     *uuid.UUID `json:"event_id"`
}

func (r *UpdatePosterRequest) Validate() error {
	if r.Title == nil && r.Details == nil && r.PosterType == nil && r.AudienceType == nil &&
		r.AssignedDesigner == nil && r.DueAt == nil && !r.UpdateLinks {
		return fmt.Errorf("at least one field is required")
	}
	if r.Title != nil {
		s := strings.TrimSpace(*r.Title)
		if s == "" {
			return fmt.Errorf("title cannot be empty")
		}
		r.Title = &s
	}
	if r.Details != nil {
		s := strings.TrimSpace(*r.Details)
		r.Details = &s
	}
	if r.PosterType != nil {
		s := strings.ToUpper(strings.TrimSpace(*r.PosterType))
		if err := validatePosterType(s); err != nil {
			return err
		}
		r.PosterType = &s
	}
	if r.AudienceType != nil {
		s := strings.ToUpper(strings.TrimSpace(*r.AudienceType))
		if s == "" {
			empty := ""
			r.AudienceType = &empty
		} else {
			if err := validateAudienceType(s); err != nil {
				return err
			}
			r.AudienceType = &s
		}
	}
	if r.AssignedDesigner != nil {
		s := strings.TrimSpace(*r.AssignedDesigner)
		r.AssignedDesigner = &s
	}
	return nil
}

type RejectPosterRequest struct {
	Reason string `json:"reason"`
}

func (r *RejectPosterRequest) Validate() error {
	r.Reason = strings.TrimSpace(r.Reason)
	return v.ValidateStruct(r, v.Field(&r.Reason, v.Required.Error("reason is required")))
}

type CreateCommentRequest struct {
	Body string `json:"body"`
}

func (r *CreateCommentRequest) Validate() error {
	r.Body = strings.TrimSpace(r.Body)
	return v.ValidateStruct(r, v.Field(&r.Body, v.Required.Error("body is required")))
}

type AddReviewersRequest struct {
	UserIDs []uuid.UUID `json:"user_ids"`
}

func (r *AddReviewersRequest) Validate() error {
	if len(r.UserIDs) == 0 {
		return fmt.Errorf("user_ids is required")
	}
	return nil
}

func ParseUserID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid user id")
	}
	return id, nil
}

type PersonDTO struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Email string    `json:"email"`
}

type SearchPeopleResponse struct {
	People []PersonDTO `json:"people"`
}

func ParseSearchPeopleQuery(q url.Values) string {
	return strings.TrimSpace(q.Get("q"))
}

type UploadAttachmentInput struct {
	Name        string
	Kind        string
	ContentType string
	SizeBytes   int64
	Dimensions  *string
	Body        []byte
}

// PresignAttachmentRequest starts a direct client→object-store attachment upload.
type PresignAttachmentRequest struct {
	Name        string  `json:"name"`
	Kind        string  `json:"kind"`
	ContentType string  `json:"content_type"`
	Dimensions  *string `json:"dimensions,omitempty"`
}

func (r *PresignAttachmentRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return fmt.Errorf("name is required")
	}
	if strings.TrimSpace(r.ContentType) == "" {
		return fmt.Errorf("content_type is required")
	}
	kind := strings.ToUpper(strings.TrimSpace(r.Kind))
	if kind == "" {
		kind = AttachmentImage
	}
	return ValidateAttachmentKind(kind)
}

// PresignAttachmentResponse tells the client how to PUT the file.
type PresignAttachmentResponse struct {
	AttachmentID uuid.UUID           `json:"attachment_id"`
	StorageKey   string              `json:"storage_key"`
	URL          string              `json:"url"`
	Method       string              `json:"method"`
	Headers      map[string][]string `json:"headers"`
	ExpiresAt    time.Time           `json:"expires_at"`
	Name         string              `json:"name"`
	Kind         string              `json:"kind"`
	ContentType  string              `json:"content_type"`
	Dimensions   *string             `json:"dimensions,omitempty"`
}

// ConfirmAttachmentRequest finalizes an attachment after client PUT.
type ConfirmAttachmentRequest struct {
	AttachmentID uuid.UUID `json:"attachment_id"`
	StorageKey   string    `json:"storage_key"`
	Name         string    `json:"name"`
	Kind         string    `json:"kind"`
	ContentType  string    `json:"content_type"`
	Dimensions   *string   `json:"dimensions,omitempty"`
}

func (r *ConfirmAttachmentRequest) Validate() error {
	if r.AttachmentID == uuid.Nil {
		return fmt.Errorf("attachment_id is required")
	}
	if strings.TrimSpace(r.StorageKey) == "" {
		return fmt.Errorf("storage_key is required")
	}
	if strings.TrimSpace(r.Name) == "" {
		return fmt.Errorf("name is required")
	}
	return ValidateAttachmentKind(r.Kind)
}

func validatePosterType(t string) error {
	switch t {
	case TypeBanner, TypeFlex, TypeStandee, TypeBackdrop, TypeDigitalDisplay, TypeSocial, TypeBadge, TypeSignage, TypeIDCard:
		return nil
	default:
		return fmt.Errorf("invalid poster_type")
	}
}

func validateAudienceType(t string) error {
	switch t {
	case AudienceTypeStudent, AudienceTypeFaculty, AudienceTypeIndustry, AudienceTypeOther,
		AudienceTypePaperAuthor, AudienceTypeWorkingGroup, AudienceTypeKeynoteSpeaker,
		AudienceTypeConferenceChair, AudienceTypeProgramChair, AudienceTypeLocalOrganizingChair,
		AudienceTypePublicationChair, AudienceTypeSponsorshipIndustryChair, AudienceTypeWorkshopChair,
		AudienceTypeWorkingGroupChair, AudienceTypePostersChair, AudienceTypeWebsiteChair,
		AudienceTypeOutreachSocialMediaChair, AudienceTypeLocalOrganizingCommittee,
		AudienceTypeSteeringCommittee:
		return nil
	default:
		return fmt.Errorf("invalid audience_type")
	}
}

// NormalizeAudienceForPosterType requires audience for ID_CARD and forces null otherwise.
func NormalizeAudienceForPosterType(posterType string, audience *string) (*string, error) {
	raw := ""
	if audience != nil {
		raw = strings.ToUpper(strings.TrimSpace(*audience))
	}
	if posterType == TypeIDCard {
		if raw == "" {
			return nil, fmt.Errorf("audience_type is required for ID_CARD")
		}
		if err := validateAudienceType(raw); err != nil {
			return nil, err
		}
		return &raw, nil
	}
	if raw != "" {
		return nil, fmt.Errorf("audience_type is only allowed for ID_CARD")
	}
	return nil, nil
}

func validateStatus(s string) error {
	switch s {
	case StatusDraft, StatusInReview, StatusApproved, StatusRejected, StatusCancelled:
		return nil
	default:
		return fmt.Errorf("invalid status")
	}
}

func ValidateAttachmentKind(k string) error {
	switch strings.ToUpper(strings.TrimSpace(k)) {
	case AttachmentImage, AttachmentPDF, AttachmentVector:
		return nil
	default:
		return fmt.Errorf("invalid attachment kind")
	}
}
