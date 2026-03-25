package domain

import "github.com/edgepoint/edgepoint/internal/db/sqlcdb"

var runTransitions = map[sqlcdb.RunStatus]map[sqlcdb.RunStatus]bool{
	sqlcdb.RunStatusQueued: {sqlcdb.RunStatusProvisioning: true, sqlcdb.RunStatusCanceled: true},
	sqlcdb.RunStatusProvisioning: {
		sqlcdb.RunStatusRunning: true, sqlcdb.RunStatusFailed: true, sqlcdb.RunStatusTimedOut: true, sqlcdb.RunStatusCanceled: true,
		sqlcdb.RunStatusPassed: true, sqlcdb.RunStatusPartialFailure: true,
	},
	sqlcdb.RunStatusRunning: {sqlcdb.RunStatusPassed: true, sqlcdb.RunStatusFailed: true, sqlcdb.RunStatusTimedOut: true, sqlcdb.RunStatusPartialFailure: true, sqlcdb.RunStatusCanceled: true},
}

var targetTransitions = map[sqlcdb.RunTargetStatus]map[sqlcdb.RunTargetStatus]bool{
	sqlcdb.RunTargetStatusQueued: {sqlcdb.RunTargetStatusProvisioning: true, sqlcdb.RunTargetStatusCanceled: true},
	sqlcdb.RunTargetStatusProvisioning: {sqlcdb.RunTargetStatusAwaitingAgent: true, sqlcdb.RunTargetStatusFailed: true, sqlcdb.RunTargetStatusTimedOut: true, sqlcdb.RunTargetStatusCanceled: true},
	sqlcdb.RunTargetStatusAwaitingAgent: {sqlcdb.RunTargetStatusRunning: true, sqlcdb.RunTargetStatusTimedOut: true, sqlcdb.RunTargetStatusCanceled: true},
	sqlcdb.RunTargetStatusRunning: {sqlcdb.RunTargetStatusPassed: true, sqlcdb.RunTargetStatusFailed: true, sqlcdb.RunTargetStatusTimedOut: true, sqlcdb.RunTargetStatusTeardown: true, sqlcdb.RunTargetStatusCanceled: true},
	sqlcdb.RunTargetStatusTeardown: {sqlcdb.RunTargetStatusTerminated: true},
}

func CanTransitionRun(from, to sqlcdb.RunStatus) bool {
	if from == to {
		return true
	}
	return runTransitions[from][to]
}

func CanTransitionTarget(from, to sqlcdb.RunTargetStatus) bool {
	if from == to {
		return true
	}
	return targetTransitions[from][to]
}