package poster

import (
	"testing"

	repo "github.com/IAmRiteshKoushik/convene-platform/internal/datarepo/poster"
	models "github.com/IAmRiteshKoushik/convene-platform/internal/models/poster"
	"github.com/google/uuid"
)

func TestPickListAttachment_PrefersNewestImage(t *testing.T) {
	old := repo.Attachment{ID: uuid.MustParse("0198c2d1-0000-7000-8000-000000000001"), Kind: models.AttachmentImage, Name: "old.png"}
	pdf := repo.Attachment{ID: uuid.MustParse("0198c2d1-0000-7000-8000-000000000002"), Kind: "PDF", Name: "brief.pdf"}
	newest := repo.Attachment{ID: uuid.MustParse("0198c2d1-0000-7000-8000-000000000003"), Kind: models.AttachmentImage, Name: "new.jpg"}
	got := pickListAttachment([]repo.Attachment{old, pdf, newest})
	if len(got) != 1 || got[0].Name != "new.jpg" {
		t.Fatalf("got %+v", got)
	}
}

func TestPickListAttachment_FallsBackToLastFile(t *testing.T) {
	pdf := repo.Attachment{ID: uuid.MustParse("0198c2d1-0000-7000-8000-000000000002"), Kind: "PDF", Name: "brief.pdf"}
	got := pickListAttachment([]repo.Attachment{pdf})
	if len(got) != 1 || got[0].Name != "brief.pdf" {
		t.Fatalf("got %+v", got)
	}
	if pickListAttachment(nil) != nil {
		t.Fatal("empty should be nil")
	}
}
