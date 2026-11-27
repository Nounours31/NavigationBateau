package types

func (this *Longitude) EqualsFromDeg(o float64) bool {
	x := NewLongitude()
	x.SetDeg(o)
	return this.Equals(x)
}
