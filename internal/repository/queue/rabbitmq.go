package queue

type rabbitmq struct {
	ch any
}

func NewRabbitmqRepository(ch any) Repository {
	return &rabbitmq{
		ch: ch,
	}
}
