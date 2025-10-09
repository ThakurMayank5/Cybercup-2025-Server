# Example User Creation Requests

## Regular User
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

## Responder (Doctor)
```json
{
  "name": "Dr. Sarah Smith",
  "email": "sarah.smith@hospital.com",
  "password": "securePassword123",
  "contact": "+1234567891",
  "address": "456 Medical Center, City, Country",
  "dob": "1985-03-22",
  "priorHealthConditions": "None",
  "role": "doctor"
}
```

## Responder (Firefighter)
```json
{
  "name": "Mike Johnson",
  "email": "mike.johnson@firestation.com",
  "password": "securePassword123",
  "contact": "+1234567892",
  "address": "789 Fire Station Rd, City, Country",
  "dob": "1988-07-10",
  "priorHealthConditions": "None",
  "role": "firefighter"
}
```

## Responder (Police)
```json
{
  "name": "Officer Jane Williams",
  "email": "jane.williams@police.gov",
  "password": "securePassword123",
  "contact": "+1234567893",
  "address": "321 Police HQ, City, Country",
  "dob": "1987-11-05",
  "priorHealthConditions": "None",
  "role": "police"
}
```

## Admin
```json
{
  "name": "Admin User",
  "email": "admin@emergency-system.com",
  "password": "securePassword123",
  "contact": "+1234567894",
  "address": "555 Admin Office, City, Country",
  "dob": "1980-05-15",
  "priorHealthConditions": "None",
  "role": "admin"
}
```

## Custom Claims in Token

When a user is created, the Firebase token will contain these custom claims:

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

These claims can be accessed in your client application after authentication:

```javascript
import { getAuth } from "firebase/auth";

const auth = getAuth();
auth.currentUser.getIdTokenResult()
  .then((idTokenResult) => {
    // Access custom claims
    console.log(idTokenResult.claims.role); // "user"
    console.log(idTokenResult.claims.name); // "John Doe"
    console.log(idTokenResult.claims.dob); // "1990-01-15"
    
    // Role-based logic
    if (idTokenResult.claims.role === 'admin') {
      // Show admin features
    } else if (idTokenResult.claims.role === 'responder') {
      // Show responder features
    }
  });
```
