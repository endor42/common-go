-- MySQL initialization script for integration tests
CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    age INT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS candidates (
    id INT AUTO_INCREMENT PRIMARY KEY,
    firstName VARCHAR(255) NOT NULL,
    lastName VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    organisation VARCHAR(255),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS assessments (
    id INT AUTO_INCREMENT PRIMARY KEY,
    candidate_id INT,
    title VARCHAR(255) NOT NULL,
    score INT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (candidate_id) REFERENCES candidates(id)
);

-- Insert test data for legacy tables
INSERT INTO users (name, email, age) VALUES
    ('John Doe', 'john@example.com', 30),
    ('Jane Smith', 'jane@example.com', 25),
    ('Bob Johnson', 'bob@example.com', 35),
    ('Alice Williams', 'alice@example.com', 28),
    ('Charlie Brown', 'charlie@example.com', 32);

INSERT INTO candidates (firstName, lastName, email, organisation) VALUES
    ('John', 'Doe', 'john.doe@example.com', 'Acme Corp'),
    ('Jane', 'Smith', 'jane.smith@example.com', 'Tech Inc'),
    ('Bob', 'Johnson', 'bob.johnson@example.com', 'StartUp LLC'),
    ('Alice', 'Williams', 'alice.williams@example.com', 'Big Company'),
    ('Charlie', 'Brown', 'charlie.brown@example.com', 'Small Biz');

INSERT INTO assessments (candidate_id, title, score) VALUES
    (1, 'Technical Assessment', 85),
    (1, 'Behavioral Assessment', 90),
    (2, 'Technical Assessment', 92),
    (2, 'Behavioral Assessment', 88),
    (3, 'Technical Assessment', 78),
    (3, 'Behavioral Assessment', 82),
    (4, 'Technical Assessment', 95),
    (5, 'Technical Assessment', 88);

-- Create cities table with CHAR(5) IDs
CREATE TABLE IF NOT EXISTS cities (
    id CHAR(5) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    population INT NOT NULL,
    established_date DATE NOT NULL
);

-- Create customers table with CHAR(5) IDs
CREATE TABLE IF NOT EXISTS customers (
    id CHAR(5) PRIMARY KEY,
    first_name VARCHAR(255) NOT NULL,
    last_name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    city_id CHAR(5) NOT NULL,
    date_of_birth DATE,
    debt DECIMAL(15, 2),
    assets DECIMAL(15, 2),
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (city_id) REFERENCES cities(id)
);

-- Create customers_profiles table with CHAR(5) IDs
CREATE TABLE IF NOT EXISTS customers_profiles (
    id CHAR(5) PRIMARY KEY,
    customer_id CHAR(5) NOT NULL,
    bio TEXT NOT NULL,
    FOREIGN KEY (customer_id) REFERENCES customers(id)
);

-- Insert test data for cities (10 European cities)
INSERT INTO cities (id, name, population, established_date) VALUES
    ('CTY01', 'Amsterdam', 872680, '1275-10-27'),
    ('CTY02', 'Rotterdam', 651446, '1340-06-07'),
    ('CTY03', 'Paris', 2161000, '0250-01-01'),
    ('CTY04', 'Berlin', 3645000, '1237-10-28'),
    ('CTY05', 'London', 8982000, '0043-01-01'),
    ('CTY06', 'Madrid', 3223000, '0852-01-01'),
    ('CTY07', 'Rome', 2873000, '-0753-04-21'),
    ('CTY08', 'Vienna', 1911000, '0881-01-01'),
    ('CTY09', 'Prague', 1309000, '0885-01-01'),
    ('CTY10', 'Barcelona', 1621000, '0015-01-01');

-- Insert test data for customers (15 in Amsterdam, 5 in Rotterdam)
INSERT INTO customers (id, first_name, last_name, email, city_id, date_of_birth, debt, assets, is_active) VALUES
    -- Amsterdam customers (15 total, 2 inactive)
    ('CUS01', 'Jan', 'de Vries', 'jan.devries@example.nl', 'CTY01', '1985-03-15', 5000.00, 125000.00, TRUE),
    ('CUS02', 'Sophie', 'van Berg', 'sophie.vanberg@example.nl', 'CTY01', '1990-07-22', 12000.00, 85000.00, TRUE),
    ('CUS03', 'Pieter', 'Bakker', 'pieter.bakker@example.nl', 'CTY01', '1988-11-08', 0.00, 250000.00, TRUE),
    ('CUS04', 'Emma', 'Jansen', 'emma.jansen@example.nl', 'CTY01', '1992-05-14', 8500.00, 45000.00, TRUE),
    ('CUS05', 'Lucas', 'Visser', 'lucas.visser@example.nl', 'CTY01', '1987-09-30', 15000.00, 32000.00, FALSE),
    ('CUS06', 'Anna', 'Mulder', 'anna.mulder@example.nl', 'CTY01', '1995-01-18', 3000.00, 78000.00, TRUE),
    ('CUS07', 'Daan', 'de Jong', 'daan.dejong@example.nl', 'CTY01', '1983-12-25', 0.00, 310000.00, TRUE),
    ('CUS08', 'Lisa', 'Peters', 'lisa.peters@example.nl', 'CTY01', '1991-06-07', 22000.00, 15000.00, TRUE),
    ('CUS09', 'Tom', 'Hendriks', 'tom.hendriks@example.nl', 'CTY01', '1989-04-12', 7500.00, 95000.00, TRUE),
    ('CUS10', 'Mila', 'van Dijk', 'mila.vandijk@example.nl', 'CTY01', '1994-08-29', 4200.00, 62000.00, TRUE),
    ('CUS11', 'Finn', 'Smit', 'finn.smit@example.nl', 'CTY01', '1986-02-17', 18000.00, 28000.00, TRUE),
    ('CUS12', 'Eva', 'de Groot', 'eva.degroot@example.nl', 'CTY01', '1993-10-03', 0.00, 145000.00, TRUE),
    ('CUS13', 'Noah', 'Bos', 'noah.bos@example.nl', 'CTY01', '1984-07-21', 9800.00, 72000.00, FALSE),
    ('CUS14', 'Julia', 'Vos', 'julia.vos@example.nl', 'CTY01', '1996-03-09', 6300.00, 38000.00, TRUE),
    ('CUS15', 'Max', 'Jacobs', 'max.jacobs@example.nl', 'CTY01', '1982-11-14', 0.00, 420000.00, TRUE),
    -- Rotterdam customers (5 total, 1 inactive)
    ('CUS16', 'Lars', 'van Leeuwen', 'lars.vanleeuwen@example.nl', 'CTY02', '1990-05-20', 11000.00, 68000.00, TRUE),
    ('CUS17', 'Sanne', 'Dekker', 'sanne.dekker@example.nl', 'CTY02', '1988-09-15', 0.00, 195000.00, TRUE),
    ('CUS18', 'Thijs', 'Brouwer', 'thijs.brouwer@example.nl', 'CTY02', '1992-01-28', 14500.00, 42000.00, TRUE),
    ('CUS19', 'Lotte', 'Vermeer', 'lotte.vermeer@example.nl', 'CTY02', '1987-06-11', 8900.00, 55000.00, FALSE),
    ('CUS20', 'Sem', 'de Wit', 'sem.dewit@example.nl', 'CTY02', '1991-12-05', 5600.00, 88000.00, TRUE),
    -- Other European cities customers (20 total, 2 inactive)
    ('CUS21', 'Marie', 'Dubois', 'marie.dubois@example.fr', 'CTY03', '1989-02-14', 9500.00, 112000.00, TRUE),
    ('CUS22', 'Pierre', 'Martin', 'pierre.martin@example.fr', 'CTY03', '1991-08-19', 0.00, 178000.00, TRUE),
    ('CUS23', 'Hans', 'Schmidt', 'hans.schmidt@example.de', 'CTY04', '1986-11-23', 13200.00, 95000.00, TRUE),
    ('CUS24', 'Greta', 'Müller', 'greta.muller@example.de', 'CTY04', '1993-04-07', 7800.00, 62000.00, FALSE),
    ('CUS25', 'Oliver', 'Smith', 'oliver.smith@example.uk', 'CTY05', '1988-09-12', 0.00, 285000.00, TRUE),
    ('CUS26', 'Emily', 'Johnson', 'emily.johnson@example.uk', 'CTY05', '1994-01-30', 11500.00, 48000.00, TRUE),
    ('CUS27', 'Carlos', 'García', 'carlos.garcia@example.es', 'CTY06', '1985-06-18', 8900.00, 135000.00, TRUE),
    ('CUS28', 'Isabella', 'López', 'isabella.lopez@example.es', 'CTY06', '1992-12-03', 0.00, 92000.00, TRUE),
    ('CUS29', 'Marco', 'Rossi', 'marco.rossi@example.it', 'CTY07', '1987-03-25', 15600.00, 71000.00, TRUE),
    ('CUS30', 'Giulia', 'Romano', 'giulia.romano@example.it', 'CTY07', '1990-07-08', 6200.00, 105000.00, FALSE),
    ('CUS31', 'Stefan', 'Wagner', 'stefan.wagner@example.at', 'CTY08', '1984-10-15', 0.00, 245000.00, TRUE),
    ('CUS32', 'Anna', 'Fischer', 'anna.fischer@example.at', 'CTY08', '1995-05-22', 9100.00, 38000.00, TRUE),
    ('CUS33', 'Jakub', 'Novák', 'jakub.novak@example.cz', 'CTY09', '1989-08-29', 12400.00, 58000.00, TRUE),
    ('CUS34', 'Petra', 'Svobodová', 'petra.svobodova@example.cz', 'CTY09', '1991-02-11', 0.00, 87000.00, TRUE),
    ('CUS35', 'Jordi', 'Martínez', 'jordi.martinez@example.es', 'CTY10', '1986-12-07', 10800.00, 125000.00, TRUE),
    ('CUS36', 'Montserrat', 'Sánchez', 'montserrat.sanchez@example.es', 'CTY10', '1993-09-16', 5400.00, 72000.00, TRUE),
    ('CUS37', 'Jean', 'Leroy', 'jean.leroy@example.fr', 'CTY03', '1988-04-21', 0.00, 198000.00, TRUE),
    ('CUS38', 'Klaus', 'Weber', 'klaus.weber@example.de', 'CTY04', '1992-11-05', 14200.00, 45000.00, TRUE),
    ('CUS39', 'James', 'Brown', 'james.brown@example.uk', 'CTY05', '1987-07-14', 8600.00, 156000.00, TRUE),
    ('CUS40', 'Sofia', 'Fernández', 'sofia.fernandez@example.es', 'CTY06', '1994-03-28', 0.00, 64000.00, TRUE);

-- Insert test data for customer profiles
INSERT INTO customers_profiles (id, customer_id, bio) VALUES
    ('PRF01', 'CUS01', 'Senior backend developer specializing in Go and microservices architecture.'),
    ('PRF02', 'CUS02', 'Full-stack developer with expertise in React and Node.js.'),
    ('PRF03', 'CUS03', 'DevOps engineer focused on Kubernetes and cloud infrastructure.'),
    ('PRF04', 'CUS04', 'Frontend developer passionate about UI/UX and accessibility.'),
    ('PRF05', 'CUS05', 'System operator managing production databases and monitoring.'),
    ('PRF06', 'CUS06', 'Mobile developer building iOS and Android applications.'),
    ('PRF07', 'CUS07', 'Platform operator ensuring 99.9% uptime for critical services.'),
    ('PRF08', 'CUS08', 'Junior developer learning Python and data engineering.'),
    ('PRF09', 'CUS09', 'Security engineer specializing in penetration testing.'),
    ('PRF10', 'CUS10', 'QA engineer automating tests with Selenium and Cypress.'),
    ('PRF11', 'CUS11', 'Infrastructure operator maintaining on-premise data centers.'),
    ('PRF12', 'CUS12', 'Machine learning engineer working on recommendation systems.'),
    ('PRF13', 'CUS13', 'Network operator managing firewalls and VPN configurations.'),
    ('PRF14', 'CUS14', 'Game developer creating indie games with Unity.'),
    ('PRF15', 'CUS15', 'Solutions architect designing enterprise software systems.'),
    ('PRF16', 'CUS16', 'Backend developer building REST APIs with Java Spring.'),
    ('PRF17', 'CUS17', 'Site reliability operator on-call for incident response.'),
    ('PRF18', 'CUS18', 'Embedded systems developer programming IoT devices.'),
    ('PRF19', 'CUS19', 'Database operator optimizing queries and managing backups.'),
    ('PRF20', 'CUS20', 'Cloud developer deploying serverless applications on AWS.'),
    ('PRF21', 'CUS21', 'Frontend developer specializing in Vue.js and TypeScript.'),
    ('PRF22', 'CUS22', 'Data engineer building ETL pipelines with Apache Spark.'),
    ('PRF23', 'CUS23', 'Systems developer working on Linux kernel modules.'),
    ('PRF24', 'CUS24', 'Release operator managing CI/CD pipelines and deployments.'),
    ('PRF25', 'CUS25', 'Blockchain developer creating smart contracts on Ethereum.'),
    ('PRF26', 'CUS26', 'API developer designing GraphQL and REST services.'),
    ('PRF27', 'CUS27', 'Performance engineer optimizing application speed and scalability.'),
    ('PRF28', 'CUS28', 'Database developer specializing in PostgreSQL and optimization.'),
    ('PRF29', 'CUS29', 'Automation operator scripting infrastructure with Ansible.'),
    ('PRF30', 'CUS30', 'Monitoring operator setting up Prometheus and Grafana dashboards.'),
    ('PRF31', 'CUS31', 'Enterprise architect designing microservices ecosystems.'),
    ('PRF32', 'CUS32', 'Web developer building e-commerce platforms with Shopify.'),
    ('PRF33', 'CUS33', 'Cloud operator managing multi-cloud infrastructure on Azure.'),
    ('PRF34', 'CUS34', 'Integration developer connecting legacy systems with APIs.'),
    ('PRF35', 'CUS35', 'AI developer training neural networks for computer vision.'),
    ('PRF36', 'CUS36', 'Test automation developer using Robot Framework and Pytest.'),
    ('PRF37', 'CUS37', 'Platform developer building internal developer portals.'),
    ('PRF38', 'CUS38', 'Security operator conducting vulnerability assessments.'),
    ('PRF39', 'CUS39', 'Distributed systems developer working on consensus algorithms.'),
    ('PRF40', 'CUS40', 'Compliance operator ensuring GDPR and SOC2 requirements.');

