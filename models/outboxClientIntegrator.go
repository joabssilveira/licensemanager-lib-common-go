package lmmodels

import dcmodels "github.com/joabssilveira/datacenter-lib-common-go/models"

// tipos de outbox_events
// subsistemas podem extender seus tipos
const (
	OutboxEventTypeLmClientIntegratorSubscriptionCreate                 dcmodels.OutboxEventType = "lmci:subscription_create"                   // solicitando um novo
	OutboxEventTypeLmClientIntegratorSubscriptionResourceInstanceAssign dcmodels.OutboxEventType = "lmci:subscription_resource_instance_assign" // solicitando um novo
)

// payload de cada tipo que vai no campo "payload" do registro no banco da tabela outbox_events
// subsistemas podem extender seus payload de acordo com seus OutboxEventType
type OutboxEventPayloadLmClientIntegratorSubscriptionCreate struct {
	UserSubscriptionPostPayload
}

type OutboxEventPayloadLmClientIntegratorSubscriptionResourceInstanceAssign struct {
	UserSubscriptionInstancePostPayload

	SubscriptionUuid string `json:"subscriptionUuid"`
}
