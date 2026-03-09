CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE assets (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name TEXT NOT NULL,
    type TEXT NOT NULL,
    status TEXT DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW()
);
--//------------------------------------------------------------------------------------------------------------------
INSERT INTO assets (name,type,status) VALUES
('google.com','domain','active'),
('facebook.com','domain','active'),
('192.168.1.1','ip','active'),
('10.0.0.1','ip','inactive'),
('ssh','service','active'),

--//------------------------------------------------------------------------------------------------------------------
('192.168.1.1','ip','active'),
('192.168.1.10','ip','active'),
('10.0.0.1','ip','inactive'),
('172.16.0.1','ip','active'),
('8.8.8.8','ip','active'),

('nginx','service','active'),
('apache','service','active'),
('mysql','service','inactive'),
('redis','service','active'),
('docker','service','active');
