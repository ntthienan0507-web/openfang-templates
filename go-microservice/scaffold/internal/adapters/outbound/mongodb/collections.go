// collections.go implements mongodb package logic for {{SERVICE}} (internal/adapters/outbound/mongodb/collections.go).
package mongodb

import "strings"

// TODO: Replace with your domain collection names.
// Each collection function takes an isoCode for multi-tenant support and returns the collection name.

// Example:
// func collectionExample(isoCode string) string { return strings.ToLower(isoCode) + "_example" }
// func collectionAnotherEntity(isoCode string) string { return strings.ToLower(isoCode) + "_another_entity" }

func collectionExample(isoCode string) string {
	return strings.ToLower(isoCode) + "_example"
}
