# Custom Claims Implementation

## Overview
The Firebase custom claims have been updated to automatically include all user details from the CreateUserRequest.

## What Changed

### Request Structure
The `CreateUserRequest` now includes a `role` field:

```go
type CreateUserRequest struct {
    Name                  string `json:"name"`
    Email                 string `json:"email"`
    Contact               string `json:"contact"`
    Address               string `json:"address"`
    DOB                   string `json:"dob"`
    PriorHealthConditions string `json:"priorHealthConditions"`
    Password              string `json:"password"`
    Role                  string `json:"role"` // NEW: User role
}
```

### Custom Claims Content

All user details are now automatically set as custom claims:

```javascript
{
  "name": "John Doe",
  "dob": "1990-01-15",
  "contact": "+1234567890",
  "address": "123 Main St, City, Country",
  "priorHealthConditions": "None",
  "role": "user"
}
```

### Implementation

```go
// Build custom claims from user details
customClaims := map[string]interface{}{
    "name":                  req.Name,
    "dob":                   req.DOB,
    "contact":               req.Contact,
    "address":               req.Address,
    "priorHealthConditions": req.PriorHealthConditions,
    "role":                  req.Role,
}

// Set custom claims in Firebase
a.FirebaseAuth.SetCustomUserClaims(ctx, userRecord.UID, customClaims)

// Generate token with custom claims
token := a.FirebaseAuth.CustomTokenWithClaims(ctx, userRecord.UID, customClaims)
```

## Benefits

1. **User Information Available in Token**: All user details are accessible without additional API calls
2. **Role-Based Access Control**: The `role` field enables permission management
3. **Offline Access**: Custom claims are included in the ID token, available even offline
4. **Security**: Claims are cryptographically signed by Firebase

## Example Usage

### Creating a User
```bash
curl -X POST http://localhost:8080/create-user \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "securePassword123",
    "contact": "+1234567890",
    "address": "123 Main St",
    "dob": "1990-01-15",
    "priorHealthConditions": "None",
    "role": "user"
  }'
```

### Accessing Claims on Client
```javascript
import { getAuth } from "firebase/auth";

const auth = getAuth();
const user = auth.currentUser;

user.getIdTokenResult().then((idTokenResult) => {
  const claims = idTokenResult.claims;
  
  console.log("Name:", claims.name);
  console.log("Role:", claims.role);
  console.log("DOB:", claims.dob);
  
  // Role-based UI
  if (claims.role === "admin") {
    showAdminPanel();
  } else if (claims.role === "responder") {
    showResponderDashboard();
  } else {
    showUserDashboard();
  }
});
```

## Supported Roles

- `user` - Regular user/victim
- `responder` - Emergency responder (generic)
- `doctor` - Medical professional
- `firefighter` - Fire department personnel
- `police` - Law enforcement officer
- `admin` - System administrator
- `volunteer` - Volunteer responder
- `ngo` - NGO representative

## Security Considerations

1. **Custom claims are public**: They're included in the ID token and can be read by the client
2. **Don't store sensitive data**: Avoid putting passwords, SSNs, or other sensitive info in claims
3. **Validate on server**: Always verify claims server-side for critical operations
4. **Size limit**: Custom claims have a 1000 byte limit
5. **Token refresh**: Claims are refreshed when the ID token is refreshed (typically every hour)
