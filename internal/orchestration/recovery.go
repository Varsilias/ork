package orchestration

import (
	"fmt"

	"ork/pkg/state"
)

const forceDownLastResortHint = "If teardown keeps failing and you accept possible leaked resources, run `ork down -e <env-id> --force`."

func upActionForExistingComponent(componentState state.ComponentState, options UpOptions) (existingComponentAction, error) {
	switch componentState.Status {
	case state.StatusApplied:
		if options.Reapply {
			return existingComponentApply, nil
		}
		return existingComponentSkip, nil
	case state.StatusDestroying:
		return "", fmt.Errorf("component %q was destroying in a previous run; run `ork down -e <env-id>` to finish cleanup before applying. %s", componentState.Name, forceDownLastResortHint)
	case state.StatusFailed:
		if componentState.Stage.IsDestroyStage() {
			return "", fmt.Errorf("component %q failed during %s in a previous run; run `ork down -e <env-id>` to finish cleanup before applying. %s", componentState.Name, componentState.Stage, forceDownLastResortHint)
		}
		return existingComponentApply, nil
	default:
		return existingComponentApply, nil
	}
}
