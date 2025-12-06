package comparison

import (
	"columnar-indexed-contracts/database"
)

type DatabaseComparer struct {
	managers []database.DbManager
}

type CompareCriteria interface {
	Compare(managers []database.DbManager) error
}

func (c DatabaseComparer) Run(criteria CompareCriteria) error {
	criteria.Compare(c.managers)

	return nil
}
