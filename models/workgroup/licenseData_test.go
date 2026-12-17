package lmworkgroupmodels

import (
	"encoding/json"
	"strings"
	"testing"

	lmmodels "github.com/joabssilveira/licensemanager-lib-common-go/models"
)

func TestNewLicenseData_ProjectsOnlyWhatTheGroupCanSee(t *testing.T) {
	s := &lmmodels.UserSubscription{
		Uuid:      "sub-1",
		Status:    lmmodels.UserSubscriptionStatusActive,
		OwnerUuid: "owner-secret",
		Tags:      "tag-secret",
		LicenseDefSnapshot: lmmodels.LicenseDef{
			Uuid: "def-1",
			Resources: []lmmodels.LicenseDefResource{
				{ResourceAliasID: "b", Resource: &lmmodels.LicenseResource{Description: "resource-secret"}},
				{ResourceAliasID: "a"},
			},
		},
		ResourcesInstances: &[]lmmodels.UserSubscriptionResourceInstance{{ResourceInstanceIdentifier: "other-workgroup"}},
	}

	b, err := json.Marshal(NewLicenseData(s))
	if err != nil {
		t.Fatal(err)
	}
	out := string(b)

	for _, forbidden := range []string{"owner-secret", "tag-secret", "resource-secret", "other-workgroup", "ownerUuid", "resourcesInstances", `"agent`} {
		if strings.Contains(out, forbidden) {
			t.Fatalf("nao deveria ser exposto: %s -> %s", forbidden, out)
		}
	}

	// recursos ordenados por alias
	if !strings.Contains(out, `"resources":[{"resourceAliasId":"a"},{"resourceAliasId":"b"}]`) {
		t.Fatalf("recursos deveriam estar ordenados e sem o virtual resource: %s", out)
	}
}

func TestNewLicenseData_EmptyResourcesIsArray(t *testing.T) {
	b, _ := json.Marshal(NewLicenseData(&lmmodels.UserSubscription{}))
	if !strings.Contains(string(b), `"resources":[]`) {
		t.Fatalf("sem recursos deve serializar como [] e nao null: %s", b)
	}
}
