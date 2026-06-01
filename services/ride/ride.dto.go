package ride

type PickupLocation struct {
	Latitude  float64 `json:"lat"`
	Longitude float64 `json:"lng"`
}

type DropoffLocation struct {
	Latitude  float64 `json:"lat"`
	Longitude float64 `json:"lng"`
}

type RideRequestDTO struct {
	PickupLocation  PickupLocation  `json:"pickup_location"`
	DropoffLocation DropoffLocation `json:"dropoff_location"`
}

type RideDTO struct {
	RiderID        string         `json:"rider_id"`
	RideRequestDTO RideRequestDTO `json:"ride_request"`
	EstimatedFare  float64        `json:"estimated_fare"`
}
