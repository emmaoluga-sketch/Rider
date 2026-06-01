# Example curl commands

# Register a user
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"user@example.com","password":"secret","role":"rider"}'

# Login (returns token)
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"user@example.com","password":"secret"}'

# Create rider profile (authenticated)
curl -X POST http://localhost:8080/api/v1/riders/profile \
  -H 'Authorization: Bearer <TOKEN>' \
  -H 'Content-Type: application/json' \
  -d '{"name":"John Doe","emergency_contact":"+1234567890"}'

# Request a ride (authenticated)
curl -X POST http://localhost:8080/api/v1/riders/request \
  -H 'Authorization: Bearer <TOKEN>' \
  -H 'Content-Type: application/json' \
  -d '{"pickup_location":{"lat":1.23,"lng":36.82},"dropoff_location":{"lat":1.25,"lng":36.85}}'

# Driver: update location (authenticated)
curl -X POST http://localhost:8080/api/v1/driver/location \
  -H 'Authorization: Bearer <TOKEN>' \
  -H 'Content-Type: application/json' \
  -d '{"lat":1.23,"lng":36.82}'

# Vehicle: create (authenticated)
curl -X POST http://localhost:8080/api/v1/vehicles/ \
  -H 'Authorization: Bearer <TOKEN>' \
  -H 'Content-Type: application/json' \
  -d '{"driver_id":"<DRIVER_UUID>","vehicle_type":"car","brand":"Toyota","model":"Corolla","color":"white","plate_number":"ABC-123"}'

# Vehicle: update
curl -X PUT http://localhost:8080/api/v1/vehicles/ \
  -H 'Authorization: Bearer <TOKEN>' \
  -H 'Content-Type: application/json' \
  -d '{"id":"<VEHICLE_UUID>","vehicle_type":"car","brand":"Toyota","model":"Corolla","color":"black","plate_number":"XYZ-999","is_active":true}'

# Vehicle: change status
curl -X PATCH http://localhost:8080/api/v1/vehicles/status \
  -H 'Authorization: Bearer <TOKEN>' \
  -H 'Content-Type: application/json' \
  -d '{"id":"<VEHICLE_UUID>","is_active":false}'

# Vehicle: delete
curl -X DELETE 'http://localhost:8080/api/v1/vehicles/?id=<VEHICLE_UUID>' \
  -H 'Authorization: Bearer <TOKEN>'
