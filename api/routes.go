package lmapi

const (
	RouteExampleUnsecureRoute       = "./example-unsecure"
	RouteExampleUnsecureRouteMethod = "./example-unsecure-method"
	//
	RouteLicenseProviders     = "/license-providers"
	RouteLicenseResources     = "/license-resources"
	RouteLicensesDef          = "/licenses-def"
	RouteUsersSubscriptions   = "/users-subscriptions"
	RouteUsersSubscriptionsId = "/users-subscriptions/{id}"
	//
	RouteUsersSubscriptionsResourcesInstances                   = "/users-subscriptions/{id}/resources-instances"
	RouteUsersSubscriptionsResourcesInstancesId                 = "/users-subscriptions/{id}/resources-instances/{resource_identifier}"
	RouteUsersSubscriptionsFindLastActiveByOwnerAndResources    = "/users-subscriptions-find-last-active-by-owner-and-resources"
	RouteUsersSubscriptionsFindLastActiveByInstanceAndResources = "/users-subscriptions-find-last-active-by-instance-and-resources"
	RouteUsersSubscriptionsFindLastActiveByInstance             = "/users-subscriptions-find-last-active-by-instance"
	RouteUsersSubscriptionsExpire                               = "/users-subscriptions-expire"
	//
	// RouteLicenseOwners = "/license-owners"
)
