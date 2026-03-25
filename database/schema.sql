CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(100) NOT NULL,
    is_admin INTEGER DEFAULT 0,
    is_active INTEGER DEFAULT 1,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_login TIMESTAMP
);

CREATE TABLE IF NOT EXISTS profiles (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    profile_name VARCHAR(50) NOT NULL,
    avatar_url VARCHAR(255),
    is_kids INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS genres (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name VARCHAR(50) UNIQUE NOT NULL,
    slug VARCHAR(50) UNIQUE NOT NULL,
    description TEXT
);

CREATE TABLE IF NOT EXISTS content (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    type TEXT NOT NULL CHECK(type IN ('movie')),
    release_year INTEGER,
    duration_minutes INTEGER,
    rating VARCHAR(10),
    imdb_rating DECIMAL(3,1),
    thumbnail_url VARCHAR(255),
    video_url VARCHAR(255),
    trailer_url VARCHAR(255),
    is_featured INTEGER DEFAULT 0,
    view_count INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS content_genres (
    content_id INTEGER NOT NULL,
    genre_id INTEGER NOT NULL,
    PRIMARY KEY (content_id, genre_id),
    FOREIGN KEY (content_id) REFERENCES content(id) ON DELETE CASCADE,
    FOREIGN KEY (genre_id) REFERENCES genres(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS watch_history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    profile_id INTEGER NOT NULL,
    content_id INTEGER NOT NULL,
    progress_seconds INTEGER DEFAULT 0,
    completed INTEGER DEFAULT 0,
    last_watched TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (profile_id) REFERENCES profiles(id) ON DELETE CASCADE,
    FOREIGN KEY (content_id) REFERENCES content(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS favorites (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    profile_id INTEGER NOT NULL,
    content_id INTEGER NOT NULL,
    added_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (profile_id) REFERENCES profiles(id) ON DELETE CASCADE,
    FOREIGN KEY (content_id) REFERENCES content(id) ON DELETE CASCADE,
    UNIQUE (profile_id, content_id)
);

CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_admin ON users(is_admin);
CREATE INDEX IF NOT EXISTS idx_profiles_user ON profiles(user_id);
CREATE INDEX IF NOT EXISTS idx_genres_slug ON genres(slug);
CREATE INDEX IF NOT EXISTS idx_content_type ON content(type);
CREATE INDEX IF NOT EXISTS idx_content_featured ON content(is_featured);
CREATE INDEX IF NOT EXISTS idx_content_rating ON content(imdb_rating);
CREATE INDEX IF NOT EXISTS idx_watch_profile ON watch_history(profile_id);
CREATE INDEX IF NOT EXISTS idx_watch_last ON watch_history(last_watched);
CREATE INDEX IF NOT EXISTS idx_favorites_profile ON favorites(profile_id);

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

INSERT INTO content (title, description, type, release_year, duration_minutes, rating, imdb_rating, thumbnail_url, video_url, is_featured, view_count) VALUES 
('Agent 327: Operation Barbershop', 'Agent 327 is sent to a clandestine rendezvous in Rotterdam, Netherlands. After an altercation with an assassin, a routine mission becomes a matter of life and death.', 'movie', 2007, 4, 'R', 8.1, 'Agent_327_Operation_Barbershop/Agent_327_Operation_Barbershop.jpg', 'Agent_327_Operation_Barbershop/Agent_327_Operation_Barbershop.mp4', 1, 0);

INSERT INTO content_genres (content_id, genre_id) VALUES (1, 9);