package driver

type DriverProfileDTO struct {
	FullName       string `json:"full_name" validate:"required"`
	ProfilePicture string `json:"profile_picture,omitempty"`
	LicenseNumber  string `json:"license_number" validate:"required"`
	CitizenshipID  string `json:"citizenship_id" validate:"required"`
	Status         string `json:"status" validate:"required,oneof=active inactive suspended"`
}
