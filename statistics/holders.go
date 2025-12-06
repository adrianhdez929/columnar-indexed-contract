package statistics

import "fmt"

type HoldersStatistics struct {
}

func (s HoldersStatistics) getHoldersCount() int {
	// TODO: Write sql query to search for holders
	return 0
}

func (s HoldersStatistics) Name() string {
	return "Holders Count"
}

func (s HoldersStatistics) Result() string {
	return fmt.Sprintf("%d", s.getHoldersCount())
}
