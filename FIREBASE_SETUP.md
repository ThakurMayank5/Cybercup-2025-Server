# Firebase Admin SDK Setup Guide

## Prerequisites

1. A Firebase project (create one at https://console.firebase.google.com)
2. Admin privileges for the Firebase project

## Setup Steps

### 1. Generate Service Account Key

1. Go to Firebase Console: https://console.firebase.google.com
2. Select your project
3. Click on the gear icon (Settings) → Project Settings
4. Navigate to the "Service Accounts" tab
5. Click "Generate New Private Key"
6. Save the JSON file as `serviceAccountKey.json` in the root of this project

### 2. Place the Service Account Key

Save the downloaded `serviceAccountKey.json` file in:
```
c:\Users\Mayank Singh\Codes\Cybercup-2025\server\serviceAccountKey.json
```

**⚠️ IMPORTANT:** Never commit this file to version control! Add it to `.gitignore`.

### 3. Alternative: Use Environment Variable

Instead of placing the file directly, you can also set the `GOOGLE_APPLICATION_CREDENTIALS` environment variable:

**PowerShell:**
```powershell
$env:GOOGLE_APPLICATION_CREDENTIALS="C:\Users\Mayank Singh\Codes\Cybercup-2025\server\serviceAccountKey.json"
```

**CMD:**
```cmd
set GOOGLE_APPLICATION_CREDENTIALS=C:\Users\Mayank Singh\Codes\Cybercup-2025\server\serviceAccountKey.json
```

Then update the code in `main.go` to use default credentials:
```go
// In NewApp() function, replace:
opt := option.WithCredentialsFile("serviceAccountKey.json")
// With:
opt := option.WithCredentialsFile(os.Getenv("GOOGLE_APPLICATION_CREDENTIALS"))
```

## API Usage

### Create User Endpoint

**Endpoint:** `POST /create-user`

**Request Body:**
```json
{
  "name": "John Doe",
  "email": "john.doe@example.com",
  "password": "securePassword123",
  "contact": "+1234567890",
  "address": "123 Main St, City, Country",
  "dob": "1990-01-15",
  "priorHealthConditions": "None",
  "role": "user"
}
```

**Note:** All user details (name, dob, contact, address, priorHealthConditions, and role) are automatically set as custom claims in the Firebase token.

**Response:**
```json
{
  "user": {
    "id": "firebase-generated-uid",
    "name": "John Doe",
    "email": "john.doe@example.com",
    "contact": "+1234567890",
    "address": "123 Main St, City, Country",
    "dob": "1990-01-15",
    "priorHealthConditions": "None"
  },
  "token": "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

### Custom Claims

Custom claims are automatically set from the user details provided in the request. The following fields are included as custom claims in the Firebase token:

- `name`: User's full name
- `dob`: Date of birth
- `contact`: Phone number
- `address`: Physical address
- `priorHealthConditions`: Medical history
- `role`: User role (e.g., "user", "responder", "admin")

These custom claims can be used for role-based access control and are included in the Firebase ID token, which can be verified on the client or server side.

**Common Role Values:**
- `"user"` - Regular user/victim
- `"responder"` - Emergency responder
- `"admin"` - System administrator
- `"doctor"` - Medical professional
- `"firefighter"` - Fire department personnel
- `"police"` - Law enforcement

### Using the Token

The returned token is a Firebase Custom Token that can be used to authenticate with Firebase on the client side:

**JavaScript (Client):**
```javascript
import { getAuth, signInWithCustomToken } from "firebase/auth";

const auth = getAuth();
signInWithCustomToken(auth, token)
  .then((userCredential) => {
    // User is signed in
    const user = userCredential.user;
    console.log("User signed in:", user);
  })
  .catch((error) => {
    console.error("Error signing in:", error);
  });
```

## Testing

Test the endpoint using curl or Postman:

```powershell
curl -X POST http://localhost:8080/create-user `
  -H "Content-Type: application/json" `
  -d '{
    \"name\": \"Test User\",
    \"email\": \"test@example.com\",
    \"password\": \"testPassword123\",
    \"contact\": \"+1234567890\",
    \"address\": \"123 Test St\",
    \"dob\": \"1990-01-01\",
    \"priorHealthConditions\": \"None\",
    \"role\": \"user\"
  }'
```

## Security Notes

1. Always use HTTPS in production
2. Keep `serviceAccountKey.json` secure and never commit it
3. Validate user input before creating users
4. Implement rate limiting to prevent abuse
5. Use strong password requirements
6. Consider implementing additional authentication middleware
