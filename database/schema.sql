DROP DATABASE IF EXISTS notflix;
CREATE DATABASE notflix CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE notflix;

CREATE TABLE users (
    id INT PRIMARY KEY AUTO_INCREMENT,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(100) NOT NULL,
    is_admin BOOLEAN DEFAULT FALSE,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_login TIMESTAMP NULL,
    INDEX idx_email (email),
    INDEX idx_admin (is_admin)
);

CREATE TABLE profiles (
    id INT PRIMARY KEY AUTO_INCREMENT,
    user_id INT NOT NULL,
    profile_name VARCHAR(50) NOT NULL,
    avatar_url VARCHAR(255),
    is_kids BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    INDEX idx_user (user_id)
);

CREATE TABLE genres (
    id INT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(50) UNIQUE NOT NULL,
    slug VARCHAR(50) UNIQUE NOT NULL,
    description TEXT,
    INDEX idx_slug (slug)
);

CREATE TABLE content (
    id INT PRIMARY KEY AUTO_INCREMENT,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    type ENUM('movie', 'series') NOT NULL,
    release_year INT,
    duration_minutes INT,
    rating VARCHAR(10),
    imdb_rating DECIMAL(3,1),
    thumbnail_url VARCHAR(255),
    video_url VARCHAR(255),
    trailer_url VARCHAR(255),
    is_featured BOOLEAN DEFAULT FALSE,
    view_count INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_type (type),
    INDEX idx_featured (is_featured),
    INDEX idx_rating (imdb_rating),
    FULLTEXT idx_search (title, description)
);

CREATE TABLE content_genres (
    content_id INT NOT NULL,
    genre_id INT NOT NULL,
    PRIMARY KEY (content_id, genre_id),
    FOREIGN KEY (content_id) REFERENCES content(id) ON DELETE CASCADE,
    FOREIGN KEY (genre_id) REFERENCES genres(id) ON DELETE CASCADE
);

CREATE TABLE seasons (
    id INT PRIMARY KEY AUTO_INCREMENT,
    content_id INT NOT NULL,
    season_number INT NOT NULL,
    title VARCHAR(255),
    release_year INT,
    FOREIGN KEY (content_id) REFERENCES content(id) ON DELETE CASCADE,
    UNIQUE KEY unique_season (content_id, season_number),
    INDEX idx_content (content_id)
);

CREATE TABLE episodes (
    id INT PRIMARY KEY AUTO_INCREMENT,
    season_id INT NOT NULL,
    episode_number INT NOT NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    duration_minutes INT,
    video_url VARCHAR(255),
    thumbnail_url VARCHAR(255),
    release_date DATE,
    FOREIGN KEY (season_id) REFERENCES seasons(id) ON DELETE CASCADE,
    UNIQUE KEY unique_episode (season_id, episode_number),
    INDEX idx_season (season_id)
);

CREATE TABLE watch_history (
    id INT PRIMARY KEY AUTO_INCREMENT,
    profile_id INT NOT NULL,
    content_id INT NOT NULL,
    episode_id INT NULL, -- for series
    progress_seconds INT DEFAULT 0,
    completed BOOLEAN DEFAULT FALSE,
    last_watched TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (profile_id) REFERENCES profiles(id) ON DELETE CASCADE,
    FOREIGN KEY (content_id) REFERENCES content(id) ON DELETE CASCADE,
    FOREIGN KEY (episode_id) REFERENCES episodes(id) ON DELETE CASCADE,
    INDEX idx_profile (profile_id),
    INDEX idx_last_watched (last_watched)
);

CREATE TABLE favorites (
    id INT PRIMARY KEY AUTO_INCREMENT,
    profile_id INT NOT NULL,
    content_id INT NOT NULL,
    added_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (profile_id) REFERENCES profiles(id) ON DELETE CASCADE,
    FOREIGN KEY (content_id) REFERENCES content(id) ON DELETE CASCADE,
    UNIQUE KEY unique_favorite (profile_id, content_id),
    INDEX idx_profile (profile_id)
);


INSERT INTO genres (name, slug, description) VALUES
('Action', 'action', 'High-energy films with intense sequences'),
('Comedy', 'comedy', 'Light-hearted and humorous content'),
('Drama', 'drama', 'Serious and emotional storytelling'),
('Horror', 'horror', 'Scary and suspenseful content'),
('Sci-Fi', 'sci-fi', 'Science fiction and futuristic themes'),
('Romance', 'romance', 'Love stories and relationships'),
('Thriller', 'thriller', 'Suspenseful and tension-filled content'),
('Documentary', 'documentary', 'Non-fiction educational content'),
('Animation', 'animation', 'Animated films and series'),
('Crime', 'crime', 'Crime-related stories and investigations'),
('Fantasy', 'fantasy', 'Magical and imaginative worlds'),
('Adventure', 'adventure', 'Exciting journeys and quests');

-- Insert demo content
INSERT INTO content (title, description, type, release_year, duration_minutes, rating, imdb_rating, thumbnail_url, video_url, is_featured, view_count) VALUES 
('Agent 327: Operation Barbershop', 'Agent 327 is sent to a clandestine rendezvous in Rotterdam, Netherlands. After an altercation with an assassin, a routine mission becomes a matter of life and death.', 'movie', 2007, 4, 'R', 8.1, 'Agent_327_Operation_Barbershop/Agent_327_Operation_Barbershop.jpg', 'Agent_327_Operation_Barbershop/Agent_327_Operation_Barbershop.mp4', true, 0);

-- Link Animation genre to demo content (Animation = id 9)
INSERT INTO content_genres (content_id, genre_id) VALUES (1, 9);
