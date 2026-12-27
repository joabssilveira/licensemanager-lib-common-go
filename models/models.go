package lmmodels

import (
	dcmodels "github.com/joabssilveira/datacenter-lib-common-go/models"

	"github.com/shopspring/decimal"
)

// subdoc
type LicenseProviderWebhook struct {
	Uuid string `json:"uuid,omitempty"`
	Url  string `json:"url,omitempty"`
}

type LicenseProvider struct {
	dcmodels.Model

	Tags              string            `json:"tags,omitempty"`
	WorkgroupUnitUuid string            `json:"workgroupUnitUuid"`       // Primary key one to one
	WorkgroupUnit     interface{}       `json:"workgroupUnit,omitempty"` // Virtual master external datacenter (WorkgroupUnit)
	Resources         []LicenseResource `json:"resources,omitempty"`     // Virtual children
	LicensesDef       []LicenseDef      `json:"licensesDef,omitempty"`   // Virtual children

	// como é subdoc, mesmo que use o gorm no futuro nao teremos problemas
	Webhooks *[]LicenseProviderWebhook `json:"webhooks,omitempty"`
}

func (LicenseProvider) TableName() string {
	return "lm.license_providers"
}

type LicenseCycleType int

const (
	// Sem limite de tempo (vitalicio)
	LicenseCycleTypeUnlimited LicenseCycleType = 0

	// Com limite de tempo
	LicenseCycleTypeLimitTime LicenseCycleType = 1

	// Com limite de tempo mas renovavel
	LicenseCycleTypeRecurringLimitTime LicenseCycleType = 2

	// Mensal contados a partir da data de aquisicao
	LicenseCycleTypeRecurringMonthlyFixedDay LicenseCycleType = 3

	// Mensal com dia fixo escolhido pelo usuario
	LicenseCycleTypeRecurringMonthlyUserDay LicenseCycleType = 4

	// Anual contados a partir da data de aquisicao
	LicenseCycleTypeRecurringYearlyFixedDayAndMonth LicenseCycleType = 5
)

// def

type LicenseDefCycleTypeData struct {
	Type LicenseCycleType `json:"type"`

	// Usado em limitTime e recurringLimitTime
	DurationInSeconds *int64 `json:"durationInSeconds,omitempty"`
}

type LicenseDefCycleTypeDataUnlimited = LicenseDefCycleTypeData
type LicenseDefCycleTypeDataLimitTime = LicenseDefCycleTypeData
type LicenseDefCycleTypeDataRecurringLimitTime = LicenseDefCycleTypeData
type LicenseDefCycleTypeDataRecurringMonthlyFixedDay = LicenseDefCycleTypeData
type LicenseDefCycleTypeDataRecurringMonthlyUserDay = LicenseDefCycleTypeData
type LicenseDefCycleTypeDataRecurringYearlyFixedDayAndMonth = LicenseDefCycleTypeData

type LicenseResourceMeasurementType int

const (
	LicenseResourceMeasurementTypeMetered          LicenseResourceMeasurementType = 1
	LicenseResourceMeasurementTypeMeteredUnlimited LicenseResourceMeasurementType = 2
)

type ResourceMeasurementTypeOption struct {
	Desc string `json:"desc"`
}

var LicenseResourceMeasurementTypeOptions = map[LicenseResourceMeasurementType]ResourceMeasurementTypeOption{
	LicenseResourceMeasurementTypeMetered: {
		Desc: "Quantidade limitada",
	},
	LicenseResourceMeasurementTypeMeteredUnlimited: {
		Desc: "Quantidade ilimitada",
	},
}

type LicenseResource struct {
	dcmodels.Model

	Uuid                  string                         `json:"uuid"`
	AliasID               string                         `json:"aliasId"`
	Description           string                         `json:"description"`
	AdditionalDescription string                         `json:"additionalDescription,omitempty"`
	Tags                  string                         `json:"tags,omitempty"`
	MeasurementType       LicenseResourceMeasurementType `json:"measurementType"`

	ProviderUuid string           `json:"providerUuid"`
	Provider     *LicenseProvider `json:"provider,omitempty"` // Virtual master
}

