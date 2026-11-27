package types

import "navapi/internal/private_types"

var (
	W sensLongitude = sensLongitude{Sens: private_types.West}
	E sensLongitude = sensLongitude{Sens: private_types.Est}
	N sensLat       = sensLat{Sens: private_types.Nord}
	S sensLat       = sensLat{Sens: private_types.Sud}
)
