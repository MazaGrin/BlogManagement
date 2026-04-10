-- Таблица users
CREATE TABLE IF NOT EXISTS users (
    id         SERIAL PRIMARY KEY,
    username   VARCHAR(255) NOT NULL UNIQUE,
    email      VARCHAR(255) NOT NULL UNIQUE,
    password   VARCHAR(255) NOT NULL
);

-- Индекс на email для быстрого поиска
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);

-- Таблица posts
CREATE TABLE IF NOT EXISTS posts (
    id         SERIAL PRIMARY KEY,
    author_user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title      VARCHAR(255) NOT NULL,
    content    TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    publish_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    state     VARCHAR(20) NOT NULL DEFAULT 'DRAFT'
);

-- Индекс на user_id для быстрого получения постов пользователя
CREATE INDEX IF NOT EXISTS idx_posts_user_id ON posts(author_user_id);

-- Таблица comments
CREATE TABLE IF NOT EXISTS comments (
    id         SERIAL PRIMARY KEY,
    post_id    INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    author_user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    content    TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Индекс на post_id для быстрой выборки комментариев поста
CREATE INDEX IF NOT EXISTS idx_comments_post_id ON comments(post_id);

-- (Опционально) автоматическое обновление updated_at с помощью триггера
-- Для PostgreSQL можно использовать функцию, но для простоты пока опущено