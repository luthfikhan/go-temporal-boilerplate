//go:build wireinject
// +build wireinject

package main

import (
	"context"
	"scheduler-service/configs"
	"scheduler-service/infras/temporal"
	"scheduler-service/scheduler"
	"scheduler-service/scheduler/example"
	"scheduler-service/scheduler/example/activity"
	"scheduler-service/workers"

	schWorker "scheduler-service/workers/scheduler"

	"github.com/google/wire"
)

// Wiring for configurations.
var configurations = wire.NewSet(
	configs.Get,
)

// Wiring for persistences.
var infrastructures = wire.NewSet(
	temporal.NewClient,
)

// var extAuthDomain = wire.NewSet()

// var extDomains = wire.NewSet(
// 	extAuthDomain,
// )

var exampleDomain = wire.NewSet(
	example.New,
	activity.New,
)

// Activities
var domains = wire.NewSet(
	exampleDomain,
)

// Workers
var schedulerWorker = wire.NewSet(
	schWorker.New,
)

var workersDomains = wire.NewSet(
	wire.Struct(new(workers.Workers), "*"),
	schedulerWorker,
	workers.New,
)

func InitializeSchedulers(ctx context.Context) *scheduler.Scheduler {
	wire.Build(
		// configurations
		configurations,
		// infrastructures
		infrastructures,
		// External domain
		// extDomains,
		// workers
		workersDomains,
		// domains
		domains,
		// schedulers
		scheduler.New,
	)
	return &scheduler.Scheduler{}
}
