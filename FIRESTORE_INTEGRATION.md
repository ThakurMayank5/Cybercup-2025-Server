# Firestore Database Integration

## Overview
The application stores data in Firestore database with the following collections:
- **Users** at `users/{uid}` - Regular users/victims
- **Responders** at `responders/{uid}` - Emergency responders

## Database Structure

### Users Collection
Path: `users/{uid}`

Each user document contains:
```json
{
  "id": "firebase-uid-here",
  "name": "John Doe",
  "email": "john@example.com",
  "contact": "+1234567890",
  "address": "123 Main St, City, Country",
  "dob": "1990-01-15",
  "priorHealthConditions": "None"
}
```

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

## API Endpoints

### User Endpoints

#### 1. Create User
**POST** `/create-user`

Creates a user in:
- Firebase Authentication
- Firestore Database (`users/{uid}`)
- In-memory cache (for quick access)

Sets custom claims with all user details.

**Request:**
```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "securePassword123",
  "contact": "+1234567890",
  "address": "123 Main St",
  "dob": "1990-01-15",
  "priorHealthConditions": "None",
  "role": "user"
}
```

**Response:**
```json
{
  "user": {
    "id": "firebase-uid",
    "name": "John Doe",
    "email": "john@example.com",
    "contact": "+1234567890",
    "address": "123 Main St",
    "dob": "1990-01-15",
    "priorHealthConditions": "None"
  },
  "token": "firebase-custom-token-here"
}
```

### 2. List All Users
**GET** `/users`

Fetches all users from Firestore database.

**Response:**
```json
[
  {
    "id": "uid-1",
    "name": "John Doe",
    "email": "john@example.com",
    "contact": "+1234567890",
    "address": "123 Main St",
    "dob": "1990-01-15",
    "priorHealthConditions": "None"
  },
  {
    "id": "uid-2",
    "name": "Jane Smith",
    "email": "jane@example.com",
    "contact": "+9876543210",
    "address": "456 Oak Ave",
    "dob": "1985-05-20",
    "priorHealthConditions": "Asthma"
  }
]
```

### 3. Get Single User
**GET** `/users/{uid}`

Fetches a specific user from Firestore by their UID.

**Example:** `GET /users/abc123xyz456`

**Response:**
```json
{
  "id": "abc123xyz456",
  "name": "John Doe",
  "email": "john@example.com",
  "contact": "+1234567890",
  "address": "123 Main St",
  "dob": "1990-01-15",
  "priorHealthConditions": "None"
}
```

**Error Response (404):**
```json
{
  "error": "user not found: document not found"
}
```

## Testing with PowerShell

### Create a User
```powershell
curl -X POST http://localhost:8080/create-user `
  -H "Content-Type: application/json" `
  -d '{
    \"name\": \"Test User\",
    \"email\": \"test@example.com\",
    \"password\": \"testPass123\",
    \"contact\": \"+1234567890\",
    \"address\": \"123 Test St\",
    \"dob\": \"1990-01-01\",
    \"priorHealthConditions\": \"None\",
    \"role\": \"user\"
  }'
```

### List All Users
```powershell
curl http://localhost:8080/users
```

### Get Specific User
```powershell
curl http://localhost:8080/users/YOUR_USER_UID_HERE
```

## Firestore Console

You can view and manage your users in the Firebase Console:
1. Go to https://console.firebase.google.com
2. Select your project
3. Navigate to **Firestore Database**
4. You'll see a `users` collection with documents keyed by UID

## Data Persistence

- **Firebase Auth**: User authentication credentials
- **Firestore**: Persistent user data storage
- **In-Memory Cache**: Fast local access (cleared on server restart)

## Benefits

1. **Persistence**: Data survives server restarts
2. **Scalability**: Firestore scales automatically
3. **Real-time**: Support for real-time listeners (can be added)
4. **Security**: Firestore security rules can be configured
5. **Backup**: Automatic Firebase backups
6. **Query**: Advanced querying capabilities

## Next Steps

### Add Firestore Security Rules
In Firebase Console → Firestore Database → Rules:

```javascript
rules_version = '2';
service cloud.firestore {
  match /databases/{database}/documents {
    // Users can read their own data
    match /users/{userId} {
      allow read: if request.auth != null && request.auth.uid == userId;
      allow write: if request.auth != null && request.auth.uid == userId;
    }
    
    // Admins can read all users
    match /users/{userId} {
      allow read: if request.auth != null && 
                     request.auth.token.role == 'admin';
    }
  }
}
```

### Add Real-time Listeners (Optional)
Firestore supports real-time updates. You can modify the code to use snapshots for live data.

### Add Update and Delete Operations
Extend the API to support:
- `PUT /users/{uid}` - Update user
- `DELETE /users/{uid}` - Delete user
