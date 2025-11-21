package leaderrotation

import (
	"github.com/relab/hotstuff"
	"github.com/relab/hotstuff/modules"
)

func init() {
	modules.RegisterModule("alternating", NewAlternating)
}

type alternating struct {
	configuration modules.Configuration
}

func (rr *alternating) InitModule(mods *modules.Core) {
	mods.Get(&rr.configuration)
}

// GetLeader returns the id of the leader in the given view
func (rr alternating) GetLeader(view hotstuff.View) hotstuff.ID {
	// TODO: does not support reconfiguration
	// assume IDs start at 1
	return chooseAlternating(view)
}

// NewRoundRobin returns a new round-robin leader rotation implementation.
func NewAlternating() modules.LeaderRotation {
	return &alternating{}
}

func chooseAlternating(view hotstuff.View) hotstuff.ID {
	if view % 2 != 0 {
		return hotstuff.ID(1)
	} else {
		return hotstuff.ID(2)
	}
}
