CREATE TABLE IF NOT EXISTS time_tracking_sessions (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    entity_id BIGINT NOT NULL,
    entity_type VARCHAR(50) NOT NULL,
    user_id BIGINT NOT NULL,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NULL,
    total_time_minutes DECIMAL(10,2) DEFAULT 0,
    status VARCHAR(20) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id),
    INDEX idx_entity_user (entity_id, entity_type, user_id),
    INDEX idx_status (status)
);

CREATE TABLE IF NOT EXISTS time_tracking_events (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    session_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    event_type VARCHAR(20) NOT NULL,
    event_timestamp TIMESTAMP NOT NULL,
    details TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (session_id) REFERENCES time_tracking_sessions(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id),
    INDEX idx_session_timestamp (session_id, event_timestamp),
    INDEX idx_user (user_id)
);

CREATE TABLE IF NOT EXISTS time_tracking_daily_summaries (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    entity_id BIGINT NOT NULL,
    entity_type VARCHAR(50) NOT NULL,
    user_id BIGINT NOT NULL,
    work_date DATE NOT NULL,
    total_time_minutes DECIMAL(10,2) DEFAULT 0,
    number_of_sessions INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id),
    UNIQUE KEY uk_entity_user_date (entity_id, entity_type, user_id, work_date),
    INDEX idx_work_date (work_date)
); 