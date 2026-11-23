package navLibs

import (
	"encoding/json"
	"fmt"
)

// Contrat d'entrée : ce que VOTRE package exige pour fonctionner

type Position struct {
	lat  Latitude
	long Longitude
}

func (this Position) Latitude() *Latitude {
	return &this.lat
}

func (this Position) Longitude() *Longitude {
	return &this.long
}

func NewPosition(lat *Latitude, long *Longitude) *Position {
	var retour Position = Position{
		lat:  *lat,
		long: *long,
	}
	return &retour
}

func (this Position) String() string {
	return fmt.Sprintf("%s, %s", this.lat.String(), this.long.String())
}

func (c Position) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Lat  Latitude  `json:"lat"`
		Long Longitude `json:"lon"`
	}{
		Lat:  c.lat,
		Long: c.long,
	})
}

func (c *Position) UnmarshalJSON(data []byte) error {
	var aux struct {
		Lat  *Latitude  `json:"lat"`
		Long *Longitude `json:"lon"`
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if aux.Lat == nil || aux.Long == nil {
		return fmt.Errorf("les champs lat et lon sont requis")
	}

	*c = Position{
		lat:  *aux.Lat,
		long: *aux.Long,
	}
	return nil
}
