package rider

type RiderProfileDTO struct {
	Name             string `json:"name" validate:"required"`
	EmergencyContact string `json:"emergency_contact" validate:"required,e164"`
	ProfilePicture   string `json:"profile_picture,omitempty"`
}

type PickupLocation struct {
	Latitude  float64 `json:"lat"`
	Longitude float64 `json:"lng"`
}

type DropoffLocation struct {
	Latitude  float64 `json:"lat"`
	Longitude float64 `json:"lng"`
}

type RideRequestDTO struct {
	PickupLocation  PickupLocation  `json:"pickup_location" validate:"required"`
	DropoffLocation DropoffLocation `json:"dropoff_location" validate:"required"`
}
