# Patient

- path: internal/patient/

## Implementation:

**Patient:**

- id(uuid), full_name, primary_doctor_name, medical_record_number, date_of_birth,
  gender, phone, blood_group, notes, created_at, updated_at, primary_doctor_id(foreign key on Doctor Id)

**Update Patient request**

- FullName
- PrimaryDoctorName
- PrimaryDoctorId(Foreign Key)
- MedicalRecordNumber
- DateOfBirth
- Gender
- Phone
- BloodGroup
- Notes

**Sevices**

- Update patient requires a registered doctor

**Database Queries**

- Update a Patient
- Check for primary doctor if present in doctor table

**Url**

- (PUT) http://localhost:8082/api/v1/patients/{id}

### API responses:

**Upadte Patient With Valid Details**

```
{
    "id": "04af6598-2e33-4a5a-8606-5bb6a5cbe2fd",
    "fullName": "Ada Lovelace",
    "primaryDoctorName": "Dr. Garry",
    "primaryDoctorId": "c1045f8d-16e9-47ef-b624-b3d6d7609760",
    "medicalRecordNumber": "MRN-100001",
    "dateOfBirth": "1815-12-10",
    "gender": "FEMALE",
    "phone": "+15551230001",
    "bloodGroup": "O+",
    "notes": "Updated notes",
    "createdAt": "2026-11-05T11:02:52.271318Z",
    "updatedAt": "2026-12-14T06:32:40.307287Z"
}
```

**Primary Doctor Not Present In Doctor Chart**

```
{
    "timestamp": "2026-12-14T06:30:14.740546371Z",
    "status": 404,
    "error": "Not Found",
    "message": "Primary Doctor not found: 123",
    "path": "/api/v1/patients/04af6598-2e33-4a5a-8606-5bb6a5cbe2fd"
}
```
