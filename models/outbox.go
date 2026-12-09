package lmmodels

import dcmodels "github.com/joabssilveira/datacenter-lib-common-go/models"

// tipos de outbox_events
// subsistemas podem extender seus tipos
const (
	OutboxEventTypeLmSubscriptionSaved dcmodels.OutboxEventType = "lm:subscription_saved" // notificando que foi atualizado (criado ou alterado)
)

// payload de cada tipo que vai no campo "payload" do registro no banco da tabela outbox_events
// subsistemas podem extender seus payload de acordo com seus OutboxEventType

type OutboxEventPayloadLmSubscriptionSaved struct {
	Uuid string `json:"uuid"`
}
