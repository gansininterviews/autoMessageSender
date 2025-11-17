CREATE TABLE IF NOT EXISTS messages (
                                        id SERIAL PRIMARY KEY,
                                        to_number VARCHAR(20) NOT NULL,
    content TEXT NOT NULL,
    sent BOOLEAN DEFAULT FALSE,
    message_id VARCHAR(100),
    sent_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
    );


INSERT INTO messages (to_number, content) VALUES
                                              ('+905551111111', 'Project Message 1'),
                                              ('+905552222222', 'Project Message 2');
