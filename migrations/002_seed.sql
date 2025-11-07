INSERT INTO companies(name) VALUES (N'PT Contoh Jaya');

-- TODO: ganti hash bcrypt
INSERT INTO users(name,email,password_hash,role,company_id) VALUES
(N'Ani Pemohon','ani@app.test','$2a$10$hash','APPLICANT',1),
(N'Budi PB1','budi@auth.test','$2a$10$hash','PB1',1),
(N'Citra PB2','citra@auth.test','$2a$10$hash','PB2',1),
(N'Dodi BO','dodi@auth.test','$2a$10$hash','BO',1),
(N'Admin','admin@auth.test','$2a$10$hash','ADMIN',1);
