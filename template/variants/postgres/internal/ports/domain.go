package ports

import "github.com/skudra-go/ant"

// Example is a starter entity — rename it (and the example/ repository,
// service, and route package) to your first real domain model, or delete it
// once you've added your own.
type Example struct {
	ant.Base

	Name string `json:"name"`
}

var Examples = ant.Fields[Example]()
