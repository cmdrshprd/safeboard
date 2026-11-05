CREATE SCHEMA IF NOT EXISTS safeboard;

CREATE TABLE IF NOT EXISTS safeboard.threats (
    md5 VARCHAR(32) PRIMARY KEY CHECK (length(md5) = 32 AND md5 = lower(md5)),
    name VARCHAR(255) NOT NULL CHECK (length(trim(name)) > 0),
    sha256 VARCHAR(64) CHECK (sha256 IS NULL OR (length(sha256) = 64 AND sha256 = lower(sha256))),
    threat_type VARCHAR(50) NOT NULL CHECK (
        threat_type IN ('malware', 'ransomware', 'trojan', 'backdoor', 'spyware', 'miner', 'adware', 'worm', 'virus', 'other')
    ),
    severity VARCHAR(20) NOT NULL CHECK (
        severity IN ('low', 'medium', 'high', 'critical')
    ),
    file_type VARCHAR(50),
    description TEXT,
    tags TEXT[] NOT NULL DEFAULT '{}',
    detected_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);