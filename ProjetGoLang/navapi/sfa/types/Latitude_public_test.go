package types

func (this *Latitude) EqualsInDeg(o float64) bool {
	var lat *Latitude = NewLatitude()
	lat.SetDeg(o)
	return this.Equals(lat)
}
