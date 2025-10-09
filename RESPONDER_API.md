# Responder API Documentation

## Overview
Responders are emergency response personnel (doctors, firefighters, police, NGOs, volunteers) who can respond to emergencies. They are stored in Firebase Authentication and Firestore at `responders/{uid}`.

## Database Structure

### Responders Collection
Path: `responders/{uid}`

Each responder document contains:
```json
{
  "id": "firebase-uid-here",
  "name": "Dr. Sarah Smith",
  "email": "dr.sarah@hospital.com",
  "phone": "+1234567891",
  "type": "Doctor",
  "radius": 10.5,
  "coordinates": {
    "latitude": 40.7128,
    "longitude": -74.0060
  }
}
```

## Responder Types

- `Doctor` - Medical professionals
- `Firefighter` - Fire department personnel
- `Police` - Law enforcement officers
- `NGO` - NGO representatives
- `Volunteer` - Volunteer responders

## API Endpoints

### 1. Create Responder
**POST** `/create-responder`

Creates a responder in:
- Firebase Authentication
- Firestore Database (`responders/{uid}`)
- In-memory cache (for quick access)

Sets custom claims including responder details and `role: "responder"`.

**Request:**
```json
{
  "name": "Dr. Sarah Smith",
  "email": "dr.sarah@hospital.com",
  "phone": "+1234567891",
  "type": "Doctor",
  "radius": 10.5,
  "coordinates": {
    "latitude": 40.7128,
    "longitude": -74.0060
  },
  "password": "securePassword123"
}
```

**Response:**
```json
{
  "responder": {
    "id": "firebase-uid",
    "name": "Dr. Sarah Smith",
    "email": "dr.sarah@hospital.com",
    "phone": "+1234567891",
    "type": "Doctor",
    "radius": 10.5,
    "coordinates": {
      "latitude": 40.7128,
      "longitude": -74.0060
    }
  },
  "token": "firebase-custom-token-here"
}
```

### 2. List All Responders
**GET** `/responders`

Fetches all responders from Firestore database.

**Response:**
```json
[
  {
    "id": "uid-1",
    "name": "Dr. Sarah Smith",
    "email": "dr.sarah@hospital.com",
    "phone": "+1234567891",
    "type": "Doctor",
    "radius": 10.5,
    "coordinates": {
      "latitude": 40.7128,
      "longitude": -74.0060
    }
  },
  {
    "id": "uid-2",
    "name": "Firefighter Tom Williams",
    "email": "tom.williams@firestation.com",
    "phone": "+1234567893",
    "type": "Firefighter",
    "radius": 12.0,
    "coordinates": {
      "latitude": 34.0522,
      "longitude": -118.2437
    }
  }
]
```

### 3. Get Single Responder
**GET** `/responders/{uid}`

Fetches a specific responder from Firestore by their UID.

**Example:** `GET /responders/abc123xyz456`

**Response:**
```json
{
  "id": "abc123xyz456",
  "name": "Dr. Sarah Smith",
  "email": "dr.sarah@hospital.com",
  "phone": "+1234567891",
  "type": "Doctor",
  "radius": 10.5,
  "coordinates": {
    "latitude": 40.7128,
    "longitude": -74.0060
  }
}
```

**Error Response (404):**
```json
{
  "error": "responder not found: document not found"
}
```

## Custom Claims for Responders

When a responder is created, their Firebase token includes these custom claims:

```javascript
{
  "name": "Dr. Sarah Smith",
  "phone": "+1234567891",
  "type": "Doctor",
  "radius": 10.5,
  "coordinates": {
    "latitude": 40.7128,
    "longitude": -74.0060
  },
  "role": "responder",
  "isResponder": true
}
```

These claims enable:
- Role-based access control
- Location-based emergency matching
- Type-specific emergency routing

## Testing with PowerShell

### Create a Doctor Responder
```powershell
curl -X POST http://localhost:8080/create-responder `
  -H "Content-Type: application/json" `
  -d '{
    \"name\": \"Dr. Sarah Smith\",
    \"email\": \"dr.sarah@hospital.com\",
    \"phone\": \"+1234567891\",
    \"type\": \"Doctor\",
    \"radius\": 10.5,
    \"coordinates\": {
      \"latitude\": 40.7128,
      \"longitude\": -74.0060
    },
    \"password\": \"securePassword123\"
  }'
```

### Create a Police Responder
```powershell
curl -X POST http://localhost:8080/create-responder `
  -H "Content-Type: application/json" `
  -d '@example-create-responder-police.json'
```

### List All Responders
```powershell
curl http://localhost:8080/responders
```

### Get Specific Responder
```powershell
curl http://localhost:8080/responders/YOUR_RESPONDER_UID_HERE
```

## Use Cases

### 1. Emergency Matching
The `radius` and `coordinates` fields enable location-based matching:
- Find responders within X km of an emergency
- Filter by responder type based on emergency type
- Prioritize closest available responders

### 2. Role-Based Access
Custom claims allow:
- Different UI for responders vs regular users
- Access to emergency management features
- Responder-specific notifications

### 3. Type-Specific Routing
- `Medical` emergencies → `Doctor` responders
- `Fire` emergencies → `Firefighter` responders
- `Police` emergencies → `Police` responders
- Multi-responder emergencies (e.g., accidents)

## Field Descriptions

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `name` | string | Yes | Full name of the responder |
| `email` | string | Yes | Email address (used for authentication) |
| `phone` | string | Yes | Contact phone number |
| `type` | ResponderType | Yes | Type of responder (Doctor, Firefighter, Police, NGO, Volunteer) |
| `radius` | number | Yes | Service radius in kilometers |
| `coordinates` | object | Yes | Geographic location |
| `coordinates.latitude` | number | Yes | Latitude coordinate |
| `coordinates.longitude` | number | Yes | Longitude coordinate |
| `password` | string | Yes | Password for authentication (not stored in database) |

## Example Integration

### Client-Side (React/JavaScript)
```javascript
// Create a responder
async function createResponder(responderData) {
  const response = await fetch('http://localhost:8080/create-responder', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(responderData)
  });
  
  const { responder, token } = await response.json();
  
  // Sign in with custom token
  await signInWithCustomToken(auth, token);
  
  return responder;
}

// Get responders near location
async function getNearbyResponders(lat, lng, radiusKm, type) {
  const responders = await fetch('http://localhost:8080/responders')
    .then(r => r.json());
  
  // Filter by distance and type
  return responders.filter(r => {
    const distance = calculateDistance(lat, lng, 
      r.coordinates.latitude, r.coordinates.longitude);
    return distance <= radiusKm && 
           (type ? r.type === type : true);
  });
}
```

## Security Considerations

1. **Authentication Required**: In production, protect these endpoints with authentication
2. **Role Verification**: Verify user role before allowing responder registration
3. **Location Privacy**: Consider privacy implications of storing exact coordinates
4. **Validation**: Validate responder types, radius ranges, and coordinate bounds
5. **Rate Limiting**: Prevent abuse of responder creation endpoint

## Next Steps

1. **Add Update Endpoint**: `PUT /responders/{uid}` to update responder details
2. **Add Delete Endpoint**: `DELETE /responders/{uid}` to deactivate responders
3. **Add Search**: Filter responders by type, location, availability
4. **Add Availability Status**: Track online/offline/busy status
5. **Add Emergency Assignment**: Link responders to active emergencies
