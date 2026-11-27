package api

import "navapi/sfa/types"

// ==============================================================
type orthoResult struct {
	orthoDistance   types.Distance
	orthoInitialCap types.Cap
	orthoFinalCap   types.Cap
	vertex          types.Position
	waypoints       []types.Position // 3 points intermédiaires (25%, 50%, 75%)
}

func (this orthoResult) Distance() types.Distance {
	return this.orthoDistance
}

func (this orthoResult) InitialCap() types.Cap {
	return this.orthoInitialCap
}

func (this orthoResult) FinalCap() types.Cap {
	return this.orthoFinalCap
}

func (this orthoResult) Vertex() types.Position {
	return this.vertex
}

func (this orthoResult) Waypoints() []types.Position {
	return this.waypoints
}

// ==============================================================
type loxoResult struct {
	loxoDistance types.Distance
	loxoCap      types.Cap
}

func (this loxoResult) Distance() types.Distance {
	return this.loxoDistance
}

func (this loxoResult) Cap() types.Cap {
	return this.loxoCap
}

// ==============================================================
type NavResult struct {
	ortho orthoResult
	loxo  loxoResult
}

func (this NavResult) Ortho() orthoResult {
	return this.ortho
}

func (this NavResult) Loxo() loxoResult {
	return this.loxo
}
