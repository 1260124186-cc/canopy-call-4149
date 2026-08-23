package policy

type Coordinates struct {
	Latitude  float64
	Longitude float64
}

func (c Coordinates) Valid() bool {
	return c.Latitude >= -90 && c.Latitude <= 90 && c.Longitude >= -180 && c.Longitude <= 180
}
func (c Coordinates) Hemisphere() string {
	if c.Latitude >= 0 {
		return "north"
	}
	return "south"
}
func (c Coordinates) EastWest() string {
	if c.Longitude >= 0 {
		return "east"
	}
	return "west"
}
func (c Coordinates) Rounded() Coordinates {
	return Coordinates{Latitude: float64(int(c.Latitude*1000)) / 1000, Longitude: float64(int(c.Longitude*1000)) / 1000}
}
func (c Coordinates) Equal(other Coordinates) bool {
	return c.Latitude == other.Latitude && c.Longitude == other.Longitude
}
