package lmmodels

import dcmodels "github.com/joabssilveira/datacenter-lib-common-go/models"

type HubSettingsLm dcmodels.HubSettings

const (
	HubSettingsLmUserRegisterSubscription HubSettingsLm = "lm-user-register-subscription"
	HubSettingsLmResourceWorkgroup        HubSettingsLm = "lm-resource-workgroup"
)

type HubSettingsGroupLm dcmodels.HubSettingsGroup

const (
	HubSettingsGroupLicenseManager HubSettingsGroupLm = "license-manager"
)

type HubSettingLmUserRegisterSubscription = dcmodels.HubSetting[
	HubSettingsLm,
	HubSettingsGroupLm,

	// TODO:
	// StrictOmit<IUserSubscriptionPostPayload, 'ownerUuid' | 'resourcesInstances'>[]
	[]UserSubscriptionPostPayload,
]

type HubSettingLmResourceWorkgroup = dcmodels.HubSetting[
	HubSettingsLm,
	HubSettingsGroupLm,
	[]string, // IDs dos aliases de recursos que liberam um grupo de trabalho
]
