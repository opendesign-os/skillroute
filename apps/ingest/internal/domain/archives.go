package domain

import (
	"context"
)

type Archive struct{}

func (a Archive) Kind() string {
	return "zip"
}

func (a Archive) Read(_ context.Context, request Request) (Snapshot, error) {
	entries, err := Unzip(request.Body)
	return Snapshot{Origin: Origin{Kind: a.Kind()}, Entries: entries}, err
}
