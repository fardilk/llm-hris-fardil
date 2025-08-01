-- Migration: Create tables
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
INSERT INTO clients (name) VALUES ('Acme Corp'), ('Globex Inc');
INSERT INTO departments (name) VALUES ('HR'), ('Engineering'), ('Sales');
INSERT INTO positions (name) VALUES ('Manager'), ('Developer'), ('Sales Rep');
INSERT INTO employees (name, age, department_id, position_id, client_id) VALUES
  ('Alice', 30, 1, 1, 1),
  ('Bob', 25, 2, 2, 1),
  ('Charlie', 28, 3, 3, 2);
INSERT INTO projects (name, client_id) VALUES ('Project X', 1), ('Project Y', 2);
INSERT INTO employee_projects (employee_id, project_id) VALUES (1, 1), (2, 1), (3, 2);
