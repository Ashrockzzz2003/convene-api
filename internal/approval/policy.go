package approval

import (
	"fmt"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

const (
	PolicyPosterDefault       = "poster_default"
	PolicyProcurementDefault  = "procurement_default"
	PolicyBillDefault         = "bill_default"

	OrgFromSubjectOrgID         = "org_id"
	OrgFromSubjectVerticalOrgID = "vertical_org_id"
)

type OrgRef struct {
	Slug        string `koanf:"slug"`
	FromSubject string `koanf:"from_subject"`
}

type StageDef struct {
	Org                 OrgRef `koanf:"org"`
	Role                string `koanf:"role"`
	SkipIfProposerHolds bool   `koanf:"skip_if_proposer_holds"`
	GatesStatus         bool   `koanf:"gates_status"`
}

type OptionalDef struct {
	Allowed     bool `koanf:"allowed"`
	GatesStatus bool `koanf:"gates_status"`
}

type PolicyDef struct {
	SubjectType string      `koanf:"subject_type"`
	Stages      []StageDef  `koanf:"stages"`
	Optional    OptionalDef `koanf:"optional"`
}

type policiesFile struct {
	Policies map[string]PolicyDef `koanf:"policies"`
}

type Catalog struct {
	policies map[string]PolicyDef
}

func Load(path string) (*Catalog, error) {
	k := koanf.New(".")
	if err := k.Load(file.Provider(path), yaml.Parser()); err != nil {
		return nil, fmt.Errorf("load approval policies: %w", err)
	}
	var raw policiesFile
	if err := k.Unmarshal("", &raw); err != nil {
		return nil, fmt.Errorf("parse approval policies: %w", err)
	}
	if len(raw.Policies) == 0 {
		return nil, fmt.Errorf("approval policies file has no policies")
	}
	for key, p := range raw.Policies {
		if p.SubjectType == "" {
			return nil, fmt.Errorf("policy %s: subject_type required", key)
		}
		for i, stage := range p.Stages {
			if stage.Role == "" {
				return nil, fmt.Errorf("policy %s stage %d: role required", key, i)
			}
			if stage.Org.Slug == "" && stage.Org.FromSubject == "" {
				return nil, fmt.Errorf("policy %s stage %d: org.slug or org.from_subject required", key, i)
			}
		}
	}
	return &Catalog{policies: raw.Policies}, nil
}

func (c *Catalog) Policy(key string) (PolicyDef, bool) {
	p, ok := c.policies[key]
	return p, ok
}

var globalCatalog *Catalog

func SetGlobal(c *Catalog) { globalCatalog = c }

func Global() *Catalog { return globalCatalog }
