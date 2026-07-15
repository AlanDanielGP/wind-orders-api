package seed

import _ "embed"

// ProductsSQL is an idempotent product seed.
//
//go:embed products.sql
var ProductsSQL string
