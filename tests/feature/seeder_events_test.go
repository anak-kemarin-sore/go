package feature_test

import (
	"testing"

	"go.laravel.com/eventtest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestDatabaseSeederDoesNotDispatchModelEvents(t *testing.T) {
	client := tests.New(t)
	events := eventtest.New(client)

	client.Command("db:seed").AssertSuccessful()

	events.AssertNotDispatched(func(model.Created[models.User]) bool { return true })
}
