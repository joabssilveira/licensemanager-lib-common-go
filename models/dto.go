package lmmodels

import "github.com/shopspring/decimal"

type UserLicenseCycleTypeDataPostPayload struct {
	Type LicenseCycleType `json:"type"`

	// Usado apenas quando type == LicenseCycleTypeRecurringMonthlyUserDay
	Day *int `json:"day,omitempty"`
}

type UserLicenseCycleTypeDataPostPayloadUnlimited = UserLicenseCycleTypeDataPostPayload
type UserLicenseCycleTypeDataPostPayloadLimitTime = UserLicenseCycleTypeDataPostPayload
type UserLicenseCycleTypeDataPostPayloadRecurringLimitTime = UserLicenseCycleTypeDataPostPayload
type UserLicenseCycleTypeDataPostPayloadRecurringMonthlyFixedDay = UserLicenseCycleTypeDataPostPayload
type UserLicenseCycleTypeDataPostPayloadRecurringMonthlyUserDay = UserLicenseCycleTypeDataPostPayload
type UserLicenseCycleTypeDataPostPayloadRecurringYearlyFixedDayAndMonth = UserLicenseCycleTypeDataPostPayload

type UserSubscriptionPostPayload struct {
	OwnerUuid          string                              `json:"ownerUuid"`
	LicenseDefUuid     string                              `json:"licenseDefUuid"`
	Value              *decimal.Decimal                    `json:"value,omitempty"`
	CycleTypeData      UserLicenseCycleTypeDataPostPayload `json:"cycleTypeData"`
	ResourcesInstances []UserSubscriptionResourceInstance  `json:"resourcesInstances"`
}

//

type UserSubscriptionInstancePostPayload struct {
	ResourceAliasId            string                               `json:"resourceAliasId"`
	ResourceInstanceIdentifier string                               `json:"resourceInstanceIdentifier"`
	ResourceInstanceType       UserSubscriptionResourceInstanceType `json:"resourceInstanceType"`
	Description                string                               `json:"description"`
}
