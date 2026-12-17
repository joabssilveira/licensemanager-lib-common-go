package lmworkgroupmodels

import (
	"sort"

	dcmodels "github.com/joabssilveira/datacenter-lib-common-go/models"
	lmmodels "github.com/joabssilveira/licensemanager-lib-common-go/models"
)

// o datacenter nao conhece os detalhes do licensemanager: em Workgroup.LicenseData ele so tem
// o status da licenca e um "Data" livre (LicenseData.Data).
// o licensemanager (agent) grava nesse "Data" a projecao da assinatura abaixo para que as aplicacoes
// que usam o grupo de trabalho (front) saibam o que a licenca ativa libera, sem precisar consultar o licensemanager.
// sincronizado com licensemanager-lib-common-ts/src/models/workgroup/licenseData.ts

// LicenseDataSubscription é a projecao da assinatura (lmmodels.UserSubscription) que fica em Workgroup.LicenseData.Data.
// Os nomes dos campos (json) sao os mesmos da assinatura. Para expor outro campo basta adiciona-lo aqui (e no ts).
// Dados do dono/valor (agent, owner, value, tags) e resourcesInstances nao fazem parte de proposito:
// os demais usuarios do grupo nao devem enxerga-los.
type LicenseDataSubscription struct {
	Uuid               string                            `json:"uuid"`
	Status             lmmodels.UserSubscriptionStatus   `json:"status"`
	LicenseDefUuid     string                            `json:"licenseDefUuid"`
	CycleTypeData      lmmodels.UserLicenseCycleTypeData `json:"cycleTypeData"`
	LicenseDefSnapshot LicenseDataLicenseDef             `json:"licenseDefSnapshot"`
}

// LicenseDataLicenseDef é a projecao de lmmodels.LicenseDef (licenseDefSnapshot da assinatura)
type LicenseDataLicenseDef struct {
	Uuid        string                        `json:"uuid"`
	Description string                        `json:"description"`
	Resources   []lmmodels.LicenseDefResource `json:"resources"` // sem o virtual Resource
}

// NewLicenseData monta o dcmodels.LicenseData do workgroup a partir da assinatura
func NewLicenseData(s *lmmodels.UserSubscription) dcmodels.LicenseData {
	// slice vazio (e nao nil) para serializar como [] e nao null
	resources := make([]lmmodels.LicenseDefResource, 0, len(s.LicenseDefSnapshot.Resources))
	for _, r := range s.LicenseDefSnapshot.Resources {
		resources = append(resources, lmmodels.LicenseDefResource{
			ResourceAliasID: r.ResourceAliasID,
			MaxCount:        r.MaxCount,
		})
	}

	// ordem estavel: uma simples troca de ordem nao deve ser vista como mudanca
	sort.Slice(resources, func(i, j int) bool {
		return resources[i].ResourceAliasID < resources[j].ResourceAliasID
	})

	return dcmodels.LicenseData{
		LicenseSubscriptionStatus: s.ToDcStatus(),
		Data: LicenseDataSubscription{
			Uuid:           s.Uuid,
			Status:         s.Status,
			LicenseDefUuid: s.LicenseDefUuid,
			CycleTypeData:  s.CycleTypeData,
			LicenseDefSnapshot: LicenseDataLicenseDef{
				Uuid:        s.LicenseDefSnapshot.Uuid,
				Description: s.LicenseDefSnapshot.Description,
				Resources:   resources,
			},
		},
	}
}
