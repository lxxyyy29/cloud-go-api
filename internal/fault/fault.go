// Package fault holds the simulated fault flag and request counters.
// State is in-memory only: a container restart resets fault to false,
// which is what the HITL container self-healing test relies on.
package fault

import "sync/atomic"

type State struct {
	fault       atomic.Bool
	reqTotal    atomic.Int64
	errTotal    atomic.Int64
	ordersTotal atomic.Int64
}

func (s *State) Fault() bool        { return s.fault.Load() }
func (s *State) SetFault(on bool)   { s.fault.Store(on) }
func (s *State) IncReq()            { s.reqTotal.Add(1) }
func (s *State) IncErr()            { s.errTotal.Add(1) }
func (s *State) IncOrders()         { s.ordersTotal.Add(1) }
func (s *State) ReqTotal() int64    { return s.reqTotal.Load() }
func (s *State) ErrTotal() int64    { return s.errTotal.Load() }
func (s *State) OrdersTotal() int64 { return s.ordersTotal.Load() }
