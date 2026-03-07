package limits

const (
	FreeDailyApplications = 2
	PaidDailyApplications = 10
)

type Service struct{}

func New() *Service {
	return &Service{}
}
