package accounts

import (
	"testing"
)

func TestNewServiceRefusesIncompleteOrInvalidDeps(t *testing.T) {
	complete := func() Deps {
		return Deps{
			Store:          newFakeStore(),
			Now:            (&testClock{current: testStart}).now,
			Random:         newTestRandom(),
			HashIterations: testHashIterations,
			HashSlots:      testHashSlots,
		}
	}
	rows := []struct {
		name   string
		mutate func(*Deps)
	}{
		{name: "missing store", mutate: func(d *Deps) { d.Store = nil }},
		{name: "missing clock", mutate: func(d *Deps) { d.Now = nil }},
		{name: "missing random source", mutate: func(d *Deps) { d.Random = nil }},
		{name: "zero iterations", mutate: func(d *Deps) { d.HashIterations = 0 }},
		{name: "zero slots", mutate: func(d *Deps) { d.HashSlots = 0 }},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			deps := complete()
			row.mutate(&deps)
			if _, err := NewService(deps); err == nil {
				t.Fatal("NewService accepted invalid deps")
			}
		})
	}
}