func (LicenseResource) TableName() string {
	return "lm.license_resources"
}

// subdoc
type LicenseDefResource struct {
	ResourceAliasID string           `json:"resourceAliasId"`
	MaxCount        *int             `json:"maxCount,omitempty"` // Apenas para recurso mensuravel (metered)
	Resource        *LicenseResource `json:"resource,omitempty"` // Virtual
}

type LicenseDefScope int

const (
	LicenseDefScopePublic     LicenseDefScope = 1
	LicenseDefScopeRestricted LicenseDefScope = 2
)

type LicenseDef struct {
	dcmodels.Model

	Uuid                          string                  `json:"uuid"`
	Description                   string                  `json:"description"`
	CycleTypeData                 LicenseDefCycleTypeData `json:"cycleTypeData"` // Subdoc
	Resources                     []LicenseDefResource    `json:"resources"`     // Subdoc, precisam ser do mesmo provider
	Value                         *decimal.Decimal        `json:"value,omitempty"`
	Tags                          string                  `json:"tags,omitempty"`
	Scope                         LicenseDefScope         `json:"scope"`
	MaxPerUser                    *int                    `json:"maxPerUser,omitempty"`
	DefaultUserSubscriptionStatus UserSubscriptionStatus  `json:"defaultUserSubscriptionStatus,omitempty"`
	AllowChangeValue              *bool                   `json:"allowChangeValue,omitempty"`

	ProviderUuid string           `json:"providerUuid"`
	Provider     *LicenseProvider `json:"provider,omitempty"` // Virtual master
}

func (LicenseDef) TableName() string {
	return "lm.licenses_def"
}

type UserLicenseCycleTypeData struct {
	Type LicenseCycleType `json:"type"`

	StartAtDateUnix   *int64 `json:"startAtDateUnix,omitempty"`
	EndAtDateUnix     *int64 `json:"endAtDateUnix,omitempty"`
	NextRenewDateUnix *int64 `json:"nextRenewDateUnix,omitempty"`
	Day               *int   `json:"day,omitempty"` // Apenas para recurringMonthlyUserDay
}

type UserLicenseCycleTypeDataUnlimited = UserLicenseCycleTypeData
type UserLicenseCycleTypeDataLimitTime = UserLicenseCycleTypeData
type UserLicenseCycleTypeDataRecurringLimitTime = UserLicenseCycleTypeData
type UserLicenseCycleTypeDataRecurringMonthlyFixedDay = UserLicenseCycleTypeData
type UserLicenseCycleTypeDataRecurringMonthlyUserDay = UserLicenseCycleTypeData
type UserLicenseCycleTypeDataRecurringYearlyFixedDayAndMonth = UserLicenseCycleTypeData

type UserSubscriptionResourceInstanceType string

const (
	UserSubscriptionResourceInstanceTypeUnknown     UserSubscriptionResourceInstanceType = "unknown"
	UserSubscriptionResourceInstanceTypeDcWorkgroup UserSubscriptionResourceInstanceType = "dcworkgroup"
)

// subdoc
type UserSubscriptionResourceInstance struct {
	Uuid                       string                               `json:"uuid"`
	ResourceAliasID            string                               `json:"resourceAliasId"`
	ResourceInstanceIdentifier string                               `json:"resourceInstanceIdentifier"`
	ResourceInstanceType       UserSubscriptionResourceInstanceType `json:"resourceInstanceType"`
	Description                string                               `json:"description"`
}

type UserSubscriptionStatus string

