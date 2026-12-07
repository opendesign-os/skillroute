package rest

type Output[T any] struct {
	Body T
}

func Respond[T any](body T, err error) (*Output[T], error) {
	if err != nil {
		return nil, err
	}
	return &Output[T]{Body: body}, nil
}

func Done(err error) (*struct{}, error) {
	return nil, err
}
