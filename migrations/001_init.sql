-- Migration: Initial schema and seed data
CREATE TABLE clients (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL
);

CREATE TABLE departments (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL
);

CREATE TABLE positions (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL
);

CREATE TABLE employees (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    age INT NOT NULL,
    department_id INT REFERENCES departments(id),
    position_id INT REFERENCES positions(id),
    client_id INT REFERENCES clients(id)
);

CREATE TABLE projects (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    client_id INT REFERENCES clients(id)
);

CREATE TABLE employee_projects (
    employee_id INT REFERENCES employees(id),
    project_id INT REFERENCES projects(id),
    PRIMARY KEY (employee_id, project_id)
);

-- Seed data
INSERT INTO clients (name) VALUES
  ('Acme Corp'),
  ('Globex Inc'),
  ('PT Nusantara'),
  ('PT Garuda'),
  ('PT Merdeka');

INSERT INTO departments (name) VALUES
  ('HR'),
  ('Engineering'),
  ('Sales'),
  ('Finance'),
  ('IT');

INSERT INTO positions (name) VALUES
  ('Manager'),
  ('Developer'),
  ('Sales Rep'),
  ('Accountant'),
  ('IT Support');

-- 34 Indonesian names, 6 bule names
INSERT INTO employees (name, age, department_id, position_id, client_id) VALUES
  ('Budi Santoso', 29, 1, 1, 3),
  ('Siti Aminah', 32, 2, 2, 3),
  ('Agus Prabowo', 27, 3, 3, 4),
  ('Dewi Lestari', 26, 4, 4, 4),
  ('Rizky Hidayat', 31, 5, 5, 5),
  ('Fitriani', 28, 1, 2, 2),
  ('Eko Saputra', 35, 2, 1, 1),
  ('Sri Wahyuni', 24, 3, 4, 2),
  ('Joko Widodo', 33, 4, 5, 3),
  ('Lina Marlina', 30, 5, 3, 4),
  ('Andi Wijaya', 29, 1, 4, 5),
  ('Maya Sari', 27, 2, 5, 1),
  ('Tono Supriyadi', 26, 3, 2, 2),
  ('Rina Kurnia', 34, 4, 1, 3),
  ('Dedi Gunawan', 28, 5, 2, 4),
  ('Yuni Astuti', 32, 1, 3, 5),
  ('Hendra Setiawan', 31, 2, 4, 1),
  ('Nina Agustina', 25, 3, 5, 2),
  ('Fajar Nugroho', 29, 4, 2, 3),
  ('Wulan Sari', 27, 5, 1, 4),
  ('Dian Permata', 30, 1, 5, 5),
  ('Rudi Hartono', 28, 2, 3, 1),
  ('Sari Dewi', 26, 3, 4, 2),
  ('Bayu Pratama', 33, 4, 2, 3),
  ('Mega Putri', 29, 5, 1, 4),
  ('Taufik Hidayat', 31, 1, 2, 5),
  ('Dewi Sartika', 27, 2, 4, 1),
  ('Rama Prasetyo', 26, 3, 5, 2),
  ('Indra Lesmana', 34, 4, 3, 3),
  ('Sinta Ayu', 28, 5, 2, 4),
  ('Yusuf Maulana', 32, 1, 1, 5),
  ('Putri Ayuningtyas', 31, 2, 5, 1),
  ('Dimas Saputra', 25, 3, 2, 2),
  ('Ayu Lestari', 29, 4, 4, 3),
  ('John Smith', 35, 5, 3, 4),
  ('Emily Johnson', 28, 1, 4, 5),
  ('Michael Brown', 32, 2, 5, 1),
  ('Jessica Davis', 27, 3, 1, 2),
  ('David Wilson', 26, 4, 2, 3),
  ('Sarah Miller', 34, 5, 4, 4),
  ('James Anderson', 30, 1, 5, 5);

INSERT INTO projects (name, client_id) VALUES
  ('Project X', 1),
  ('Project Y', 2),
  ('Project Nusantara', 3),
  ('Project Garuda', 4),
  ('Project Merdeka', 5);

-- Assign employees to projects (each employee to 1-2 projects)
INSERT INTO employee_projects (employee_id, project_id) VALUES
  (1, 1), (1, 3),
  (2, 2), (2, 4),
  (3, 3), (3, 5),
  (4, 4), (4, 1),
  (5, 5), (5, 2),
  (6, 1), (7, 2), (8, 3), (9, 4), (10, 5),
  (11, 1), (12, 2), (13, 3), (14, 4), (15, 5),
  (16, 1), (17, 2), (18, 3), (19, 4), (20, 5),
  (21, 1), (22, 2), (23, 3), (24, 4), (25, 5),
  (26, 1), (27, 2), (28, 3), (29, 4), (30, 5),
  (31, 1), (32, 2), (33, 3), (34, 4), (35, 5),
  (36, 1), (37, 2), (38, 3), (39, 4), (40, 5);
