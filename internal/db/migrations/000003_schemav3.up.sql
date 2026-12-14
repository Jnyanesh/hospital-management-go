ALTER TABLE patients
ADD COLUMN primary_doctor_id UUID;

UPDATE patients p 
SET primary_doctor_id = d.id FROM
doctors d 
WHERE LOWER(TRIM(p.primary_doctor_name)) = LOWER(TRIM(d.fullname));

ALTER TABLE patients
ADD CONSTRAINT fk_patient_primary_doctor_id
FOREIGN KEY(primary_doctor_id) 
REFERENCES doctors(id) 
ON DELETE RESTRICT;

CREATE INDEX primary_doctor_id_idx on patients(primary_doctor_id);



