package statistics

type Statistic interface {
	Name() string
	Result() string
}
