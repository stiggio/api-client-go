package stigg

// ConsumeCreditInput is bound in .gqlgenc.yml instead of generated. The API made idempotencyKey optional, and
// gqlgenc would turn it into *string, which changes every Go call site. This copy keeps today's shape until that
// change is decided. A field the API adds to ConsumeCreditInput must be added here by hand.
type ConsumeCreditInput struct {
	// The amount of credits to consume
	Amount float64 `json:"amount"`
	// Optional timestamp the consumption is attributed to
	CreatedAt *string `json:"createdAt,omitempty"`
	// The credit currency (custom currency refId) to consume from
	CurrencyID string `json:"currencyId"`
	// The customer to consume credits from (refId)
	CustomerID string `json:"customerId"`
	// Optional dimensions describing the consumption
	Dimensions map[string]interface{} `json:"dimensions,omitempty"`
	// The unique identifier for the environment
	EnvironmentID *string `json:"environmentId,omitempty"`
	// A unique key used to deduplicate the consumption
	IdempotencyKey string `json:"idempotencyKey"`
	// Optional resource (refId) the consumption is attributed to
	ResourceID *string `json:"resourceId,omitempty"`
}