const (
	UserSubscriptionStatusPending      UserSubscriptionStatus = "pending"
	UserSubscriptionStatusTrial        UserSubscriptionStatus = "trial"
	UserSubscriptionStatusActive       UserSubscriptionStatus = "active"
	UserSubscriptionStatusGrace_period UserSubscriptionStatus = "grace_period"
	UserSubscriptionStatusSuspended    UserSubscriptionStatus = "suspended"
	UserSubscriptionStatusCanceled     UserSubscriptionStatus = "canceled"
	UserSubscriptionStatusExpired      UserSubscriptionStatus = "expired"
	UserSubscriptionStatusRevoked      UserSubscriptionStatus = "revoked"
)

type UserSubscription struct {
	dcmodels.Model

	Uuid string `json:"uuid"`

	AgentUuid string             `json:"agentUuid"`
	AgentType dcmodels.AgentType `json:"agentType"`
	Agent     *dcmodels.Agent    `json:"agent,omitempty"` // UserSharedData | IntegrationClient

	OwnerUuid string                   `json:"ownerUuid"`       // UserSharedData.uuid
	Owner     *dcmodels.UserSharedData `json:"owner,omitempty"` // UserSharedData

	AcquiringDateUnix int64 `json:"acquiringDateUnix"`

	LicenseDefUuid     string                              `json:"licenseDefUuid"`
	LicenseDefSnapshot LicenseDef                          `json:"licenseDefSnapshot"`
	Value              *decimal.Decimal                    `json:"value,omitempty"`
	CycleTypeData      UserLicenseCycleTypeData            `json:"cycleTypeData"` // Subdoc
	ResourcesInstances *[]UserSubscriptionResourceInstance `json:"resourcesInstances"`

	Status UserSubscriptionStatus `json:"status,omitempty"`
	Tags   string                 `json:"tags,omitempty"`
}

func (UserSubscription) TableName() string {
	return "lm.user_subscriptions"
}

func (s *UserSubscription) ToDcStatus() dcmodels.LicenseSubscriptionStatus {
	switch s.Status {
	case UserSubscriptionStatusPending:
		return dcmodels.LicenseSubscriptionStatusPending
	case UserSubscriptionStatusTrial:
		return dcmodels.LicenseSubscriptionStatusTrial
	case UserSubscriptionStatusActive:
		return dcmodels.LicenseSubscriptionStatusActive
	case UserSubscriptionStatusGrace_period:
		return dcmodels.LicenseSubscriptionStatusGrace_period
	case UserSubscriptionStatusSuspended:
		return dcmodels.LicenseSubscriptionStatusSuspended
	case UserSubscriptionStatusCanceled:
		return dcmodels.LicenseSubscriptionStatusCanceled
	case UserSubscriptionStatusExpired:
		return dcmodels.LicenseSubscriptionStatusExpired
	case UserSubscriptionStatusRevoked:
		return dcmodels.LicenseSubscriptionStatusRevoked
	default:
		return dcmodels.LicenseSubscriptionStatusPending
	}
}

//

type CheckLicensePayloadAliasItem struct {
	IDs       []string `json:"ids"`
	Providers []string `json:"providers"`
}

type CheckLicensePayloadItem struct {
	IDs     []string                       `json:"ids"`
	Aliases []CheckLicensePayloadAliasItem `json:"aliases"`
}

type CheckLicensePayload []CheckLicensePayloadItem

type CheckLicenseResponseItemStatus string

const (
	CheckLicenseResponseItemStatusActive   CheckLicenseResponseItemStatus = "active"
	CheckLicenseResponseItemStatusExpired  CheckLicenseResponseItemStatus = "expired"
	CheckLicenseResponseItemStatusCanceled CheckLicenseResponseItemStatus = "canceled"
	CheckLicenseResponseItemStatusPending  CheckLicenseResponseItemStatus = "pending"
)

type CheckLicenseResponseItem struct {
	ID     string                         `json:"id"`
	Status CheckLicenseResponseItemStatus `json:"status"`
}

type CheckLicenseResponse []CheckLicenseResponseItem
